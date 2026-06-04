# produce-detector v2 — Build Tags Pattern

This version uses **build tags** to control which detectors compile in.
The central `main.go` always imports all detector packages.
Each detector has two files: the implementation (always compiled)
and a registration file (only compiled when its tag is present).

## The key insight vs. v1

In v1, you edited `main.go` to control which detectors registered.
In v2, `main.go` never changes — you control inclusion at build time with `-tags`.

This is closer to how the real `resourcedetection` processor would work
if refactored: the factory continues to exist centrally, but each vendor
detector's registration is gated behind its own build tag.

## File structure per detector

```
detector/apple/
  apple.go           ← always compiled (implementation)
  apple_register.go  ← only compiled with -tags apple (the init() registration)
```

The `//go:build apple` constraint at the top of `apple_register.go` is what
makes this work. Without the tag, that file is invisible to the compiler.

## Experiment commands

```bash
# No tags — binary runs but detects nothing
go run .

# Single detector
go run -tags apple .
go run -tags banana .
go run -tags carrot .

# Combinations
go run -tags "apple carrot" .
go run -tags "apple banana carrot" .

# Build binaries and compare sizes
go build -o detect-none .
go build -tags apple -o detect-apple .
go build -tags "apple banana carrot" -o detect-all .
ls -lh detect-none detect-apple detect-all

# See exactly what's compiled into each binary
# (look for presence/absence of banana and carrot symbols)
go tool nm detect-apple | grep -E "apple|banana|carrot"
go tool nm detect-all   | grep -E "apple|banana|carrot"
```

## The security scanner analogy

`go tool nm detect-all | grep banana` is your security scanner.
It finds banana symbols in the binary whether or not banana is ever called.
That's exactly the problem Oracle hit with the Docker RDP module —
the scanner doesn't care about runtime configuration, only what's compiled in.

`go tool nm detect-apple | grep banana` should return nothing.
That's the fix.

## What this tells you about the real RDP refactor

The build tags approach means:
- One `go.mod` for the whole `processor/resourcedetection` module (simpler to maintain)
- Users building a custom collector with OCB specify tags to get only what they need
- The factory.go pattern survives — only the per-vendor registration files get tagged
- Backward compat: building without any tags (or with an `all` tag) gives current behavior

The open question for the real implementation: how do OCB manifests express build tags?
That's worth investigating before proposing this approach in issue #47218.
