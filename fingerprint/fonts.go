package fingerprint

import (
	_ "embed"
	"encoding/json"
	"log"
)

//go:embed fonts.json
var fontsJSON []byte

// FontLists holds font lists per OS from fonts.json
type FontLists struct {
	Windows []string `json:"win"`
	MacOS   []string `json:"mac"`
	Linux   []string `json:"lin"`
}

var fontLists FontLists

func init() {
	if err := json.Unmarshal(fontsJSON, &fontLists); err != nil {
		log.Printf("[fingerprint] Warning: failed to parse fonts.json: %v", err)
	}
}

// GetFontsForOS returns the font list for the specified OS
func GetFontsForOS(os string) []string {
	switch os {
	case "windows":
		return fontLists.Windows
	case "macos":
		return fontLists.MacOS
	case "linux":
		return fontLists.Linux
	default:
		return fontLists.Linux
	}
}
