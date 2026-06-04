//go:build !no_produce || carrot

package detector

import (
	"github.com/example/produce-detector/detector/carrot"
)

func init() {
	GlobalDetectorRegistry["carrot"] = func() Detector {
		return carrot.NewDetector()
	}
}
