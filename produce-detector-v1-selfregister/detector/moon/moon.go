// Package moon implements a detector that reports the current lunar phase.
// Uses IvanMenshykov/MoonPhase for pure-Go astronomical calculation — no network needed.
package moon

import (
	"fmt"
	"time"

	mp "github.com/IvanMenshykov/MoonPhase"

	"github.com/example/produce-detector/detector"
)

var phases = [8]struct {
	emoji string
	name  string
}{
	{"🌑", "New Moon"},
	{"🌒", "Waxing Crescent"},
	{"🌓", "First Quarter"},
	{"🌔", "Waxing Gibbous"},
	{"🌕", "Full Moon"},
	{"🌖", "Waning Gibbous"},
	{"🌗", "Last Quarter"},
	{"🌘", "Waning Crescent"},
}

type MoonDetector struct{}

func (m *MoonDetector) Name() string { return "moon" }

func (m *MoonDetector) Detect() string {
	phase := mp.New(time.Now()).Phase()
	p := phases[int(phase*8+0.5)%8]
	return fmt.Sprintf("%s %s (%.2f)", p.emoji, p.name, phase)
}

func init() {
	detector.Register(&MoonDetector{})
}
