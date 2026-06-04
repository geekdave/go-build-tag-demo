// Package apple implements the apple detector.
// This file contains the implementation and is always compiled.
// Whether it gets *registered* is controlled by apple_register.go and its build tag.
package apple

import "github.com/example/produce-detector/detector"

type AppleDetector struct{}

func (a *AppleDetector) Name() string { return "apple" }

func (a *AppleDetector) Detect() string {
	return "detected: variety=Honeycrisp, season=autumn, color=red"
}

// NewAppleDetector is exported so the registration file can instantiate it.
func NewAppleDetector() detector.Detector {
	return &AppleDetector{}
}
