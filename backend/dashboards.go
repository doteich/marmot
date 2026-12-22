package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	defaultDashboardTheme      = "industrial-dark"
	defaultDashboardBackground = "#18181b"
	defaultDashboardTimeRange  = "1h"
	defaultDashboardWidth      = 1920
	defaultDashboardHeight     = 1080
	maxDashboardDimension      = 16384
	maxDashboardNameLength     = 255
	maxDashboardPayloadBytes   = 16 << 20 // 16 MB — component props may embed SVG markup
)

// validTimeRangeRegex accepts the relative windows the designer offers
// (15m, 1h, 8h, 24h, 7d) plus any equivalent <number><unit> form the history
// endpoint understands. Kept loose so adding a preset is a frontend-only change.
var validTimeRangeRegex = regexp.MustCompile(`^\d{1,4}[smhdw]$`)

// dashboardSummarySelect is the projection used by the list endpoint: every
// column except `config`, which can be very large (component props embed raw
// SVG markup). COALESCE normalises the nullable columns so scanning stays simple.
const dashboardSummarySelect = `id, name, COALESCE(description, ''), COALESCE(site_id, ''),
	COALESCE(theme, '` + defaultDashboardTheme + `'), width, height,
	COALESCE(background, '` + defaultDashboardBackground + `'),
	COALESCE(time_range, '` + defaultDashboardTimeRange + `'), version,
	COALESCE(created_by, 'system'), COALESCE(updated_by, 'system'),
	created_at, updated_at`

// DashboardSummary is the lightweight list projection (no config payload).
type DashboardSummary struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SiteID      string    `json:"siteId"`
	Theme       string    `json:"theme"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Background  string    `json:"backgroundColor"`
	TimeRange   string    `json:"timeRange"`
	Version     int       `json:"version"`
	CreatedBy   string    `json:"createdBy"`
	UpdatedBy   string    `json:"updatedBy"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// DashboardFull is a dashboard document including its canvas config.
// `Config` holds the component array exactly as the designer serialises it.
type DashboardFull struct {
	DashboardSummary
	Config json.RawMessage `json:"config"`
}

// dashboardPayload is the request body for create / update. Pointer fields let
// the update path tell "field absent" (nil → keep existing) apart from
// "field explicitly set" (including to an empty string).
type dashboardPayload struct {
	Name         *string         `json:"name"`
	Description  *string         `json:"description"`
	SiteID       *string         `json:"siteId"`
	Theme        *string         `json:"theme"`
	Width        *int            `json:"width"`
	Height       *int            `json:"height"`
	Background   *string         `json:"backgroundColor"`
	TimeRange    *string         `json:"timeRange"`
	ThumbnailURL *string         `json:"thumbnailUrl"`
	Config       json.RawMessage `json:"config"`
}

// dashboardIDFallbackCounter disambiguates fallback ids generated within the
// same nanosecond.
var dashboardIDFallbackCounter uint64

// generateDashboardID returns a collision-resistant identifier, e.g.
// "dash-9f2c1a7b4e6d8f0a2b5c7d9e".
func generateDashboardID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand failing is effectively unreachable. Fall back to a
		// timestamp mixed with a process-local counter so the id keeps the
		// documented "dash-" + 24 hex chars shape and stays unique within a
		// process even for same-nanosecond calls.
		n := atomic.AddUint64(&dashboardIDFallbackCounter, 1)
		binary.BigEndian.PutUint64(buf[0:8], uint64(time.Now().UnixNano()))
		binary.BigEndian.PutUint32(buf[8:12], uint32(n))
		return "dash-" + hex.EncodeToString(buf)
	}
	return "dash-" + hex.EncodeToString(buf)
}

