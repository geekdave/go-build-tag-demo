//go:build apple

// This file only compiles when the `apple` build tag is provided.
// Without the tag, this file is invisible to the compiler —
// it's as if it doesn't exist.
//
// The build tag line MUST be the very first line of the file (after the
// package declaration comment if present), with a blank line separating
// it from the `package` statement. This is enforced by the Go toolchain.

package apple

import "github.com/example/produce-detector/detector"

func init() {
	detector.Register(NewAppleDetector())
}
