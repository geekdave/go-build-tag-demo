# produce-detector v1 — Self-Registration Pattern

This version uses the **self-registration via `init()`** pattern.
Each detector registers itself when its package is imported.
The core registry knows nothing about any specific detector.

## The key insight

The `detector` package defines the interface and registry.
The `weather`, `moon`, `sysinfo`, and `iss` packages each call `detector.Register()` in their `init()`.
`main.go` controls which detectors are active by choosing which packages to import (using `_`).

This is the same pattern Go's `database/sql` uses for drivers:
you import `_ "github.com/lib/pq"` and Postgres registers itself.

## The detectors

| Package | What it observes | Dependencies |
|---------|-----------------|--------------|
| `weather` | Current conditions via wttr.in (IP-geolocated) | stdlib only |
| `moon` | Current lunar phase | `IvanMenshykov/MoonPhase` |
| `sysinfo` | CPU cores/usage, RAM total/usage | `shirou/gopsutil/v3` |
| `iss` | ISS latitude/longitude right now | stdlib only |
| `neo` | There is no spoon | `geekdave/go-neo` |

## Build it

```bash
make          # builds all five binaries into bin/
make detect-weather   # builds one
make clean    # removes bin/
```

## Run it

```bash
# All four detectors (default main.go)
go run .

# Or run a pre-built binary:
./bin/detect-all
./bin/detect-weather
```

## The limitation this pattern has vs. build tags

You must edit `main.go` to change which detectors compile in.
In a library (not a binary you control), this is the caller's responsibility.
But you can't do it at build time without editing source — that's what build tags solve.

See v2 for the build tags approach.

## What to observe

```bash
# Build all binaries and compare sizes
make
ls -lh bin/

# Inspect what symbols are compiled in
go tool nm bin/detect-all | grep -E "weather|moon|sysinfo|iss"
go tool nm bin/detect-weather | grep -E "weather|moon|sysinfo|iss"
```

The `go tool nm` output is the conceptual equivalent of a security scanner
finding dependencies in your binary — it shows you exactly what's compiled in,
whether or not it's ever called.

The size difference is dramatic: `gopsutil` alone brings in platform-specific
OS introspection code; `MoonPhase` adds astronomical calculation tables.
None of that is present in the weather-only binary.
