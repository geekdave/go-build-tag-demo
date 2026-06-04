// Package neo is a detector with a flair for the dramatic.
package neo

import (
	"time"

	neo "github.com/geekdave/go-neo"

	"github.com/example/produce-detector/detector"
)

type NeoDetector struct{}

func (n *NeoDetector) Name() string { return "neo" }

func (n *NeoDetector) Detect() string {
	neo.Run(neo.WithDuration(10 * time.Second))
	return "THERE IS NO SPOON"
}

func init() {
	detector.Register(&NeoDetector{})
}
