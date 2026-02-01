package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	fmt.Println("🔍 Fingerprint Verification Example")
	fmt.Println("====================================")

	// Determine OS for fingerprint config
	targetOS := "windows" // Change to "linux","windows" or "macos" as needed
	targetUrl := ""
	targetUrl = "file:///home/uzzalh/Workplace/github/uzzalhcse/undetected-cdp/verify_fingerprint.html"
	targetUrl = "https://demo.fingerprint.com/playground"
	// Launch browser with fingerprint
	browser, err := cdp.Launch(
		cdp.WithHeadless(false),
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:     targetOS,
			Locale: "en-US",
			//Timezone:            "America/New_York",
			ScreenWidth:         1920,
			ScreenHeight:        1080,
			DeviceMemory:        8,
			HardwareConcurrency: 8,
			CanvasNoise:         true,
			DisableWebRTC:       true,
		}),
		//cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		cdp.WithProxy(cdp.Proxy{
			// For SOCKS5 with auth, embed credentials in the URL
			//Server: "socks5://127.0.0.1:1081",
			// Or use HTTP proxy which supports CDP auth:
			//Server:   "http://82.22.73.75:7281",
			//Username: "lnvmpyru",
			//Password: "5un1tb1azapa",
			Server:   "http://34.85.113.40:8888",
			Username: "myuser",
			Password: "lazuli",
			//	//Server:   "http://p.webshare.io:80",
			//	//Username: "lnvmpyru-residential-214931",
			//	//Password: "5un1tb1azapa",
			//	//Server: "socks5://127.0.0.1:40000",
			//	//Server: "http://127.0.0.1:8080",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()

	// Create a new page
	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}

	// Navigate to a blank page (fingerprints are applied regardless of page)
	if err := page.Navigate(targetUrl); err != nil {
		log.Fatal(err)
	}

	// Wait a moment for everything to initialize
	time.Sleep(time.Second)

	// Find the fingerprint file that was generated
	fingerprintFile := fmt.Sprintf("fingerprint_%s.json", targetOS)

	// Check if file exists in current directory or parent
	if _, err := os.Stat(fingerprintFile); os.IsNotExist(err) {
		// Try parent directory
		fingerprintFile = filepath.Join("..", "..", fingerprintFile)
	}

	// Verify fingerprint against the generated JSON file
	fmt.Printf("\n📁 Verifying against: %s\n", fingerprintFile)
	result, err := page.VerifyFingerprint(fingerprintFile)
	if err != nil {
		log.Fatalf("Verification failed: %v", err)
	}

	// Print the verification report
	result.PrintReport()

	// Check if fully verified
	if result.IsFullyVerified() {
		fmt.Println("\n✅ All fingerprint properties are correctly applied!")
	} else {
		fmt.Printf("\n⚠️  %d properties failed verification\n", result.Failed)
	}

	// You can also collect and inspect individual values
	fmt.Println("\n📊 Collecting current browser fingerprint...")
	fp, err := page.CollectBrowserFingerprint()
	if err != nil {
		log.Fatalf("Failed to collect fingerprint: %v", err)
	}

	// Print some key values
	fmt.Println("\n🔑 Key Fingerprint Values:")
	fmt.Printf("   User Agent:   %v\n", fp["navigator.userAgent"])
	fmt.Printf("   Platform:     %v\n", fp["navigator.platform"])
	fmt.Printf("   Webdriver:    %v\n", fp["navigator.webdriver"])
	fmt.Printf("   Timezone:     %v\n", fp["timezone"])
	fmt.Printf("   Screen:       %vx%v\n", fp["screen.width"], fp["screen.height"])
	fmt.Printf("   WebGL Vendor: %v\n", fp["webGl:vendor"])

	// Keep browser open for manual inspection
	fmt.Println("\n🌐 Browser is open. Press Ctrl+C to close.")
	fmt.Println("   You can also open verify_fingerprint.html in the browser for visual verification.")

	// Keep running
	select {}
}
