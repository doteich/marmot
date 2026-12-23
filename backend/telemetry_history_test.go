package main

import (
	"testing"
	"time"
)

func TestBucketToInterval(t *testing.T) {
	tests := []struct {
		input string
		want  string
		ok    bool
	}{
		{"5m", "5 minutes", true},
		{"10m", "10 minutes", true},
		{"15m", "15 minutes", true},
		{"30m", "30 minutes", true},
		{"1h", "1 hour", true},
		{"4h", "4 hours", true},
		{"8h", "8 hours", true},
		{"24h", "24 hours", true},
		{"1d", "1 day", true},
		{"4H", "4 hours", true},
		{"8hours", "8 hours", true},
		{"24hours", "24 hours", true},
		{"invalid", "", false},
		{"", "", false},
		{"2y", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got, ok := bucketToInterval(tc.input)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("bucketToInterval(%q) = (%q, %v), want (%q, %v)", tc.input, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestPickAutoBucket(t *testing.T) {
	tests := []struct {
		span time.Duration
		want string
	}{
		{10 * time.Minute, "raw"},
		{15 * time.Minute, "raw"},
		{1 * time.Hour, "10s"},
		{6 * time.Hour, "1m"},
		{24 * time.Hour, "5m"},
		{7 * 24 * time.Hour, "30m"},
		{30 * 24 * time.Hour, "1h"},
	}

	for _, tc := range tests {
		if got := pickAutoBucket(tc.span); got != tc.want {
			t.Errorf("pickAutoBucket(%v) = %q, want %q", tc.span, got, tc.want)
		}
	}
}

func TestParseRelativeOrAbsoluteTime(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

	got, err := parseRelativeOrAbsoluteTime("4h", now, time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := now.Add(-4 * time.Hour)
	if !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	gotNow, err := parseRelativeOrAbsoluteTime("now", now, time.Hour)
	if err != nil || !gotNow.Equal(now) {
		t.Fatalf("now = (%v, %v), want (%v, nil)", gotNow, err, now)
	}

	abs := "2026-12-20T08:30:00Z"
	gotAbs, err := parseRelativeOrAbsoluteTime(abs, now, time.Hour)
	if err != nil {
		t.Fatalf("unexpected error for RFC3339: %v", err)
	}
	if gotAbs.Format(time.RFC3339) != abs {
		t.Fatalf("got %v, want %v", gotAbs.Format(time.RFC3339), abs)
	}

	if _, err := parseRelativeOrAbsoluteTime("not-a-time", now, time.Hour); err == nil {
		t.Fatal("expected error for invalid time string")
	}
}

func TestParseHistoryLimit(t *testing.T) {
	tests := []struct {
		raw      string
		def, max int
		want     int
	}{
		{"", 1000, 1000, 1000},
		{"abc", 1000, 1000, 1000},
		{"0", 1000, 1000, 1000},
		{"-10", 1000, 1000, 1000},
		{"24", 1000, 1000, 24},
		{" 50 ", 1000, 1000, 50},
		{"5000", 1000, 1000, 1000},
		{"5000", 3000, 3000, 3000},
	}

	for _, tc := range tests {
		if got := parseHistoryLimit(tc.raw, tc.def, tc.max); got != tc.want {
			t.Errorf("parseHistoryLimit(%q, %d, %d) = %d, want %d", tc.raw, tc.def, tc.max, got, tc.want)
		}
	}
}
