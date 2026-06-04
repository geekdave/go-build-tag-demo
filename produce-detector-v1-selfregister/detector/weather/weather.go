// Package weather implements a detector that reports current conditions via wttr.in.
// No API key required; location is inferred from the outbound IP address.
package weather

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/example/produce-detector/detector"
)

type WeatherDetector struct{}

func (w *WeatherDetector) Name() string { return "weather" }

func (w *WeatherDetector) Detect() string {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://wttr.in/?format=3")
	if err != nil {
		return "weather unavailable"
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "weather unavailable"
	}
	return strings.TrimSpace(string(body))
}

func init() {
	detector.Register(&WeatherDetector{})
}
