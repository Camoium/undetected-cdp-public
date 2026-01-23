package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/uzzalhcse/undetected-cdp/fingerprint"
)

func main() {
	cfg := fingerprint.Config{
		OS:                  "windows",
		Locale:              "en-US",
		Timezone:            "America/New_York",
		Screen:              fingerprint.Screen{Width: 1920, Height: 1080},
		DeviceMemory:        8,
		HardwareConcurrency: 8,
	}

	fp, err := fingerprint.Generate(cfg)
	if err != nil {
		log.Fatal(err)
	}

	fpJSON, err := fingerprint.ToJSON(fp)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Generated JSON length:", len(fpJSON))
	fmt.Println("=== First 500 chars of JSON:")
	if len(fpJSON) > 500 {
		fmt.Println(fpJSON[:500])
	} else {
		fmt.Println(fpJSON)
	}

	chunks := fingerprint.ChunkConfig(fpJSON, 32000)
	fmt.Println("\n=== Env vars generated:", len(chunks))
	for k, v := range chunks {
		fmt.Printf("%s = (length: %d) %s...\n", k, len(v), v[:min(100, len(v))])
	}

	// Check user agent in JSON
	if strings.Contains(fpJSON, "Windows NT") {
		fmt.Println("\n✅ Windows user-agent found in fingerprint")
	} else {
		fmt.Println("\n❌ Windows user-agent NOT found!")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
