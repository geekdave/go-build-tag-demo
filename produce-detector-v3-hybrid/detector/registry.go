// Package detector defines the Detector interface and the global registry.
//
// This is the analog of the real resourcedetectionprocessor's internal package:
// it defines the shared contract (the interface) and the central registry map
// that NewFactory (or RunAll here) reads from.
//
// Crucially, this package has NO knowledge of apple, banana, or carrot.
// It never imports them. The registration files (register_*.go) are what
// wire the submodules into this registry — and those files are build-tag gated.
package detector

import "fmt"

// Detector is the interface every produce detector must implement.
// In the real RDP this is internal.Detector with a Detect(ctx) method.
type Detector interface {
	Name() string
	Detect() string
}

// DetectorFactory is a function that constructs a Detector.
// In the real RDP this is internal.DetectorFactory.
type DetectorFactory func() Detector

// GlobalDetectorRegistry maps detector names to their factory functions.
// This starts empty. Registration files populate it via init().
// This is the direct analog of braydonk's proposed GlobalDetectorRegistry.
var GlobalDetectorRegistry = map[string]DetectorFactory{}

// RunAll is the analog of NewFactory: it reads from the registry and
// runs whatever detectors have been registered.
func RunAll() {
	if len(GlobalDetectorRegistry) == 0 {
		fmt.Println("No detectors registered.")
		fmt.Println("")
		fmt.Println("Default build includes all detectors. To slim the binary:")
		fmt.Println("  go run -tags no_produce .                      # none")
		fmt.Println("  go run -tags \"no_produce apple\" .              # apple only")
		fmt.Println("  go run -tags \"no_produce apple carrot\" .       # apple + carrot")
		return
	}

	fmt.Printf("Running %d detector(s):\n\n", len(GlobalDetectorRegistry))
	for _, factory := range GlobalDetectorRegistry {
		d := factory()
		fmt.Printf("  [%s] %s\n", d.Name(), d.Detect())
	}
}
