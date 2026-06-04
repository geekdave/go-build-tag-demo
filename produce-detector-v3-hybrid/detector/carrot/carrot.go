// Package carrot implements the carrot produce detector.
// Pure implementation — no init(), no build tags, no registry knowledge.
package carrot

type Detector struct{}

func (c *Detector) Name() string { return "carrot" }

func (c *Detector) Detect() string {
	return "detected: variety=Nantes, color=orange, length=18cm"
}

func NewDetector() *Detector {
	return &Detector{}
}
