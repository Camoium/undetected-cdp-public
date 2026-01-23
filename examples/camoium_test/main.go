package main

import (
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

// Path to the built Camoium browser
const camoiumPath = "/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"

func main() {
	log.Println("Starting Camoium with Windows fingerprint spoofing...")

	browser, err := cdp.Launch(
		cdp.WithExecutablePath(camoiumPath),
		cdp.WithArgs("--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"),
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:                  "windows", // Spoof as Windows from Linux
			Locale:              "en-US",
			Timezone:            "America/New_York",
			ScreenWidth:         1920,
			ScreenHeight:        1080,
			DeviceMemory:        8,
			HardwareConcurrency: 8,
			CanvasNoise:         true,
			CanvasNoiseSeed:     894,
			FontNoiseSeed:       19044630,
		}),
	)
	if err != nil {
		log.Fatal("Failed to launch:", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal("Failed to create page:", err)
	}

	// Test fingerprint at browserleaks
	log.Println("Navigating to browserleaks.com/fonts...")
	if err := page.Navigate("https://browserleaks.com/fonts"); err != nil {
		log.Fatal("Failed to navigate:", err)
	}

	time.Sleep(5 * time.Second)

	// Also check user-agent
	log.Println("Checking user-agent...")
	if err := page.Navigate("https://httpbin.org/user-agent"); err != nil {
		log.Fatal("Failed to navigate:", err)
	}

	if err := page.WaitForSelector("body"); err != nil {
		log.Fatal("Failed to wait:", err)
	}

	el, err := page.Element("body")
	if err != nil {
		log.Fatal("Failed to get element:", err)
	}

	text, _ := el.Text()
	fmt.Println("\n=== User-Agent from page ===")
	fmt.Println(text)

	// Keep browser open for manual inspection
	fmt.Println("\n=== Browser is open for inspection ===")
	fmt.Println("Press Ctrl+C to close")
	select {}
}
