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
		OS:   "windows",
		Seed: 12345, // All noise seeds derived from this
	}

	fp, err := fingerprint.Generate(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Print the fonts:noise:seed value (derived from main seed)
	if seed, ok := fp["fonts:noise:seed"]; ok {
		fmt.Printf("fonts:noise:seed = %v (type: %T)\n", seed, seed)
	} else {
		fmt.Println("fonts:noise:seed NOT FOUND in fingerprint!")
	}

	// Print canvas:noise:seed
	if seed, ok := fp["canvas:noise:seed"]; ok {
		fmt.Printf("canvas:noise:seed = %v (type: %T)\n", seed, seed)
	}

	// Print full JSON to verify
	j, _ := json.MarshalIndent(fp, "", "  ")
	fmt.Println(string(j))
}
