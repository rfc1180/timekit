# timekit

[![CI](https://github.com/rfc1180/timekit/actions/workflows/ci.yml/badge.svg)](https://github.com/rfc1180/timekit/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Zero-dependency Go CLI for Unix/ISO-8601 timestamp conversion, multi-timezone world clocks, and duration math. Embeds the IANA timezone database (`time/tzdata`) so it works even inside minimal scratch or Alpine containers.

## Example

```text
$ timekit 1700000000 --tz UTC,America/New_York,Europe/London,Asia/Tokyo
UTC:       2023-11-14 22:13:20 UTC
Local:     2023-11-14 22:13:20 UTC (+00:00)
RFC3339:   2023-11-14T22:13:20Z
Unix (s):  1700000000
Unix (ms): 1700000000000
Relative:  943d 13h ago

Timezones:
  UTC               2023-11-14 22:13:20 UTC (+00:00)
  America/New_York  2023-11-14 17:13:20 EST (-05:00)
  Europe/London     2023-11-14 22:13:20 GMT (+00:00)
  Asia/Tokyo        2023-11-15 07:13:20 JST (+09:00)
```

```text
$ timekit add 2026-06-15T12:00:00Z +3d4h
UTC:       2026-06-18 16:00:00 UTC
Local:     2026-06-18 16:00:00 UTC (+00:00)
RFC3339:   2026-06-18T16:00:00Z
Unix (s):  1781798400
Unix (ms): 1781798400000
Relative:  in 3d 4h
```

```text
$ timekit diff 2026-06-15T12:00:00Z 2026-06-18T16:15:20Z
From:      2026-06-15T12:00:00Z
To:        2026-06-18T16:15:20Z
Delta:     3d 4h 15m 20s (forward)
Seconds:   274520
Hours:     76.26
Days:      3.18
```

## Install

**Homebrew:**

```sh
brew install rfc1180/tap/timekit
```

**Go:**

```sh
go install github.com/rfc1180/timekit@latest
```

**Prebuilt binaries:** download tarballs and `checksums.txt` from [GitHub Releases](https://github.com/rfc1180/timekit/releases).

## Usage

```text
timekit [value] [--tz ZONES] [--json]
timekit parse [value] [--tz ZONES] [--json]
timekit add <time|now> <+/-duration> [--tz ZONES] [--json]
timekit diff <timeA> <timeB> [--json]
```

### Supported timestamp inputs

- `now` (or omitted)
- Unix epochs (auto-detected by digit length): seconds (`10` digits), milliseconds (`13` digits), microseconds (`16` digits), nanoseconds (`19` digits), plus negative/small epochs
- RFC3339 / ISO-8601 (`2026-06-15T12:00:00Z`, `2026-06-15T14:00:00+02:00`)
- RFC1123 (`Tue, 14 Nov 2023 22:13:20 UTC`)
- Date & datetime (`2026-06-15`, `2026-06-15 12:00:00`)

### Supported durations (`add`)

Signed combinations of `w` (weeks), `d` (days), `h` (hours), `m` (minutes), `s` (seconds), and `ms` (milliseconds): e.g. `+3d4h`, `-2w`, `+1.5h`.

### Flags

| Flag | Description |
| --- | --- |
| `--tz`, `-z <zones>` | Comma-separated IANA timezones (e.g. `UTC,America/New_York,Asia/Tokyo`) |
| `--json`, `-j` | Emit machine-readable JSON |
| `--version`, `-v` | Print version |
| `--help`, `-h` | Print usage |

## Related

- [cronpeek](https://github.com/rfc1180/cronpeek) — Zero-dependency Go CLI to explain cron expressions and preview upcoming runs.
- [icalpeek](https://github.com/rfc1180/icalpeek) — Zero-dependency Go CLI to inspect `.ics` calendar files and recurrence rules.

## License

[MIT](LICENSE)
