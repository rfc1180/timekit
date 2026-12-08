package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseTimeFormats(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		input        string
		wantUnixS    int64
		wantUnixNS   int64
		wantDetected string
	}{
		{"now_explicit", "now", now.Unix(), now.UnixNano(), "now"},
		{"now_empty", "", now.Unix(), now.UnixNano(), "now"},
		{"unix_s_10digits", "1700000000", 1700000000, 1700000000 * 1e9, "unix_s"},
		{"unix_s_zero", "0", 0, 0, "unix_s"},
		{"unix_s_negative", "-86400", -86400, -86400 * 1e9, "unix_s"},
		{"unix_ms_13digits", "1700000000123", 1700000000, 1700000000123000000, "unix_ms"},
		{"unix_us_16digits", "1700000000123456", 1700000000, 1700000000123456000, "unix_us"},
		{"unix_ns_19digits", "1700000000123456789", 1700000000, 1700000000123456789, "unix_ns"},
		{"rfc3339_utc", "2023-11-14T22:13:20Z", 1700000000, 1700000000 * 1e9, "rfc3339"},
		{"rfc3339_offset", "2023-11-14T17:13:20-05:00", 1700000000, 1700000000 * 1e9, "rfc3339"},
		{"rfc1123", "Tue, 14 Nov 2023 22:13:20 UTC", 1700000000, 1700000000 * 1e9, "rfc1123"},
		{"iso8601_no_tz", "2023-11-14T22:13:20", 1700000000, 1700000000 * 1e9, "iso8601"},
		{"datetime_space", "2023-11-14 22:13:20", 1700000000, 1700000000 * 1e9, "datetime"},
		{"date_only", "2023-11-14", 1699920000, 1699920000 * 1e9, "date"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, detected, err := ParseTime(tc.input, now)
			if err != nil {
				t.Fatalf("ParseTime(%q) unexpected error: %v", tc.input, err)
			}
			if detected != tc.wantDetected {
				t.Errorf("detected = %q, want %q", detected, tc.wantDetected)
			}
			if got.Unix() != tc.wantUnixS {
				t.Errorf("Unix() = %d, want %d", got.Unix(), tc.wantUnixS)
			}
			if got.UnixNano() != tc.wantUnixNS {
				t.Errorf("UnixNano() = %d, want %d", got.UnixNano(), tc.wantUnixNS)
			}
		})
	}
}

func TestParseTimeErrors(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	for _, bad := range []string{"not-a-date", "2023-13-45", "123abc", "99999999999999999999999"} {
		if _, _, err := ParseTime(bad, now); err == nil {
			t.Errorf("ParseTime(%q) expected error, got nil", bad)
		}
	}
}