// InitDashboardsTable ensures the dashboards table and its indexes exist.
//
// It must run *after* InitEdgeDatapointsTable: the site_id column carries a
// foreign key to the sites table created there.
func InitDashboardsTable(ctx context.Context) error {
	sql := `
	CREATE TABLE IF NOT EXISTS dashboards (
		id            VARCHAR(64) PRIMARY KEY,
		name          VARCHAR(255) NOT NULL,
		description   TEXT,
		site_id       VARCHAR(64) REFERENCES sites(id) ON DELETE SET NULL,
		theme         VARCHAR(64) DEFAULT '` + defaultDashboardTheme + `',
		width         INTEGER NOT NULL DEFAULT ` + fmt.Sprint(defaultDashboardWidth) + `,
		height        INTEGER NOT NULL DEFAULT ` + fmt.Sprint(defaultDashboardHeight) + `,
		background    VARCHAR(64) DEFAULT '` + defaultDashboardBackground + `',
		time_range    VARCHAR(16) DEFAULT '` + defaultDashboardTimeRange + `',
		config        JSONB NOT NULL DEFAULT '[]'::jsonb,
		thumbnail_url TEXT,
		version       INTEGER NOT NULL DEFAULT 1,
		created_by    VARCHAR(128) DEFAULT 'system',
		updated_by    VARCHAR(128) DEFAULT 'system',
		created_at    TIMESTAMPTZ DEFAULT NOW(),
		updated_at    TIMESTAMPTZ DEFAULT NOW()
	);

	-- Existing installs predate the time_range column.
	ALTER TABLE dashboards
		ADD COLUMN IF NOT EXISTS time_range VARCHAR(16) DEFAULT '` + defaultDashboardTimeRange + `';

	CREATE INDEX IF NOT EXISTS idx_dashboards_site_id ON dashboards(site_id);
	CREATE INDEX IF NOT EXISTS idx_dashboards_updated_at ON dashboards(updated_at DESC);`

	if _, err := Conn.Exec(ctx, sql); err != nil {
		return fmt.Errorf("failed to create dashboards table: %w", err)
	}
	return nil
}

/* -------------------------------------------------------------------------- */
/* Payload normalisation                                                      */
/* -------------------------------------------------------------------------- */

func validateDimension(field string, value int) error {
	if value <= 0 {
		return fmt.Errorf("'%s' must be a positive number", field)
	}
	if value > maxDashboardDimension {
		return fmt.Errorf("'%s' must not exceed %d", field, maxDashboardDimension)
	}
	return nil
}

// componentEnvelope holds only the fields that *every* canvas component carries,
// no matter which built-in widget or third-party extension produced it.
//
// This is deliberately the entire contract the backend enforces. Plugin-specific
// settings live in `props`, which stays unvalidated: a new widget, a new prop, or
// a new extension must never require a backend change.
type componentEnvelope struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// validateConfigArray guards the structural shape of the `config` document.
//
// It intentionally checks only the shared envelope (id / type / width / height)
// and leaves `props` alone, so extensions can ship arbitrary configuration. The
// checks catch the failure modes that would otherwise surface only as a broken
// canvas: a corrupted or truncated array, a component the element picker cannot
// target (no id), a type the widget registry cannot resolve, or a zero-size
// component that renders invisibly.
func validateConfigArray(raw json.RawMessage) error {
	var components []json.RawMessage
	if err := json.Unmarshal(raw, &components); err != nil {
		return errors.New("'config' must be an array of component objects")
	}

	for i, comp := range components {
		// Decoding into a pointer distinguishes a JSON object from JSON null:
		// `null` leaves the pointer nil without raising an error. The wrapped
		// error names the offending field when one has the wrong type.
		var envelope *componentEnvelope
		if err := json.Unmarshal(comp, &envelope); err != nil {
			return fmt.Errorf(
				"component %d must be an object with valid 'id', 'type', 'width' and 'height': %w",
				i, err,
			)
		}
		if envelope == nil {
			return fmt.Errorf("component %d must be an object, not null", i)
		}
		if strings.TrimSpace(envelope.ID) == "" {
			return fmt.Errorf("component %d is missing a non-empty 'id'", i)
		}
		if strings.TrimSpace(envelope.Type) == "" {
			return fmt.Errorf("component %d is missing a non-empty 'type'", i)
		}
		if envelope.Width <= 0 || envelope.Height <= 0 {
			return fmt.Errorf("component %d must have positive 'width' and 'height'", i)
		}
	}

	return nil
}

// normaliseConfig trims surrounding whitespace, converts a literal JSON `null`
// (or an absent field) into nil — which the SQL layer reads as "not supplied" —
// and validates the structural shape of the component array. Any error returned
// here is a client error (HTTP 400).
func (p *dashboardPayload) normaliseConfig() error {
	trimmed := strings.TrimSpace(string(p.Config))
	if trimmed == "" || trimmed == "null" {
		p.Config = nil
		return nil
	}
	if !json.Valid(p.Config) {
		return errors.New("'config' must be valid JSON")
	}
	if err := validateConfigArray(p.Config); err != nil {
		return err
	}
	p.Config = json.RawMessage(trimmed)
	return nil
}

