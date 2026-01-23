package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/uzzalhcse/undetected-cdp/fingerprint"
)

func main() {
	// Generate fingerprint with specific seed
	cfg := fingerprint.Config{
		OS:            "windows",
		FontNoiseSeed: 12345,
	}

	fp, err := fingerprint.Generate(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Print just the fonts:noise:seed value
	if seed, ok := fp["fonts:noise:seed"]; ok {
		fmt.Printf("fonts:noise:seed = %v (type: %T)\n", seed, seed)
	} else {
		fmt.Println("fonts:noise:seed NOT FOUND in fingerprint!")
	}

	// Print full JSON to verify
	j, _ := json.MarshalIndent(fp, "", "  ")
	fmt.Println(string(j))
}
