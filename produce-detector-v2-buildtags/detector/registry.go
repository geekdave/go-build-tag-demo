// Package detector defines the Detector interface and global registry.
// Identical to v1 — the registry pattern doesn't change between approaches.
package detector

import "fmt"

type Detector interface {
	Name() string
	Detect() string
}

var registry []Detector

func Register(d Detector) {
	registry = append(registry, d)
}

func RunAll() {
	if len(registry) == 0 {
		fmt.Println("No detectors registered. Build with -tags to enable detectors.")
		fmt.Println("Example: go build -tags apple")
		fmt.Println("Example: go build -tags \"apple carrot\"")
		return
	}
	fmt.Printf("Running %d detector(s):\n\n", len(registry))
	for _, d := range registry {
		fmt.Printf("  [%s] %s\n", d.Name(), d.Detect())
	}
}