func TestParseDuration(t *testing.T) {
	tests := []struct {
		input string
		want  time.Duration
	}{
		{"+3d4h", 3*24*time.Hour + 4*time.Hour},
		{"-2w", -14 * 24 * time.Hour},
		{"1w2d3h4m5s", (7+2)*24*time.Hour + 3*time.Hour + 4*time.Minute + 5*time.Second},
		{"+1.5h", 90 * time.Minute},
		{"-500ms", -500 * time.Millisecond},
		{"45s", 45 * time.Second},
	}

	for _, tc := range tests {
		got, err := ParseDuration(tc.input)
		if err != nil {
			t.Fatalf("ParseDuration(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseDuration(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}

	for _, bad := range []string{"", "+", "-", "3x", "abc", "10", "+3d-2h"} {
		if _, err := ParseDuration(bad); err == nil {
			t.Errorf("ParseDuration(%q) expected error, got nil", bad)
		}
	}
}

func TestFormatRelative(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		target time.Time
		want   string
	}{
		{now, "just now"},
		{now.Add(500 * time.Millisecond), "just now"},
		{now.Add(2*24*time.Hour + 3*time.Hour + 15*time.Minute), "in 2d 3h"},
		{now.Add(-(5*time.Hour + 12*time.Minute + 30*time.Second)), "5h 12m ago"},
		{now.Add(42 * time.Second), "in 42s"},
		{now.Add(-90 * time.Second), "1m 30s ago"},
	}

	for _, tc := range tests {
		if got := FormatRelative(tc.target, now); got != tc.want {
			t.Errorf("FormatRelative(%v) = %q, want %q", tc.target, got, tc.want)
		}
	}
}

func TestTimezonesAndJSON(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var out, errBuf bytes.Buffer

	code := run([]string{"1700000000", "--tz", "UTC,America/New_York,Europe/London,Asia/Tokyo", "--json"}, now, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, errBuf.String())
	}

	var info TimeInfo
	if err := json.Unmarshal(out.Bytes(), &info); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if info.UnixS != 1700000000 || info.UnixMS != 1700000000000 {
		t.Errorf("unexpected unix values: s=%d ms=%d", info.UnixS, info.UnixMS)
	}
	if info.RFC3339 != "2023-11-14T22:13:20Z" {
		t.Errorf("RFC3339 = %q, want 2023-11-14T22:13:20Z", info.RFC3339)
	}
	if len(info.Zones) != 4 {
		t.Fatalf("len(Zones) = %d, want 4", len(info.Zones))
	}
	if info.Zones[1].Zone != "America/New_York" || info.Zones[1].Offset != "-05:00" {
		t.Errorf("unexpected NY zone: %+v", info.Zones[1])
	}
	if info.Zones[3].Zone != "Asia/Tokyo" || info.Zones[3].Offset != "+09:00" {
		t.Errorf("unexpected Tokyo zone: %+v", info.Zones[3])
	}
}

func TestCLIAddAndDiff(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	t.Run("add_days_hours_json", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := run([]string{"add", "2026-06-15T12:00:00Z", "+3d4h", "--json"}, now, &out, &errBuf)
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errBuf.String())
		}
		var info TimeInfo
		if err := json.Unmarshal(out.Bytes(), &info); err != nil {
			t.Fatalf("json decode: %v", err)
		}
		if info.RFC3339 != "2026-06-18T16:00:00Z" {
			t.Errorf("RFC3339 = %q, want 2026-06-18T16:00:00Z", info.RFC3339)
		}
	})

	t.Run("add_negative_weeks", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := run([]string{"add", "now", "-2w", "--json"}, now, &out, &errBuf)
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errBuf.String())
		}
		var info TimeInfo
		if err := json.Unmarshal(out.Bytes(), &info); err != nil {
			t.Fatalf("json decode: %v", err)
		}
		if info.RFC3339 != "2026-06-01T12:00:00Z" {
			t.Errorf("RFC3339 = %q, want 2026-06-01T12:00:00Z", info.RFC3339)
		}
	})

	t.Run("diff_forward_json", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := run([]string{"diff", "2026-06-15T12:00:00Z", "2026-06-18T16:15:20Z", "--json"}, now, &out, &errBuf)
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errBuf.String())
		}
		var diff DiffInfo
		if err := json.Unmarshal(out.Bytes(), &diff); err != nil {
			t.Fatalf("json decode: %v", err)
		}
		if diff.Human != "3d 4h 15m 20s" || diff.Direction != "forward" || diff.TotalSeconds != 274520 {
			t.Errorf("unexpected diff: %+v", diff)
		}
	})

	t.Run("diff_backward_text", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := run([]string{"diff", "2026-06-16T00:00:00Z", "2026-06-15T00:00:00Z"}, now, &out, &errBuf)
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errBuf.String())
		}
		if !strings.Contains(out.String(), "-1d (backward)") || !strings.Contains(out.String(), "-86400") {
			t.Errorf("unexpected text diff output:\n%s", out.String())
		}
	})
}

func TestCLIMiscAndErrors(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	t.Run("default_now_text", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run(nil, now, &out, &errBuf); code != 0 {
			t.Fatalf("exit %d: %s", code, errBuf.String())
		}
		if !strings.Contains(out.String(), "2026-06-15T12:00:00Z") || !strings.Contains(out.String(), "just now") {
			t.Errorf("unexpected output:\n%s", out.String())
		}
	})

	t.Run("version_and_help", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{"--version"}, now, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "timekit ") {
			t.Errorf("version failed: code=%d out=%q", code, out.String())
		}
		out.Reset()
		if code := run([]string{"--help"}, now, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "Usage:") {
			t.Errorf("help failed: code=%d out=%q", code, out.String())
		}
	})

	errorCases := [][]string{
		{"--unknown-flag"},
		{"--tz"},
		{"1700000000", "--tz", "Mars/Olympus"},
		{"not-a-timestamp"},
		{"add", "now"},
		{"add", "now", "+5y"},
		{"diff", "now"},
		{"parse", "a", "b"},
	}
	for _, args := range errorCases {
		var out, errBuf bytes.Buffer
		if code := run(args, now, &out, &errBuf); code == 0 {
			t.Errorf("run(%v) expected non-zero exit code, got 0 (stdout: %s)", args, out.String())
		}
	}
}
