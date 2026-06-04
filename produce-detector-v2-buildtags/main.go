package main

import (
	"github.com/example/produce-detector/detector"

	// These imports are unconditional — main.go always imports all detector packages.
	// But only the ones built with the matching tag will have a registration file
	// compiled in. The others are imported but their init() never fires.
	//
	// This mirrors how the real resourcedetection factory.go works:
	// it imports all the vendor packages, but build tags control which
	// registration/init code actually makes it into the binary.
	//
	// Unlike v1, you do NOT edit main.go to change which detectors are active.
	// You change the build command instead.
	_ "github.com/example/produce-detector/detector/apple"
	_ "github.com/example/produce-detector/detector/banana"
	_ "github.com/example/produce-detector/detector/carrot"
)

func main() {
	detector.RunAll()
}
