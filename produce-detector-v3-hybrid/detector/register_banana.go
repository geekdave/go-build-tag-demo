//go:build !no_produce || banana

package detector

import (
	"github.com/example/produce-detector/detector/banana"
)

func init() {
	GlobalDetectorRegistry["banana"] = func() Detector {
		return banana.NewDetector()
	}
}
