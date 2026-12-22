package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// strVal / intVal format pointer fields for failure messages. Using %v on a
// *string prints the address, which makes a failing assertion useless.
func strVal(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func intVal(p *int) string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprint(*p)
}

var dashboardIDSuffix = regexp.MustCompile(`^[0-9a-f]{24}$`)

func TestGenerateDashboardID(t *testing.T) {
	seen := make(map[string]bool)

	for i := 0; i < 500; i++ {
		id := generateDashboardID()
		if !strings.HasPrefix(id, "dash-") {
			t.Fatalf("id %q must start with 'dash-'", id)
		}
		suffix := strings.TrimPrefix(id, "dash-")
		if !dashboardIDSuffix.MatchString(suffix) {
			t.Fatalf("id %q must be 'dash-' plus 24 lowercase hex chars, got suffix %q", id, suffix)
		}
		if seen[id] {
			t.Fatalf("duplicate id generated: %s", id)
		}
		seen[id] = true
	}
}

func TestApplyCreateDefaults(t *testing.T) {
	tests := []struct {
		name           string
		payload        dashboardPayload
		wantErr        string
		wantName       string
		wantTheme      string
		wantWidth      int
		wantHeight     int
		wantBackground string
		wantConfig     string
		wantSite       string
		wantNilSite    bool
	}{
		{
			name:           "minimal payload receives every default",
			payload:        dashboardPayload{Name: strPtr("Line 1")},
			wantName:       "Line 1",
			wantTheme:      defaultDashboardTheme,
			wantWidth:      defaultDashboardWidth,
			wantHeight:     defaultDashboardHeight,
			wantBackground: defaultDashboardBackground,
			wantConfig:     "[]",
			wantNilSite:    true,
		},
		{
			name:           "name is trimmed",
			payload:        dashboardPayload{Name: strPtr("  Line 1  ")},
			wantName:       "Line 1",
			wantConfig:     "[]",
			wantTheme:      defaultDashboardTheme,
			wantWidth:      defaultDashboardWidth,
			wantHeight:     defaultDashboardHeight,
			wantBackground: defaultDashboardBackground,
			wantNilSite:    true,
		},
		{
			name:           "empty site id becomes NULL so the foreign key holds",
			payload:        dashboardPayload{Name: strPtr("Line 1"), SiteID: strPtr("   ")},
			wantNilSite:    true,
			wantName:       "Line 1",
			wantTheme:      defaultDashboardTheme,
			wantWidth:      defaultDashboardWidth,
			wantHeight:     defaultDashboardHeight,
			wantBackground: defaultDashboardBackground,
			wantConfig:     "[]",
		},
		{
			name: "explicit values are preserved",
			payload: dashboardPayload{
				Name:       strPtr("Line 2"),
				SiteID:     strPtr("factory-edge-01"),
				Theme:      strPtr("cleanroom-light"),
				Width:      intPtr(1280),
				Height:     intPtr(720),
				Background: strPtr("#f8fafc"),
				Config:     json.RawMessage(`[{"id":"gauge-1","type":"gauge","width":260,"height":260}]`),
			},
			wantName:       "Line 2",
			wantTheme:      "cleanroom-light",
			wantWidth:      1280,
			wantHeight:     720,
			wantBackground: "#f8fafc",
			wantConfig:     `[{"id":"gauge-1","type":"gauge","width":260,"height":260}]`,
			wantSite:       "factory-edge-01",
		},
		{
			name:    "missing name is rejected",
			payload: dashboardPayload{},
			wantErr: "'name' is required",
		},
		{
			name:    "whitespace-only name is rejected",
			payload: dashboardPayload{Name: strPtr("   ")},
			wantErr: "'name' is required",
		},
		{
			name:    "over-long name is rejected",
			payload: dashboardPayload{Name: strPtr(strings.Repeat("x", maxDashboardNameLength+1))},
			wantErr: "must not exceed",
		},
		{
			name:    "zero width is rejected",
			payload: dashboardPayload{Name: strPtr("Line"), Width: intPtr(0)},
			wantErr: "'width' must be a positive number",
		},
		{
			name:    "negative height is rejected",
			payload: dashboardPayload{Name: strPtr("Line"), Height: intPtr(-1)},
			wantErr: "'height' must be a positive number",
		},
		{
			name:    "oversized width is rejected",
			payload: dashboardPayload{Name: strPtr("Line"), Width: intPtr(maxDashboardDimension + 1)},
			wantErr: "must not exceed",
		},
		{
			name:    "malformed config JSON is rejected",
			payload: dashboardPayload{Name: strPtr("Line"), Config: json.RawMessage(`{"broken"`)},
			wantErr: "'config' must be valid JSON",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload := tc.payload
			err := payload.applyCreateDefaults()

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if payload.Name == nil || *payload.Name != tc.wantName {
				t.Errorf("name = %q, want %q", strVal(payload.Name), tc.wantName)
			}
			if payload.Theme == nil || *payload.Theme != tc.wantTheme {
				t.Errorf("theme = %q, want %q", strVal(payload.Theme), tc.wantTheme)
			}
			if payload.Width == nil || *payload.Width != tc.wantWidth {
				t.Errorf("width = %s, want %d", intVal(payload.Width), tc.wantWidth)
			}
			if payload.Height == nil || *payload.Height != tc.wantHeight {
				t.Errorf("height = %s, want %d", intVal(payload.Height), tc.wantHeight)
			}
			if payload.Background == nil || *payload.Background != tc.wantBackground {
				t.Errorf("background = %q, want %q", strVal(payload.Background), tc.wantBackground)
			}
			if string(payload.Config) != tc.wantConfig {
				t.Errorf("config = %s, want %s", payload.Config, tc.wantConfig)
			}
			if tc.wantNilSite {
				if payload.SiteID != nil {
					t.Errorf("siteId = %q, want nil", *payload.SiteID)
				}
			} else {
				if payload.SiteID == nil {
					t.Errorf("siteId = nil, want %q", tc.wantSite)
				} else if *payload.SiteID != tc.wantSite {
					t.Errorf("siteId = %q, want %q", *payload.SiteID, tc.wantSite)
				}
			}
		})
	}
}

