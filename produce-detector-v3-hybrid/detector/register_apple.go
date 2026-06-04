//go:build !no_produce || apple

// This file is the registration shim for the apple detector.
//
// The build constraint means:
//   - Compile this file if `no_produce` tag is NOT set (default — all detectors in)
//   - OR compile this file if `apple` tag IS set (explicit opt-in)
//
// This gives us backward-compatible default behavior (everything included)
// while allowing users to opt into a slim build:
//   go build -tags no_produce           → no detectors
//   go build -tags "no_produce apple"   → apple only
//
// IMPORTANT: This file lives in the ROOT module, not inside the apple submodule.
// The apple submodule is a pure implementation package — it has no init(),
// no build tags, no registry knowledge. It just defines AppleDetector.
// The root module is what decides whether to import and register it.
//
// This is exactly the pattern braydonk described in issue #47218.

package detector

import (
	"github.com/example/produce-detector/detector/apple"
)

func init() {
	GlobalDetectorRegistry["apple"] = func() Detector {
		return apple.NewDetector()
	}
}
