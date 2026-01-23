package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:                  "windows",
			Locale:              "en-US",
			ScreenWidth:         1920,
			ScreenHeight:        1080,
			DeviceMemory:        8,
			HardwareConcurrency: 8,
			CanvasNoise:         true,
			CanvasNoiseSeed:     2333,
		}),
		//cdp.WithHeadless(true),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}

	if err := page.Navigate("https://browserleaks.com"); err != nil {
		log.Fatal(err)
	}

	// Test navigator properties
	result, err := page.Evaluate(`JSON.stringify({
		userAgent: navigator.userAgent,
		platform: navigator.platform,
		hardwareConcurrency: navigator.hardwareConcurrency,
		deviceMemory: navigator.deviceMemory,
		language: navigator.language,
		languages: navigator.languages,
		webdriver: navigator.webdriver,
		screen: {
			width: screen.width,
			height: screen.height,
			availWidth: screen.availWidth,
			availHeight: screen.availHeight,
			colorDepth: screen.colorDepth
		},
		window: {
			innerWidth: window.innerWidth,
			innerHeight: window.innerHeight,
			outerWidth: window.outerWidth,
			outerHeight: window.outerHeight,
			devicePixelRatio: window.devicePixelRatio
		}
	}, null, 2)`)
	if err != nil {
		log.Fatal("Evaluate error:", err)
	}

	// Pretty print the result
	var data interface{}
	json.Unmarshal([]byte(result.(string)), &data)
	pretty, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println("=== Fingerprint Test Results ===")
	fmt.Println(string(pretty))

	// Check expectations
	fmt.Println("\n=== Checks ===")
	r := result.(string)
	if contains(r, "Windows NT") {
		fmt.Println("✅ User-Agent: Windows")
	} else {
		fmt.Println("❌ User-Agent: NOT Windows")
	}
	if contains(r, "Win32") {
		fmt.Println("✅ Platform: Win32")
	} else {
		fmt.Println("❌ Platform: NOT Win32")
	}
	if contains(r, `"hardwareConcurrency": 8`) {
		fmt.Println("✅ HardwareConcurrency: 8")
	} else {
		fmt.Println("❌ HardwareConcurrency: NOT 8")
	}
	if contains(r, `"deviceMemory": 8`) {
		fmt.Println("✅ DeviceMemory: 8")
	} else {
		fmt.Println("❌ DeviceMemory: NOT 8")
	}
	if contains(r, `"webdriver": false`) {
		fmt.Println("✅ Webdriver: false")
	} else {
		fmt.Println("❌ Webdriver: NOT false")
	}
	time.Sleep(30 * time.Second)
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 &&
		(s == substr || len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				containsHelper(s, substr)))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