func TestValidateUpdateIsPartial(t *testing.T) {
	// An empty payload must be accepted — every field is optional on update and
	// absent fields are left untouched by the COALESCE in the UPDATE statement.
	var empty dashboardPayload
	if err := empty.validateUpdate(); err != nil {
		t.Fatalf("empty update payload should be valid, got: %v", err)
	}
	if empty.Name != nil || empty.Config != nil || empty.Width != nil {
		t.Errorf("absent fields must stay nil so COALESCE keeps the stored value")
	}

	// Each case exercises exactly one invalid field, so the assertion does not
	// depend on the order validateUpdate happens to check things in.
	tests := []struct {
		name    string
		payload dashboardPayload
		wantErr string
	}{
		{
			name:    "blank name is rejected",
			payload: dashboardPayload{Name: strPtr(" ")},
			wantErr: "'name' must not be empty",
		},
		{
			name:    "negative width is rejected",
			payload: dashboardPayload{Width: intPtr(-200)},
			wantErr: "'width' must be a positive number",
		},
		{
			name:    "over-long theme is rejected",
			payload: dashboardPayload{Theme: strPtr(strings.Repeat("t", 65))},
			wantErr: "'theme' must not exceed",
		},
		{
			name:    "malformed config is rejected",
			payload: dashboardPayload{Config: json.RawMessage(`nope`)},
			wantErr: "'config' must be valid JSON",
		},
		{
			name:    "valid partial payload passes",
			payload: dashboardPayload{Name: strPtr("Renamed"), Config: json.RawMessage(`[]`)},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload := tc.payload
			err := payload.validateUpdate()

			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

// TestValidateUpdateAcceptsEmptySite documents the "clear the site" semantics:
// an explicit empty string is valid and is preserved so the UPDATE can turn it
// into NULL. Absent (nil) means "keep the stored value".
func TestValidateUpdateAcceptsEmptySite(t *testing.T) {
	payload := dashboardPayload{SiteID: strPtr("")}
	if err := payload.validateUpdate(); err != nil {
		t.Fatalf("empty siteId should be valid on update, got: %v", err)
	}
	if payload.SiteID == nil {
		t.Fatalf("empty siteId must stay non-nil so the UPDATE can clear the column")
	}
	if *payload.SiteID != "" {
		t.Errorf("siteId = %q, want empty string", *payload.SiteID)
	}
}

func TestNormaliseConfigTreatsNullAsAbsent(t *testing.T) {
	// A literal JSON null means "not supplied", so an update leaves the stored
	// config alone rather than wiping it.
	payload := dashboardPayload{Config: json.RawMessage(`null`)}
	if err := payload.normaliseConfig(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payload.Config != nil {
		t.Errorf("literal null config should normalise to nil, got %s", payload.Config)
	}

	// Whitespace around real JSON is trimmed away.
	trimmed := `[{"id":"a","type":"t","width":1,"height":1}]`
	spaced := dashboardPayload{Config: json.RawMessage("\n  " + trimmed + "  \n")}
	if err := spaced.normaliseConfig(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(spaced.Config) != trimmed {
		t.Errorf("config = %s, want %s", spaced.Config, trimmed)
	}
}

func TestValidateDimension(t *testing.T) {
	if err := validateDimension("width", 1920); err != nil {
		t.Errorf("1920 should be valid, got: %v", err)
	}
	if err := validateDimension("width", 0); err == nil {
		t.Errorf("0 should be rejected")
	}
	if err := validateDimension("height", maxDashboardDimension+1); err == nil {
		t.Errorf("values above the maximum should be rejected")
	}
}

func TestIsForeignKeyViolation(t *testing.T) {
	if isForeignKeyViolation(nil) {
		t.Errorf("nil is not a foreign key violation")
	}
	if isForeignKeyViolation(errors.New("boom")) {
		t.Errorf("a non-Postgres error must not be reported as a FK violation")
	}

	// The positive case: SQLSTATE 23503, bare and wrapped.
	fkViolation := &pgconn.PgError{Code: "23503", Message: "insert or update violates foreign key constraint"}
	if !isForeignKeyViolation(fkViolation) {
		t.Errorf("a 23503 PgError must be reported as a FK violation")
	}
	if !isForeignKeyViolation(fmt.Errorf("insert failed: %w", fkViolation)) {
		t.Errorf("a wrapped 23503 PgError must be reported as a FK violation")
	}

	// A different SQLSTATE must not be mistaken for one.
	if isForeignKeyViolation(&pgconn.PgError{Code: "23505"}) {
		t.Errorf("a 23505 unique violation must not be reported as a FK violation")
	}
}

func TestDecodeDashboardPayload(t *testing.T) {
	t.Run("valid JSON is decoded", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/dashboards", strings.NewReader(`{"name":"Line 1"}`))

		payload, ok := decodeDashboardPayload(rec, req)
		if !ok {
			t.Fatalf("expected decode to succeed, got status %d", rec.Code)
		}
		if payload.Name == nil || *payload.Name != "Line 1" {
			t.Errorf("name = %q, want %q", strVal(payload.Name), "Line 1")
		}
	})

	t.Run("malformed JSON is rejected with 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/dashboards", strings.NewReader(`{"name":`))

		if _, ok := decodeDashboardPayload(rec, req); ok {
			t.Fatalf("expected decode to fail")
		}
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("oversized body is rejected with 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		body := `{"name":"` + strings.Repeat("x", maxDashboardPayloadBytes) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/dashboards", strings.NewReader(body))

		if _, ok := decodeDashboardPayload(rec, req); ok {
			t.Fatalf("expected decode to fail on an oversized body")
		}
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestValidateConfigArray(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{
			name: "empty dashboard is valid",
			raw:  `[]`,
		},
		{
			name: "a well-formed component is accepted",
			raw:  `[{"id":"gauge-1","type":"gauge","width":260,"height":260,"props":{"min":0}}]`,
		},
		{
			// The whole point of the design: arbitrary props must not need a
			// backend change. Only the shared envelope is checked.
			name: "arbitrary plugin props are ignored",
			raw: `[{"id":"x","type":"tank-level","width":220,"height":320,
			        "props":{"shape":"tank_pin","fillColor":"#abc","nested":{"deep":[1,2,3]}}}]`,
		},
		{
			name: "unknown extension types are accepted",
			raw:  `[{"id":"c-1","type":"totally-custom-widget","width":100,"height":100}]`,
		},
		{
			name:    "an object is not an array",
			raw:     `{"id":"gauge-1"}`,
			wantErr: "must be an array of component objects",
		},
		{
			name:    "a JSON string is not an array",
			raw:     `"[]"`,
			wantErr: "must be an array of component objects",
		},
		{
			name:    "a number is not an array",
			raw:     `42`,
			wantErr: "must be an array of component objects",
		},
		{
			name:    "array elements must be objects",
			raw:     `[123]`,
			wantErr: "component 0 must be an object",
		},
		{
			name:    "null elements are rejected",
			raw:     `[null]`,
			wantErr: "component 0 must be an object, not null",
		},
		{
			name:    "an array element is not an object",
			raw:     `[{"id":"a","type":"t","width":1,"height":1},[1,2]]`,
			wantErr: "component 1 must be an object",
		},
		{
			name:    "a non-numeric width reports the offending field",
			raw:     `[{"id":"a","type":"t","width":"260","height":100}]`,
			wantErr: "component 0 must be an object with valid",
		},
		{
			name:    "missing id is rejected",
			raw:     `[{"type":"gauge","width":100,"height":100}]`,
			wantErr: "missing a non-empty 'id'",
		},
		{
			name:    "blank id is rejected",
			raw:     `[{"id":"   ","type":"gauge","width":100,"height":100}]`,
			wantErr: "missing a non-empty 'id'",
		},
		{
			name:    "missing type is rejected",
			raw:     `[{"id":"gauge-1","width":100,"height":100}]`,
			wantErr: "missing a non-empty 'type'",
		},
		{
			name:    "zero width is rejected",
			raw:     `[{"id":"gauge-1","type":"gauge","width":0,"height":100}]`,
			wantErr: "positive 'width' and 'height'",
		},
		{
			name:    "negative height is rejected",
			raw:     `[{"id":"gauge-1","type":"gauge","width":100,"height":-5}]`,
			wantErr: "positive 'width' and 'height'",
		},
		{
			name:    "the offending index is reported",
			raw:     `[{"id":"a","type":"t","width":1,"height":1},{"id":"b","type":"t","width":1,"height":1},{"id":"","type":"t","width":1,"height":1}]`,
			wantErr: "component 2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateConfigArray(json.RawMessage(tc.raw))

			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

// TestNormaliseConfigValidatesComponents confirms the validator is wired into
// the create and update paths (both call normaliseConfig).
func TestNormaliseConfigValidatesComponents(t *testing.T) {
	valid := dashboardPayload{Config: json.RawMessage(`[{"id":"a","type":"t","width":1,"height":1}]`)}
	if err := valid.normaliseConfig(); err != nil {
		t.Fatalf("valid component array should pass, got: %v", err)
	}

	invalid := dashboardPayload{Config: json.RawMessage(`[{"type":"t","width":1,"height":1}]`)}
	if err := invalid.normaliseConfig(); err == nil {
		t.Fatalf("expected a component missing 'id' to be rejected")
	}

	// Absent and literal-null configs still short-circuit before validation.
	for _, raw := range []string{"", "null"} {
		p := dashboardPayload{Config: json.RawMessage(raw)}
		if err := p.normaliseConfig(); err != nil {
			t.Fatalf("config %q should be treated as absent, got: %v", raw, err)
		}
		if p.Config != nil {
			t.Errorf("config %q should normalise to nil, got %s", raw, p.Config)
		}
	}
}

// TestCreateDashboardRejectsInvalidConfig proves the validator is wired into the
// HTTP path, not just the helper. It returns 400 before any database access, so
// this test needs no database.
func TestCreateDashboardRejectsInvalidConfig(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/dashboards",
		strings.NewReader(`{"name":"Line","config":[{"type":"gauge","width":100,"height":100}]}`))
	req.Header.Set("Content-Type", "application/json")

	CreateDashboardHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "'id'") {
		t.Errorf("expected the missing id to be reported, got: %s", rec.Body.String())
	}
}

func TestDashboardTimeRangeValidation(t *testing.T) {
	t.Run("create defaults to the server default", func(t *testing.T) {
		p := dashboardPayload{Name: strPtr("Line")}
		if err := p.applyCreateDefaults(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.TimeRange == nil || *p.TimeRange != defaultDashboardTimeRange {
			t.Errorf("timeRange = %v, want %q", p.TimeRange, defaultDashboardTimeRange)
		}
	})

	t.Run("create preserves an explicit window", func(t *testing.T) {
		p := dashboardPayload{Name: strPtr("Line"), TimeRange: strPtr("24h")}
		if err := p.applyCreateDefaults(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.TimeRange == nil || *p.TimeRange != "24h" {
			t.Errorf("timeRange = %v, want 24h", p.TimeRange)
		}
	})

	t.Run("create treats a blank window as the default", func(t *testing.T) {
		p := dashboardPayload{Name: strPtr("Line"), TimeRange: strPtr("   ")}
		if err := p.applyCreateDefaults(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.TimeRange == nil || *p.TimeRange != defaultDashboardTimeRange {
			t.Errorf("timeRange = %v, want %q", p.TimeRange, defaultDashboardTimeRange)
		}
	})

	for _, bad := range []string{"1 hour", "h1", "-1h", "weekly", "99999h"} {
		t.Run("create rejects "+fmt.Sprintf("%q", bad), func(t *testing.T) {
			p := dashboardPayload{Name: strPtr("Line"), TimeRange: strPtr(bad)}
			if err := p.applyCreateDefaults(); err == nil {
				t.Fatalf("expected %q to be rejected", bad)
			}
		})
	}

	t.Run("update leaves an absent window untouched", func(t *testing.T) {
		var p dashboardPayload
		if err := p.validateUpdate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.TimeRange != nil {
			t.Errorf("absent timeRange must stay nil so COALESCE keeps the stored value")
		}
	})

	t.Run("update treats a blank window as keep", func(t *testing.T) {
		p := dashboardPayload{TimeRange: strPtr("  ")}
		if err := p.validateUpdate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.TimeRange != nil {
			t.Errorf("blank timeRange must normalise to nil, got %q", *p.TimeRange)
		}
	})

	t.Run("update accepts a valid window", func(t *testing.T) {
		p := dashboardPayload{TimeRange: strPtr("7d")}
		if err := p.validateUpdate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.TimeRange == nil || *p.TimeRange != "7d" {
			t.Errorf("timeRange = %v, want 7d", p.TimeRange)
		}
	})

	t.Run("update rejects an invalid window", func(t *testing.T) {
		p := dashboardPayload{TimeRange: strPtr("weekly")}
		if err := p.validateUpdate(); err == nil {
			t.Fatalf("expected 'weekly' to be rejected")
		}
	})
}
