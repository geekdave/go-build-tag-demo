// Package banana implements the banana produce detector.
// Pure implementation — no init(), no build tags, no registry knowledge.
package banana

type Detector struct{}

func (b *Detector) Name() string { return "banana" }

func (b *Detector) Detect() string {
	return "detected: variety=Cavendish, ripeness=yellow, origin=Ecuador"
}

func NewDetector() *Detector {
	return &Detector{}
}
