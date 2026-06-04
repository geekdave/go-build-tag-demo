package banana

import "github.com/example/produce-detector/detector"

type BananaDetector struct{}

func (b *BananaDetector) Name() string { return "banana" }

func (b *BananaDetector) Detect() string {
	return "detected: variety=Cavendish, ripeness=yellow, origin=Ecuador"
}

func NewBananaDetector() detector.Detector {
	return &BananaDetector{}
}
