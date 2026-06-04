// Package apple implements the apple produce detector.
//
// This package is a pure implementation — it has no init(), no build tags,
// and no knowledge of the registry. It doesn't even import the root module.
//
// This is what makes the submodule approach work: because apple is its own
// go.mod, it can be included or excluded from the compiled binary entirely.
// When register_apple.go is excluded by build tags, nothing imports this
// package, so none of its transitive dependencies appear in the binary either.
//
// That's the key insight: it's the IMPORT that pulls in the dependency graph,
// not the code existing in the repo. No import = no compiled code = clean
// security scanner results.
package apple

// Detector implements the apple produce detector.
// It satisfies the root module's detector.Detector interface,
// but doesn't import it — Go uses structural (duck) typing,
// so as long as the methods match, it works.
type Detector struct{}

func (a *Detector) Name() string { return "apple" }

func (a *Detector) Detect() string {
	// In the real RDP, this is where you'd call cloud metadata APIs,
	// read environment variables, query the local system, etc.
	return "detected: variety=Honeycrisp, season=autumn, color=red"
}

// NewDetector is the factory function the registration shim calls.
// In the real RDP this is the DetectorFactory signature.
func NewDetector() *Detector {
	return &Detector{}
}
