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
		OS:        "windows",
		OSVersion: "10", // Windows 11 (use "10" for Windows 10)
		//OS:                  "linux",
		//OSVersion:           "6.5", // Linux kernel version
		Locale:              "en-US",
		DeviceMemory:        8,
		HardwareConcurrency: 8,
		CanvasNoise:         true,
		CanvasNoiseSeed:     2333,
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
