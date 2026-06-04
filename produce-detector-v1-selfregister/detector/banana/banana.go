// Package banana implements a produce detector for bananas.
package banana

import "github.com/example/produce-detector/detector"

type BananaDetector struct{}

func (b *BananaDetector) Name() string { return "banana" }

func (b *BananaDetector) Detect() string {
	return "detected: variety=Cavendish, ripeness=yellow, origin=Ecuador"
}

func init() {
	detector.Register(&BananaDetector{})
}
