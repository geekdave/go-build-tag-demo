// Package neo is a detector with a flair for the dramatic.
package neo

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"

	"github.com/example/produce-detector/detector"
	"golang.org/x/term"

	"time"
)

// halfwidth katakana + digits — the authentic Matrix look
const glyphs = "ｦｧｨｩｪｫｬｭｮｯｰｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ0123456789"

type NeoDetector struct{}

func (n *NeoDetector) Name() string { return "neo" }

func (n *NeoDetector) Detect() string {
	runMatrix()
	return "THERE IS NO SPOON"
}

func init() {
	detector.Register(&NeoDetector{})
}

type stream struct {
	head   int
	length int
	speed  int // ticks between moves
	tick   int
}

func runMatrix() {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		w, h = 80, 24
	}

	runes := []rune(glyphs)

	streams := make([]stream, w)
	for i := range streams {
		streams[i] = stream{
			head:   -rand.Intn(h),
			length: h/4 + rand.Intn(h/2),
			speed:  1 + rand.Intn(3),
		}
	}

	// grid tracks the character currently displayed at each cell
	grid := make([][]rune, h)
	for i := range grid {
		grid[i] = make([]rune, w)
		for j := range grid[i] {
			grid[i][j] = ' '
		}
	}

	fmt.Print("\033[?25l\033[2J\033[H") // hide cursor, clear screen
	defer fmt.Print("\033[0m\033[?25h\033[2J\033[H")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)

	timeout := time.After(10 * time.Second)
	ticker := time.NewTicker(60 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return
		case <-sig:
			return
		case <-ticker.C:
			for col := range streams {
				s := &streams[col]
				s.tick++
				if s.tick < s.speed {
					continue
				}
				s.tick = 0

				// erase tail
				tail := s.head - s.length
				if tail >= 0 && tail < h {
					grid[tail][col] = ' '
					fmt.Printf("\033[%d;%dH ", tail+1, col+1)
				}

				// draw trail
				for row := max(0, tail+1); row < s.head && row < h; row++ {
					if grid[row][col] == ' ' || rand.Intn(12) == 0 {
						grid[row][col] = runes[rand.Intn(len(runes))]
					}
					dist := s.head - row
					switch {
					case dist <= 2:
						fmt.Printf("\033[%d;%dH\033[0;32m%c", row+1, col+1, grid[row][col])
					default:
						fmt.Printf("\033[%d;%dH\033[2;32m%c", row+1, col+1, grid[row][col])
					}
				}

				// draw head — bright white for that sharp leading-edge look
				if s.head >= 0 && s.head < h {
					grid[s.head][col] = runes[rand.Intn(len(runes))]
					fmt.Printf("\033[%d;%dH\033[1;97m%c", s.head+1, col+1, grid[s.head][col])
				}

				s.head++

				if s.head-s.length > h {
					s.head = -rand.Intn(h / 2)
					s.length = h/4 + rand.Intn(h/2)
					s.speed = 1 + rand.Intn(3)
				}
			}
		}
	}
}
