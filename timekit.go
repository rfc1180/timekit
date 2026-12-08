package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

type ZoneTime struct {
	Zone      string `json:"zone"`
	Formatted string `json:"formatted"`
	RFC3339   string `json:"rfc3339"`
	Offset    string `json:"offset"`
}

type TimeInfo struct {
	Input     string     `json:"input"`
	Detected  string     `json:"detected"`
	UTC       string     `json:"utc"`
	Local     string     `json:"local"`
	RFC3339   string     `json:"rfc3339"`
	UnixS     int64      `json:"unix_s"`
	UnixMS    int64      `json:"unix_ms"`
	UnixUS    int64      `json:"unix_us"`
	UnixNS    int64      `json:"unix_ns"`
	Relative  string     `json:"relative"`
	Zones     []ZoneTime `json:"zones,omitempty"`
	Timestamp time.Time  `json:"-"`
}

type DiffInfo struct {
	From         string  `json:"from"`
	To           string  `json:"to"`
	Direction    string  `json:"direction"`
	Human        string  `json:"human"`
	Days         int64   `json:"days"`
	Hours        int64   `json:"hours"`
	Minutes      int64   `json:"minutes"`
	Seconds      int64   `json:"seconds"`
	TotalSeconds float64 `json:"total_seconds"`
	TotalMinutes float64 `json:"total_minutes"`
	TotalHours   float64 `json:"total_hours"`
	TotalDays    float64 `json:"total_days"`
}

var textLayouts = []struct{ name, layout string }{
	{"rfc3339", time.RFC3339Nano},
	{"rfc1123z", time.RFC1123Z},
	{"rfc1123", time.RFC1123},
	{"rfc822z", time.RFC822Z},
	{"rfc822", time.RFC822},
	{"iso8601", "2006-01-02T15:04:05.999999999"},
	{"iso8601", "2006-01-02T15:04:05"},
	{"datetime_tz", "2006-01-02 15:04:05.999999999Z07:00"},
	{"datetime_tz", "2006-01-02 15:04:05Z07:00"},
	{"datetime_tz", "2006-01-02 15:04:05.999999999 MST"},
	{"datetime_tz", "2006-01-02 15:04:05 MST"},
	{"datetime", "2006-01-02 15:04:05.999999999"},
	{"datetime", "2006-01-02 15:04:05"},
	{"datetime", "2006-01-02 15:04"},
	{"date", "2006-01-02"},
}

// ParseTime auto-detects Unix s/ms/us/ns, RFC3339/ISO-8601, RFC1123, date/datetime, or "now".
func ParseTime(input string, now time.Time) (time.Time, string, error) {
	s := strings.TrimSpace(input)
	if s == "" || strings.EqualFold(s, "now") {
		return now, "now", nil
	}
	if t, kind, ok, err := parseUnixInteger(s); ok {
		return t, kind, err
	}
	for _, c := range textLayouts {
		if t, err := time.Parse(c.layout, s); err == nil {
			return t, c.name, nil
		}
	}
	return time.Time{}, "", fmt.Errorf("cannot parse time %q (expected unix s/ms/us/ns, RFC3339, RFC1123, YYYY-MM-DD[ HH:MM:SS], or now)", input)
}

func parseUnixInteger(s string) (time.Time, string, bool, error) {
	digits := strings.TrimLeft(s, "+-")
	if len(s)-len(digits) > 1 || len(digits) == 0 {
		return time.Time{}, "", false, nil
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return time.Time{}, "", false, nil
		}
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Time{}, "", true, fmt.Errorf("unix timestamp %q out of int64 range: %w", s, err)
	}
	switch {
	case len(digits) <= 11:
		return time.Unix(val, 0).UTC(), "unix_s", true, nil
	case len(digits) <= 14:
		return time.UnixMilli(val).UTC(), "unix_ms", true, nil
	case len(digits) <= 17:
		return time.UnixMicro(val).UTC(), "unix_us", true, nil
	default:
		return time.Unix(0, val).UTC(), "unix_ns", true, nil
	}
}

var durationUnits = map[string]time.Duration{
	"w":  7 * 24 * time.Hour,
	"d":  24 * time.Hour,
	"h":  time.Hour,
	"m":  time.Minute,
	"s":  time.Second,
	"ms": time.Millisecond,
}

