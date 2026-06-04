// Package detector defines the Detector interface and the global registry.
// This package knows nothing about apple, banana, or carrot.
// Detectors register themselves by importing their package — the core never
// needs to reference them directly.
package detector

import "fmt"

// Detector is the interface every produce detector must implement.
type Detector interface {
	Name() string
	Detect() string
}

// registry holds whatever detectors have registered themselves via Register().
// It starts empty — nothing is in here until an init() function populates it.
var registry []Detector

// Register adds a detector to the global registry.
// It is called from each detector's init() function.
func Register(d Detector) {
	registry = append(registry, d)
}

// RunAll executes every registered detector and prints results.
// If nothing registered, it says so clearly.
func RunAll() {
	if len(registry) == 0 {
		fmt.Println("No detectors registered. Import a detector package to enable it.")
		return
	}
	fmt.Printf("Running %d detector(s):\n\n", len(registry))
	for _, d := range registry {
		fmt.Printf("  [%s] %s\n", d.Name(), d.Detect())
	}
}
