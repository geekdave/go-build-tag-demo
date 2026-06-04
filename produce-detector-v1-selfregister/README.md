# produce-detector v1 — Self-Registration Pattern

This version uses the **self-registration via `init()`** pattern.
Each detector registers itself when its package is imported.
The core registry knows nothing about any specific detector.

## The key insight

The `detector` package defines the interface and registry.
The `apple`, `banana`, and `carrot` packages each call `detector.Register()` in their `init()`.
`main.go` controls which detectors are active by choosing which packages to import (using `_`).

This is the same pattern Go's `database/sql` uses for drivers:
you import `_ "github.com/lib/pq"` and Postgres registers itself.

## Run it

```bash
# All three detectors (default main.go)
go run .

# To simulate "only apple": comment out banana and carrot imports in main.go, then:
go run .
```

## The limitation this pattern has vs. build tags

You must edit `main.go` to change which detectors compile in.
In a library (not a binary you control), this is the caller's responsibility.
But you can't do it at build time without editing source — that's what build tags solve.

See v2 for the build tags approach.

## What to observe

```bash
# Build the binary and check its size
go build -o detect-all .
ls -lh detect-all

# Now comment out banana and carrot in main.go and rebuild
go build -o detect-apple-only .
ls -lh detect-apple-only

# Inspect what symbols are compiled in (look for banana/carrot)
go tool nm detect-all | grep -E "apple|banana|carrot"
go tool nm detect-apple-only | grep -E "apple|banana|carrot"
```

The `go tool nm` output is the conceptual equivalent of a security scanner
finding dependencies in your binary — it shows you exactly what's compiled in,
whether or not it's ever called.
