package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests exercise the real SQL, which is where the round-trip bug lived:
// a dashboard with no site reads back as siteId "" and the client echoes that
// back on save. Before the NULLIF fix, that echo violated the foreign key.
//
// They are skipped by default. Run them with:
//
//	MARMOT_TEST_DB=1 go test -run TestIntegrationDashboard ./...
//
// The same POSTGRES_* variables the server reads are used.

func requireTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if os.Getenv("MARMOT_TEST_DB") != "1" {
		t.Skip("set MARMOT_TEST_DB=1 to run database-backed integration tests")
	}

	ctx := context.Background()
	conStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_URL"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_DB"),
	)

	pool, err := pgxpool.New(ctx, conStr)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping test database: %v", err)
	}

	// Handlers read the package-level Conn; point it at the test pool.
	Conn = pool
	t.Cleanup(pool.Close)

	if err := InitEdgeDatapointsTable(ctx); err != nil {
		t.Fatalf("init sites table: %v", err)
	}
	if err := InitDashboardsTable(ctx); err != nil {
		t.Fatalf("init dashboards table: %v", err)
	}

	return pool
}

// dashboardRouter mirrors the routes registered in main.go for the dashboard
// endpoints, so the tests go through the real handlers and chi URL params.
func dashboardRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Get("/api/dashboards", ListDashboardsHandler)
	r.Post("/api/dashboards", CreateDashboardHandler)
	r.Get("/api/dashboards/{id}", GetDashboardHandler)
	r.Put("/api/dashboards/{id}", UpdateDashboardHandler)
	r.Delete("/api/dashboards/{id}", DeleteDashboardHandler)
	r.Post("/api/dashboards/{id}/duplicate", DuplicateDashboardHandler)
	return r
}

func doJSON(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// cleanupDashboard deletes the row when the test finishes. Registered after
// requireTestDB's pool.Close, so it runs first (t.Cleanup is LIFO).
func cleanupDashboard(t *testing.T, pool *pgxpool.Pool, id string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM dashboards WHERE id = $1`, id)
	})
}

func decodeFull(t *testing.T, rec *httptest.ResponseRecorder) DashboardFull {
	t.Helper()
	var d DashboardFull
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode dashboard response: %v (body: %s)", err, rec.Body.String())
	}
	return d
}

func storedSiteID(t *testing.T, pool *pgxpool.Pool, id string) *string {
	t.Helper()
	var siteID *string
	if err := pool.QueryRow(context.Background(), `SELECT site_id FROM dashboards WHERE id = $1`, id).Scan(&siteID); err != nil {
		t.Fatalf("query site_id for %s: %v", id, err)
	}
	return siteID
}

// TestIntegrationDashboardSiteRoundTrip is the regression test for the bug:
// create without a site, read it back (siteId ""), PUT that document back.
func TestIntegrationDashboardSiteRoundTrip(t *testing.T) {
	pool := requireTestDB(t)
	h := dashboardRouter()

	rec := doJSON(t, h, http.MethodPost, "/api/dashboards", `{"name":"Integration round-trip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", rec.Code, rec.Body.String())
	}
	created := decodeFull(t, rec)
	cleanupDashboard(t, pool, created.ID)

	if created.SiteID != "" {
		t.Fatalf("expected empty siteId on create, got %q", created.SiteID)
	}

	rec = doJSON(t, h, http.MethodGet, "/api/dashboards/"+created.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: status %d, body %s", rec.Code, rec.Body.String())
	}
	fetched := decodeFull(t, rec)
	if fetched.SiteID != "" {
		t.Fatalf("expected empty siteId on GET, got %q", fetched.SiteID)
	}

	// Echo the document back exactly as the client would on save.
	body, err := json.Marshal(map[string]any{
		"name":   fetched.Name,
		"siteId": fetched.SiteID,
		"config": fetched.Config,
	})
	if err != nil {
		t.Fatalf("marshal round-trip body: %v", err)
	}

	rec = doJSON(t, h, http.MethodPut, "/api/dashboards/"+created.ID, string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("round-trip update: status %d, body %s", rec.Code, rec.Body.String())
	}

	if siteID := storedSiteID(t, pool, created.ID); siteID != nil {
		t.Fatalf("expected site_id IS NULL after round-trip, got %q", *siteID)
	}
}

