//go:build carrot

package carrot

import "github.com/example/produce-detector/detector"

func init() {
	detector.Register(NewCarrotDetector())
}