// applyCreateDefaults validates a create payload and fills in every optional
// field, so the INSERT always has a concrete value per column.
func (p *dashboardPayload) applyCreateDefaults() error {
	if p.Name == nil || strings.TrimSpace(*p.Name) == "" {
		return errors.New("'name' is required")
	}
	name := strings.TrimSpace(*p.Name)
	if len(name) > maxDashboardNameLength {
		return fmt.Errorf("'name' must not exceed %d characters", maxDashboardNameLength)
	}
	p.Name = &name

	if p.Description != nil {
		desc := strings.TrimSpace(*p.Description)
		p.Description = &desc
	}

	// An empty site id means "not bound to a site" — store NULL so the FK holds.
	if p.SiteID != nil {
		site := strings.TrimSpace(*p.SiteID)
		if site == "" {
			p.SiteID = nil
		} else {
			p.SiteID = &site
		}
	}

	if p.Theme == nil || strings.TrimSpace(*p.Theme) == "" {
		theme := defaultDashboardTheme
		p.Theme = &theme
	} else {
		theme := strings.TrimSpace(*p.Theme)
		if len(theme) > 64 {
			return errors.New("'theme' must not exceed 64 characters")
		}
		p.Theme = &theme
	}

	if p.Width == nil {
		w := defaultDashboardWidth
		p.Width = &w
	}
	if p.Height == nil {
		h := defaultDashboardHeight
		p.Height = &h
	}
	if err := validateDimension("width", *p.Width); err != nil {
		return err
	}
	if err := validateDimension("height", *p.Height); err != nil {
		return err
	}

	if p.Background == nil || strings.TrimSpace(*p.Background) == "" {
		bg := defaultDashboardBackground
		p.Background = &bg
	}

	if p.TimeRange == nil || strings.TrimSpace(*p.TimeRange) == "" {
		tr := defaultDashboardTimeRange
		p.TimeRange = &tr
	} else {
		tr := strings.TrimSpace(*p.TimeRange)
		if !validTimeRangeRegex.MatchString(tr) {
			return errors.New("'timeRange' must be a relative window such as '15m', '1h', '24h' or '7d'")
		}
		p.TimeRange = &tr
	}

	if err := p.normaliseConfig(); err != nil {
		return err
	}
	if p.Config == nil {
		p.Config = json.RawMessage(`[]`)
	}

	return nil
}

// validateUpdate checks only the fields actually present in an update payload.
// Absent fields stay nil and are left untouched by the COALESCE in the UPDATE.
func (p *dashboardPayload) validateUpdate() error {
	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		if name == "" {
			return errors.New("'name' must not be empty")
		}
		if len(name) > maxDashboardNameLength {
			return fmt.Errorf("'name' must not exceed %d characters", maxDashboardNameLength)
		}
		p.Name = &name
	}

	if p.SiteID != nil {
		// An empty string is meaningful here (unlike create, where it becomes
		// NULL): it means "clear the site binding". The UPDATE statement turns
		// '' into NULL via NULLIF. Absent (nil) means "keep the stored value".
		site := strings.TrimSpace(*p.SiteID)
		p.SiteID = &site
	}

	if p.Theme != nil {
		theme := strings.TrimSpace(*p.Theme)
		if len(theme) > 64 {
			return errors.New("'theme' must not exceed 64 characters")
		}
		p.Theme = &theme
	}

	if p.TimeRange != nil {
		// Unlike siteId there is no "clear" semantic — a dashboard always has a
		// window. An empty value therefore means "keep the stored one".
		tr := strings.TrimSpace(*p.TimeRange)
		if tr == "" {
			p.TimeRange = nil
		} else if !validTimeRangeRegex.MatchString(tr) {
			return errors.New("'timeRange' must be a relative window such as '15m', '1h', '24h' or '7d'")
		} else {
			p.TimeRange = &tr
		}
	}

	if p.Width != nil {
		if err := validateDimension("width", *p.Width); err != nil {
			return err
		}
	}
	if p.Height != nil {
		if err := validateDimension("height", *p.Height); err != nil {
			return err
		}
	}

	return p.normaliseConfig()
}

