// Package apple implements a produce detector for apples.
// Importing this package is sufficient to register it — no other wiring needed.
package apple

import "github.com/example/produce-detector/detector"

// AppleDetector detects apple-related environment information.
type AppleDetector struct{}

func (a *AppleDetector) Name() string { return "apple" }

func (a *AppleDetector) Detect() string {
	// In a real detector this would interrogate the environment —
	// cloud metadata APIs, env vars, etc.
	return "detected: variety=Honeycrisp, season=autumn, color=red"
}

// init runs automatically when this package is imported.
// This is the self-registration pattern: the detector announces itself
// to the registry without the registry needing to know it exists.
func init() {
	detector.Register(&AppleDetector{})
}
