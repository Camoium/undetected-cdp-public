package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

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
		CanvasNoise:         true,
	}

	fp, err := fingerprint.Generate(cfg)
	if err != nil {
		log.Fatal(err)
	}

	data, err := json.MarshalIndent(fp, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data))

	// save fp data to json file
	fileName := fmt.Sprintf("fingerprint_%s.json", cfg.OS)
	err = saveToFile(fp, fileName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Fingerprint data saved to %s\n", fileName)
}
func saveToFile(data map[string]interface{}, filename string) error {
	file, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, file, 0644)
}
