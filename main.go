package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"
)

var version = "dev"

type cliOptions struct {
	jsonOut bool
	zones   []string
	help    bool
	version bool
}

func main() {
	os.Exit(run(os.Args[1:], time.Now(), os.Stdout, os.Stderr))
}

func run(args []string, now time.Time, stdout, stderr io.Writer) int {
	if err := execute(args, now, stdout); err != nil {
		fmt.Fprintf(stderr, "timekit: %v\n", err)
		return 1
	}
	return 0
}

func execute(args []string, now time.Time, stdout io.Writer) error {
	opts, pos, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		printUsage(stdout)
		return nil
	}
	if opts.version {
		fmt.Fprintf(stdout, "timekit %s\n", version)
		return nil
	}
	if len(pos) == 0 {
		return handleParse("now", now, opts, stdout)
	}

	switch pos[0] {
	case "help":
		printUsage(stdout)
		return nil
	case "parse":
		if len(pos) > 2 {
			return fmt.Errorf("parse accepts at most one timestamp argument")
		}
		val := "now"
		if len(pos) == 2 {
			val = pos[1]
		}
		return handleParse(val, now, opts, stdout)
	case "add":
		if len(pos) != 3 {
			return fmt.Errorf("usage: timekit add <time|now> <+/-duration>")
		}
		return handleAdd(pos[1], pos[2], now, opts, stdout)
	case "diff":
		if len(pos) != 3 {
			return fmt.Errorf("usage: timekit diff <timeA> <timeB>")
		}
		return handleDiff(pos[1], pos[2], now, opts, stdout)
	default:
		if len(pos) > 1 {
			return fmt.Errorf("unexpected arguments %q (try `timekit --help`)", strings.Join(pos[1:], " "))
		}
		return handleParse(pos[0], now, opts, stdout)
	}
}

func parseArgs(args []string) (cliOptions, []string, error) {
	var opts cliOptions
	var pos []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return opts, append(pos, args[i+1:]...), nil
		case arg == "-h" || arg == "--help":
			opts.help = true
		case arg == "-v" || arg == "--version":
			opts.version = true
		case arg == "-j" || arg == "--json":
			opts.jsonOut = true
		case arg == "-z" || arg == "--tz":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("flag %s requires a comma-separated timezone list", arg)
			}
			i++
			opts.zones = append(opts.zones, splitZones(args[i])...)
		case strings.HasPrefix(arg, "--tz="):
			opts.zones = append(opts.zones, splitZones(strings.TrimPrefix(arg, "--tz="))...)
		case strings.HasPrefix(arg, "--"):
			return opts, nil, fmt.Errorf("unknown flag %q", arg)
		default:
			pos = append(pos, arg)
		}
	}
	return opts, pos, nil
}

func splitZones(raw string) []string {
	var out []string
	for _, z := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(z); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func handleParse(input string, now time.Time, opts cliOptions, stdout io.Writer) error {
	t, detected, err := ParseTime(input, now)
	if err != nil {
		return err
	}
	return renderTimeInfo(input, detected, t, now, opts, stdout)
}

func handleAdd(baseInput, durInput string, now time.Time, opts cliOptions, stdout io.Writer) error {
	base, _, err := ParseTime(baseInput, now)
	if err != nil {
		return err
	}
	d, err := ParseDuration(durInput)
	if err != nil {
		return err
	}
	return renderTimeInfo(baseInput+" "+durInput, "add", base.Add(d), now, opts, stdout)
}

func handleDiff(aInput, bInput string, now time.Time, opts cliOptions, stdout io.Writer) error {
	a, _, err := ParseTime(aInput, now)
	if err != nil {
		return err
	}
	b, _, err := ParseTime(bInput, now)
	if err != nil {
		return err
	}
	diff := ComputeDiff(a, b)
	if opts.jsonOut {
		return writeJSON(diff, stdout)
	}
	fmt.Fprintf(stdout, "From:      %s\nTo:        %s\nDelta:     %s (%s)\nSeconds:   %s\nHours:     %.2f\nDays:      %.2f\n",
		diff.From, diff.To, diff.Human, diff.Direction, formatFloat(diff.TotalSeconds), diff.TotalHours, diff.TotalDays)
	return nil
}

func renderTimeInfo(input, detected string, t, now time.Time, opts cliOptions, stdout io.Writer) error {
	info, err := BuildTimeInfo(input, detected, t, now, opts.zones)
	if err != nil {
		return err
	}
	if opts.jsonOut {
		return writeJSON(info, stdout)
	}
	fmt.Fprintf(stdout, "UTC:       %s\nLocal:     %s\nRFC3339:   %s\nUnix (s):  %d\nUnix (ms): %d\nRelative:  %s\n",
		info.UTC, info.Local, info.RFC3339, info.UnixS, info.UnixMS, info.Relative)
	if len(info.Zones) > 0 {
		fmt.Fprintln(stdout, "\nTimezones:")
		maxW := 0
		for _, z := range info.Zones {
			maxW = max(maxW, len(z.Zone))
		}
		for _, z := range info.Zones {
			fmt.Fprintf(stdout, "  %-*s  %s (%s)\n", maxW, z.Zone, z.Formatted, z.Offset)
		}
	}
	return nil
}

func writeJSON(v any, stdout io.Writer) error {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func formatFloat(f float64) string {
	if math.Abs(f-math.Round(f)) < 1e-9 {
		return fmt.Sprintf("%.0f", f)
	}
	return fmt.Sprintf("%.3f", f)
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `timekit - Unix/ISO-8601 timestamp converter, world clock, and duration math

Usage:
  timekit [value] [--tz ZONES] [--json]
  timekit parse [value] [--tz ZONES] [--json]
  timekit add <time|now> <+/-duration> [--tz ZONES] [--json]
  timekit diff <timeA> <timeB> [--json]

Formats:
  now, Unix s (10d) / ms (13d) / us (16d) / ns (19d),
  RFC3339 / ISO-8601, RFC1123, YYYY-MM-DD[ HH:MM:SS]

Durations:
  Signed combinations of w, d, h, m, s, ms (e.g. +3d4h, -2w, +90m)

Flags:
  --tz, -z <zones>   Comma-separated IANA timezones (e.g. UTC,America/New_York,Asia/Tokyo)
  --json, -j         Output machine-readable JSON
  --version, -v      Print version
  --help, -h         Show this help
`)
}
