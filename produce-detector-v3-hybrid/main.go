package main

import (
	// main.go never changes regardless of which detectors you want.
	// Build tags on the register_*.go files control what gets compiled in.
	// This mirrors how the real resourcedetectionprocessor factory works:
	// NewFactory reads from the registry, not from a hardcoded list.
	"github.com/example/produce-detector/detector"
)

func main() {
	detector.RunAll()
}
