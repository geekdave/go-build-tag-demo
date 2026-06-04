// Package iss implements a detector that reports the current position of the ISS.
// Uses the open-notify.org API — free, no key required.
package iss

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/example/produce-detector/detector"
)

type issResponse struct {
	ISSPosition struct {
		Latitude  string `json:"latitude"`
		Longitude string `json:"longitude"`
	} `json:"iss_position"`
	Message string `json:"message"`
}

type ISSDetector struct{}

func (i *ISSDetector) Name() string { return "iss" }

func (i *ISSDetector) Detect() string {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://api.open-notify.org/iss-now.json")
	if err != nil {
		return "ISS position unavailable"
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "ISS position unavailable"
	}

	var result issResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "ISS position unavailable"
	}

	lat, _ := strconv.ParseFloat(result.ISSPosition.Latitude, 64)
	lon, _ := strconv.ParseFloat(result.ISSPosition.Longitude, 64)

	latDir, lonDir := "N", "E"
	if lat < 0 {
		latDir = "S"
		lat = -lat
	}
	if lon < 0 {
		lonDir = "W"
		lon = -lon
	}
	return fmt.Sprintf("%.2f°%s, %.2f°%s", lat, latDir, lon, lonDir)
}

func init() {
	detector.Register(&ISSDetector{})
}