// ParseDuration parses signed combinations of w, d, h, m, s, ms (e.g. "+3d4h", "-2w").
func ParseDuration(input string) (time.Duration, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	sign := int64(1)
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("invalid duration %q", input)
	}

	var total time.Duration
	for len(s) > 0 {
		i, hasDot := 0, false
		for i < len(s) && ((s[i] >= '0' && s[i] <= '9') || (s[i] == '.' && !hasDot)) {
			hasDot = hasDot || s[i] == '.'
			i++
		}
		if i == 0 || (i == 1 && s[0] == '.') {
			return 0, fmt.Errorf("invalid duration %q: expected number before %q", input, s)
		}
		num, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return 0, fmt.Errorf("invalid duration %q: %w", input, err)
		}
		s = s[i:]

		j := 0
		for j < len(s) && ((s[j] >= 'a' && s[j] <= 'z') || (s[j] >= 'A' && s[j] <= 'Z')) {
			j++
		}
		if j == 0 {
			return 0, fmt.Errorf("invalid duration %q: missing unit", input)
		}
		unit := strings.ToLower(s[:j])
		s = s[j:]

		mult, ok := durationUnits[unit]
		if !ok {
			return 0, fmt.Errorf("invalid duration %q: unknown unit %q (supported: w, d, h, m, s, ms)", input, unit)
		}
		part := num * float64(mult)
		if math.IsInf(part, 0) || math.IsNaN(part) || math.Abs(part) > math.MaxInt64 {
			return 0, fmt.Errorf("duration %q overflows int64", input)
		}
		total += time.Duration(math.Round(part))
	}
	return time.Duration(sign) * total, nil
}

// BuildTimeInfo formats a timestamp into UTC, Local, RFC3339, Unix epochs, relative delta, and optional timezones.
func BuildTimeInfo(input, detected string, t, now time.Time, zones []string) (TimeInfo, error) {
	utc, local := t.UTC(), t.Local()
	info := TimeInfo{
		Input:     input,
		Detected:  detected,
		UTC:       utc.Format("2006-01-02 15:04:05 MST"),
		Local:     local.Format("2006-01-02 15:04:05 MST (-07:00)"),
		RFC3339:   utc.Format(time.RFC3339),
		UnixS:     utc.Unix(),
		UnixMS:    utc.UnixMilli(),
		UnixUS:    utc.UnixMicro(),
		UnixNS:    utc.UnixNano(),
		Relative:  FormatRelative(t, now),
		Timestamp: utc,
	}
	for _, z := range zones {
		name := strings.TrimSpace(z)
		if name == "" {
			continue
		}
		loc, err := time.LoadLocation(name)
		if err != nil {
			return TimeInfo{}, fmt.Errorf("invalid timezone %q: %w", name, err)
		}
		zt := t.In(loc)
		info.Zones = append(info.Zones, ZoneTime{
			Zone:      name,
			Formatted: zt.Format("2006-01-02 15:04:05 MST"),
			RFC3339:   zt.Format(time.RFC3339),
			Offset:    zt.Format("-07:00"),
		})
	}
	return info, nil
}

func splitDHMS(abs time.Duration) (days, hours, mins, secs int64, parts []string) {
	total := int64(abs / time.Second)
	days, total = total/86400, total%86400
	hours, total = total/3600, total%3600
	mins, secs = total/60, total%60
	for _, item := range []struct {
		v int64
		u string
	}{{days, "d"}, {hours, "h"}, {mins, "m"}, {secs, "s"}} {
		if item.v > 0 {
			parts = append(parts, fmt.Sprintf("%d%s", item.v, item.u))
		}
	}
	return
}

// FormatRelative returns a compact relative time string like "in 2d 3h", "5h 12m ago", or "just now".
func FormatRelative(target, now time.Time) string {
	d := target.Sub(now)
	future := d > 0
	if d < 0 {
		d = -d
	}
	if d < time.Second {
		return "just now"
	}
	_, _, _, _, parts := splitDHMS(d)
	if len(parts) > 2 {
		parts = parts[:2]
	}
	summary := strings.Join(parts, " ")
	if future {
		return "in " + summary
	}
	return summary + " ago"
}

// ComputeDiff calculates the exact delta from a to b (b - a).
func ComputeDiff(a, b time.Time) DiffInfo {
	delta := b.Sub(a)
	dir, prefix, abs := "equal", "", delta
	if delta > 0 {
		dir = "forward"
	} else if delta < 0 {
		dir, prefix, abs = "backward", "-", -delta
	}
	days, hours, mins, secs, parts := splitDHMS(abs)
	if len(parts) == 0 {
		parts = []string{"0s"}
	}
	secFloat := delta.Seconds()
	return DiffInfo{
		From:         a.UTC().Format(time.RFC3339),
		To:           b.UTC().Format(time.RFC3339),
		Direction:    dir,
		Human:        prefix + strings.Join(parts, " "),
		Days:         days,
		Hours:        hours,
		Minutes:      mins,
		Seconds:      secs,
		TotalSeconds: secFloat,
		TotalMinutes: secFloat / 60,
		TotalHours:   secFloat / 3600,
		TotalDays:    secFloat / 86400,
	}
}
