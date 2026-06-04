// Package carrot implements a produce detector for carrots.
// Uses encoding/xml to parse metadata API responses, simulating a cloud
// provider whose metadata endpoint (like AWS EC2) returns XML.
package carrot

import (
	"encoding/xml"
	"fmt"

	"github.com/example/produce-detector/detector"
)

type CarrotDetector struct{}

func (c *CarrotDetector) Name() string { return "carrot" }

type metadataResponse struct {
	XMLName xml.Name `xml:"MetadataResponse"`
	Region  string   `xml:"Region"`
	Zone    string   `xml:"Zone"`
}

func (c *CarrotDetector) Detect() string {
	raw := `<MetadataResponse><Region>carrot-fields-1</Region><Zone>carrot-fields-1a</Zone></MetadataResponse>`
	var resp metadataResponse
	if err := xml.Unmarshal([]byte(raw), &resp); err != nil {
		return "detected: variety=Nantes, color=orange, length=18cm"
	}
	return fmt.Sprintf("detected: variety=Nantes, color=orange, region=%s zone=%s", resp.Region, resp.Zone)
}

func init() {
	detector.Register(&CarrotDetector{})
}