/* -------------------------------------------------------------------------- */
/* Scanning helpers                                                           */
/* -------------------------------------------------------------------------- */

// rowScanner is satisfied by both pgx.Row and pgx.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanDashboardSummary(s rowScanner) (DashboardSummary, error) {
	var d DashboardSummary
	err := s.Scan(
		&d.ID,
		&d.Name,
		&d.Description,
		&d.SiteID,
		&d.Theme,
		&d.Width,
		&d.Height,
		&d.Background,
		&d.TimeRange,
		&d.Version,
		&d.CreatedBy,
		&d.UpdatedBy,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	return d, err
}

func scanDashboardFull(s rowScanner) (DashboardFull, error) {
	var full DashboardFull
	var config []byte

	err := s.Scan(
		&full.ID,
		&full.Name,
		&full.Description,
		&full.SiteID,
		&full.Theme,
		&full.Width,
		&full.Height,
		&full.Background,
		&full.TimeRange,
		&full.Version,
		&full.CreatedBy,
		&full.UpdatedBy,
		&full.CreatedAt,
		&full.UpdatedAt,
		&config,
	)
	if err != nil {
		return full, err
	}

	if len(config) == 0 {
		config = []byte("[]")
	}
	full.Config = json.RawMessage(config)
	return full, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// isForeignKeyViolation reports whether the error is a Postgres FK violation
// (SQLSTATE 23503), which for us means an unknown site_id.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// decodeDashboardPayload reads and size-limits the request body.
func decodeDashboardPayload(w http.ResponseWriter, r *http.Request) (*dashboardPayload, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxDashboardPayloadBytes)

	var payload dashboardPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON body: "+err.Error(), http.StatusBadRequest)
		return nil, false
	}
	return &payload, true
}

/* -------------------------------------------------------------------------- */
/* Handlers                                                                   */
/* -------------------------------------------------------------------------- */

