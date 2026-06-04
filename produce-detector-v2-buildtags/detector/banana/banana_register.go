//go:build banana

package banana

import "github.com/example/produce-detector/detector"

func init() {
	detector.Register(NewBananaDetector())
}
