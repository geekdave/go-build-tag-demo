package carrot

import "github.com/example/produce-detector/detector"

type CarrotDetector struct{}

func (c *CarrotDetector) Name() string { return "carrot" }

func (c *CarrotDetector) Detect() string {
	return "detected: variety=Nantes, color=orange, length=18cm"
}

func NewCarrotDetector() detector.Detector {
	return &CarrotDetector{}
}
