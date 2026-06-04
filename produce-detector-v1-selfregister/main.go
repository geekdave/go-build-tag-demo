package main

import (
	"github.com/example/produce-detector/detector"

	// EXPERIMENT: comment/uncomment these imports to control which detectors run.
	//
	// Each import triggers that package's init() function, which calls detector.Register().
	// The detector package itself has no knowledge of weather, moon, sysinfo, or iss —
	// it just runs whatever registered itself.
	//
	// This is the self-registration pattern (also used by database/sql drivers).
	// The cost: you control inclusion here in main.go, via imports.
	// The limitation: this file must be edited to add/remove detectors.
	// In a library context (not a binary), callers do this in their own main.go.

	_ "github.com/example/produce-detector/detector/iss"
	_ "github.com/example/produce-detector/detector/moon"
	_ "github.com/example/produce-detector/detector/neo"
	_ "github.com/example/produce-detector/detector/sysinfo"
	_ "github.com/example/produce-detector/detector/weather"
)

// The blank import `_` means: "import this package for its side effects only."
// The side effect is the init() function running and registering the detector.
// We don't use any exported symbols from the detector packages directly.

func main() {
	detector.RunAll()
}
