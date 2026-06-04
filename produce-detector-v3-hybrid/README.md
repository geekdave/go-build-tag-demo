# produce-detector v3 — Hybrid Pattern (Submodules + Build Tags)

This version implements the approach proposed by maintainer @braydonk in
[opentelemetry-collector-contrib issue #47218](https://github.com/open-telemetry/opentelemetry-collector-contrib/issues/47218).

It combines two techniques:
- **Separate Go modules** per detector (so transitive dependencies can be truly excluded)
- **Build tags** on registration files (so the default behavior includes everything,
  preserving backward compatibility)

This is the pattern that will inform the real resourcedetection processor refactor.

---

## Why both techniques are needed

Build tags alone (v2) don't fully solve the problem. If the root module's `Config`
struct embeds a vendor-specific type — e.g. `AWS aws.Config` — then the AWS package
is imported regardless of build tags, because `Config` itself references it.
The transitive dependency is pulled in through the config, not through the factory.

Separate modules alone (v1-style) require callers to edit their import lists,
which doesn't map well to OCB-based collector builds.

The hybrid solves both:
- Submodules mean each detector's entire dependency graph is truly isolated
- Build tags on registration files mean the default binary includes everything
  (backward compat), but users can opt into a slim build without editing source

---

## Directory structure

```
produce-detector-v3-hybrid/
├── go.mod                        ← root module
├── go.work                       ← workspace wiring (local dev only)
├── main.go                       ← never changes
└── detector/
    ├── registry.go               ← interface + GlobalDetectorRegistry map
    ├── register_apple.go         ← build-tag gated, imports apple submodule
    ├── register_banana.go        ← build-tag gated, imports banana submodule
    ├── register_carrot.go        ← build-tag gated, imports carrot submodule
    ├── apple/
    │   ├── go.mod                ← own module: no registry knowledge
    │   └── apple.go              ← pure implementation
    ├── banana/
    │   ├── go.mod
    │   └── banana.go
    └── carrot/
        ├── go.mod
        └── carrot.go
```

The registration files (`register_*.go`) are in the **root module**, not inside
the submodules. The submodules are pure implementations — no `init()`, no tags,
no awareness that a registry exists.

---

## What go.work is and why you need it

Normally, when your code imports `github.com/example/produce-detector/detector/apple`,
Go fetches that module from the internet (via a module proxy). That works great
for published modules, but our apple/banana/carrot submodules only exist locally —
they've never been published anywhere.

`go.work` is Go's solution for local multi-module development. It tells the Go
toolchain: "when you see these module paths, use the local directory instead of
fetching from the internet."

The `go.work` file in this project looks like this:

```
go 1.21

use (
    .                    ← the root module
    ./detector/apple     ← the apple submodule
    ./detector/banana
    ./detector/carrot
)
```

**You do not commit `go.work` to a real open source repo** (it's gitignored by
convention). In the real collector-contrib, the CI system uses `go.work` or
explicit `replace` directives in `go.mod` to wire local submodules together
during development. Published releases use the real module proxy.

To regenerate `go.work` from scratch (if you ever need to):
```bash
cd produce-detector-v3-hybrid
go work init .
go work use ./detector/apple ./detector/banana ./detector/carrot
```

---

## Build and run experiments

```bash
cd produce-detector-v3-hybrid

# Default: all detectors included (backward compatible)
go run .

# Slim build: opt out of everything first, then opt back in selectively
go run -tags no_produce .                        # no detectors
go run -tags "no_produce apple" .                # apple only
go run -tags "no_produce apple carrot" .         # apple + carrot, no banana
go run -tags "no_produce apple banana carrot" .  # all (same as default)
```

---

## Verify the dependency graph with go tool nm

This is the most important experiment — it shows you what the security scanner sees.

```bash
# Build binaries for comparison
go build -o detect-all .
go build -tags no_produce -o detect-none .
go build -tags "no_produce apple" -o detect-apple-only .

# Compare sizes
ls -lh detect-all detect-none detect-apple-only

# Inspect compiled symbols — look for presence/absence of banana and carrot
go tool nm detect-all | grep -E "apple|banana|carrot"
go tool nm detect-apple-only | grep -E "apple|banana|carrot"
go tool nm detect-none | grep -E "apple|banana|carrot"
```

In `detect-apple-only`, you should see apple symbols and NO banana or carrot symbols.
That's the fix. A security scanner finding a vulnerability in banana's dependencies
would not trigger on a binary built with `-tags "no_produce apple"`.

---

## How this maps to the real resourcedetection processor

| This demo | Real RDP |
|---|---|
| `detector.Detector` interface | `internal.Detector` interface |
| `GlobalDetectorRegistry` map | `internal.NewProviderFactory(map[...])` |
| `register_apple.go` | `register_oraclecloud.go` (proposed new file) |
| `detector/apple/go.mod` | `processor/resourcedetectionprocessor/internal/oraclecloud/go.mod` |
| `go.work` | CI-managed workspace or `replace` directives |
| `-tags no_produce` | `-tags remove_all_detectors` (braydonk's naming) |
| `-tags apple` | `-tags enable_oraclecloud_detector` |

The `main.go` analog in the real world is the OCB-generated collector binary.
Users never edit it — they control their build via `builder.yaml` and build tags
passed through their build toolchain.

---

## The open question this demo doesn't answer

How does OCB (the OpenTelemetry Collector Builder) pass build tags through to the
generated binary's build step? This needs to be verified against current OCB
documentation before proposing this approach in issue #47218. If OCB doesn't
support passing arbitrary build tags, the ergonomics of this approach for end
users need to be reconsidered.

This is worth raising explicitly in the issue before writing implementation code.