// ListDashboardsHandler returns dashboard metadata, newest first, without the
// (potentially large) config payload.
func ListDashboardsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sql := `SELECT ` + dashboardSummarySelect + ` FROM dashboards ORDER BY updated_at DESC`

	rows, err := Conn.Query(ctx, sql)
	if err != nil {
		Logger.Error("failed to query dashboards", "error", err)
		http.Error(w, "Failed to query dashboards", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	list := make([]DashboardSummary, 0)
	for rows.Next() {
		summary, err := scanDashboardSummary(rows)
		if err != nil {
			Logger.Warn("error scanning dashboard row", "error", err)
			continue
		}
		list = append(list, summary)
	}

	writeJSON(w, http.StatusOK, list)
}

// CreateDashboardHandler stores a new dashboard and returns the full document.
func CreateDashboardHandler(w http.ResponseWriter, r *http.Request) {
	payload, ok := decodeDashboardPayload(w, r)
	if !ok {
		return
	}
	if err := payload.applyCreateDefaults(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	id := generateDashboardID()

	sql := `
	INSERT INTO dashboards (id, name, description, site_id, theme, width, height, background, time_range, config, thumbnail_url)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	RETURNING ` + dashboardSummarySelect + `, config`

	created, err := scanDashboardFull(Conn.QueryRow(ctx, sql,
		id,
		*payload.Name,
		payload.Description,
		payload.SiteID,
		*payload.Theme,
		*payload.Width,
		*payload.Height,
		*payload.Background,
		*payload.TimeRange,
		[]byte(payload.Config),
		payload.ThumbnailURL,
	))
	if err != nil {
		if isForeignKeyViolation(err) {
			http.Error(w, "Unknown siteId: the referenced site does not exist", http.StatusBadRequest)
			return
		}
		Logger.Error("failed to create dashboard", "error", err)
		http.Error(w, "Failed to create dashboard", http.StatusInternalServerError)
		return
	}

	Logger.Info("dashboard created", "id", created.ID, "name", created.Name)
	writeJSON(w, http.StatusCreated, created)
}

// GetDashboardHandler returns a complete dashboard document including config.
func GetDashboardHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "Missing dashboard ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	sql := `SELECT ` + dashboardSummarySelect + `, config FROM dashboards WHERE id = $1`

	full, err := scanDashboardFull(Conn.QueryRow(ctx, sql, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Dashboard not found", http.StatusNotFound)
			return
		}
		Logger.Error("failed to load dashboard", "id", id, "error", err)
		http.Error(w, "Failed to load dashboard", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, full)
}

// UpdateDashboardHandler applies a partial update and bumps the version.
// Absent fields are left untouched (COALESCE against the existing value).
func UpdateDashboardHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "Missing dashboard ID", http.StatusBadRequest)
		return
	}

	payload, ok := decodeDashboardPayload(w, r)
	if !ok {
		return
	}
	if err := payload.validateUpdate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// A nil json.RawMessage becomes SQL NULL, which COALESCE then ignores.
	var configArg []byte
	if payload.Config != nil {
		configArg = []byte(payload.Config)
	}

	ctx := r.Context()
	sql := `
	UPDATE dashboards SET
		name        = COALESCE($2, name),
		description = COALESCE($3, description),
		-- An absent siteId (NULL) keeps the stored value; an explicit empty
		-- string clears it. COALESCE alone would conflate the two and send
		-- '' to the FK, which has no matching row. The ::text cast is required
		-- so Postgres can infer the parameter type inside the CASE.
		site_id     = CASE WHEN $4::text IS NULL THEN site_id ELSE NULLIF($4::text, '') END,
		theme       = COALESCE($5, theme),
		width       = COALESCE($6, width),
		height      = COALESCE($7, height),
		background  = COALESCE($8, background),
		config      = COALESCE($9::jsonb, config),
		thumbnail_url = COALESCE($10, thumbnail_url),
		time_range  = COALESCE($11, time_range),
		version     = version + 1,
		updated_at  = NOW()
	WHERE id = $1
	RETURNING ` + dashboardSummarySelect + `, config`

	updated, err := scanDashboardFull(Conn.QueryRow(ctx, sql,
		id,
		payload.Name,
		payload.Description,
		payload.SiteID,
		payload.Theme,
		payload.Width,
		payload.Height,
		payload.Background,
		configArg,
		payload.ThumbnailURL,
		payload.TimeRange,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Dashboard not found", http.StatusNotFound)
			return
		}
		if isForeignKeyViolation(err) {
			http.Error(w, "Unknown siteId: the referenced site does not exist", http.StatusBadRequest)
			return
		}
		Logger.Error("failed to update dashboard", "id", id, "error", err)
		http.Error(w, "Failed to update dashboard", http.StatusInternalServerError)
		return
	}

	Logger.Info("dashboard updated", "id", updated.ID, "version", updated.Version)
	writeJSON(w, http.StatusOK, updated)
}

// DeleteDashboardHandler removes a dashboard permanently.
func DeleteDashboardHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "Missing dashboard ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	tag, err := Conn.Exec(ctx, `DELETE FROM dashboards WHERE id = $1`, id)
	if err != nil {
		Logger.Error("failed to delete dashboard", "id", id, "error", err)
		http.Error(w, "Failed to delete dashboard", http.StatusInternalServerError)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "Dashboard not found", http.StatusNotFound)
		return
	}

	Logger.Info("dashboard deleted", "id", id)
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "id": id})
}

// DuplicateDashboardHandler clones an existing dashboard under a new id and a
// "Copy of …" name.
func DuplicateDashboardHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "Missing dashboard ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	newID := generateDashboardID()

	// Single-statement clone: the row is copied in the database, so a large
	// config never round-trips through Go.
	sql := `
	INSERT INTO dashboards
		(id, name, description, site_id, theme, width, height, background, time_range, config, thumbnail_url, version, created_by, updated_by)
	SELECT
		$1, 'Copy of ' || name, description, site_id, theme, width, height, background, time_range, config, thumbnail_url, 1, created_by, updated_by
	FROM dashboards
	WHERE id = $2
	RETURNING ` + dashboardSummarySelect + `, config`

	clone, err := scanDashboardFull(Conn.QueryRow(ctx, sql, newID, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Dashboard not found", http.StatusNotFound)
			return
		}
		Logger.Error("failed to duplicate dashboard", "id", id, "error", err)
		http.Error(w, "Failed to duplicate dashboard", http.StatusInternalServerError)
		return
	}

	Logger.Info("dashboard duplicated", "sourceId", id, "newId", clone.ID)
	writeJSON(w, http.StatusCreated, clone)
}