// TestIntegrationDashboardClearSite covers clearing an existing binding.
func TestIntegrationDashboardClearSite(t *testing.T) {
	pool := requireTestDB(t)
	h := dashboardRouter()

	rec := doJSON(t, h, http.MethodPost, "/api/dashboards",
		`{"name":"Integration clear site","siteId":"factory-edge-01"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", rec.Code, rec.Body.String())
	}
	created := decodeFull(t, rec)
	cleanupDashboard(t, pool, created.ID)

	if created.SiteID != "factory-edge-01" {
		t.Fatalf("expected siteId factory-edge-01 on create, got %q", created.SiteID)
	}

	rec = doJSON(t, h, http.MethodPut, "/api/dashboards/"+created.ID, `{"siteId":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("clear site: status %d, body %s", rec.Code, rec.Body.String())
	}

	if siteID := storedSiteID(t, pool, created.ID); siteID != nil {
		t.Fatalf("expected site_id IS NULL after clearing, got %q", *siteID)
	}
}

// TestIntegrationDashboardAssignSite covers binding a site to a dashboard that
// had none.
func TestIntegrationDashboardAssignSite(t *testing.T) {
	pool := requireTestDB(t)
	h := dashboardRouter()

	rec := doJSON(t, h, http.MethodPost, "/api/dashboards", `{"name":"Integration assign site"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", rec.Code, rec.Body.String())
	}
	created := decodeFull(t, rec)
	cleanupDashboard(t, pool, created.ID)

	rec = doJSON(t, h, http.MethodPut, "/api/dashboards/"+created.ID, `{"siteId":"factory-edge-01"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign site: status %d, body %s", rec.Code, rec.Body.String())
	}

	siteID := storedSiteID(t, pool, created.ID)
	if siteID == nil || *siteID != "factory-edge-01" {
		t.Fatalf("expected site_id factory-edge-01, got %v", siteID)
	}
}

// TestIntegrationDashboardUnknownSiteIsRejected confirms the FK guard still
// fires for a genuinely unknown site id.
func TestIntegrationDashboardUnknownSiteIsRejected(t *testing.T) {
	pool := requireTestDB(t)
	h := dashboardRouter()

	rec := doJSON(t, h, http.MethodPost, "/api/dashboards",
		`{"name":"Integration unknown site","siteId":"does-not-exist"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown site, got %d (body %s)", rec.Code, rec.Body.String())
	}

	// Nothing should have been inserted.
	var count int
	if err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM dashboards WHERE name = 'Integration unknown site'`).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected no row to be inserted, found %d", count)
	}
}

// TestIntegrationDashboardTimeRangeRoundTrip covers persisting the designer's
// time-window selection and changing it later.
func TestIntegrationDashboardTimeRangeRoundTrip(t *testing.T) {
	pool := requireTestDB(t)
	h := dashboardRouter()

	rec := doJSON(t, h, http.MethodPost, "/api/dashboards",
		`{"name":"Integration time range","timeRange":"24h"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", rec.Code, rec.Body.String())
	}
	created := decodeFull(t, rec)
	cleanupDashboard(t, pool, created.ID)

	if created.TimeRange != "24h" {
		t.Fatalf("expected timeRange 24h on create, got %q", created.TimeRange)
	}

	rec = doJSON(t, h, http.MethodGet, "/api/dashboards/"+created.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: status %d, body %s", rec.Code, rec.Body.String())
	}
	if got := decodeFull(t, rec).TimeRange; got != "24h" {
		t.Fatalf("expected timeRange 24h on GET, got %q", got)
	}

	// Omitting the field on update must keep the stored window.
	rec = doJSON(t, h, http.MethodPut, "/api/dashboards/"+created.ID,
		`{"name":"Integration time range v2"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: status %d, body %s", rec.Code, rec.Body.String())
	}
	if got := decodeFull(t, rec).TimeRange; got != "24h" {
		t.Fatalf("expected timeRange to be kept on update, got %q", got)
	}

	// Sending a new window changes it.
	rec = doJSON(t, h, http.MethodPut, "/api/dashboards/"+created.ID, `{"timeRange":"15m"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update window: status %d, body %s", rec.Code, rec.Body.String())
	}
	if got := decodeFull(t, rec).TimeRange; got != "15m" {
		t.Fatalf("expected timeRange 15m after update, got %q", got)
	}

	var stored string
	if err := pool.QueryRow(context.Background(),
		`SELECT time_range FROM dashboards WHERE id = $1`, created.ID).Scan(&stored); err != nil {
		t.Fatalf("query time_range: %v", err)
	}
	if stored != "15m" {
		t.Fatalf("expected stored time_range 15m, got %q", stored)
	}
}
