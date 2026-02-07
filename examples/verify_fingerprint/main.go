package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fmt.Println("Fingerprint Verification Example")
	fmt.Println("=================================")

	// Setup signal handler for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Determine OS for fingerprint config
	targetOS := "windows" // Change to "linux","windows" or "macos" as needed
	targetUrl := "https://demo.fingerprint.com/playground"
	randSeed := int64(199013)

	// Launch browser with fingerprint
	browser, err := cdp.Launch(
		cdp.WithHeadless(false),
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:            targetOS,
			Seed:          randSeed, // Deterministic fingerprint
			Locale:        "en-US",
			DisableWebRTC: true,
			Timezone:      "Asia/Dhaka",
			//Timezone:      "Asia/Tokyo",
			ShowCursor: true,
		}),
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		//cdp.WithProxy(cdp.Proxy{
		//	Server:   "http://82.22.89.75:7781",
		//	Username: "lnvmpyru",
		//	Password: "5un1tb1azapa",
		//}),
	)
	if err != nil {
		return err
	}
	defer browser.Close()

	// Create a new page
	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	// Navigate to a blank page (fingerprints are applied regardless of page)
	if err := page.Navigate(targetUrl); err != nil {
		return err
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
	fmt.Printf("\nVerifying against: %s\n", fingerprintFile)
	result, err := page.VerifyFingerprint(fingerprintFile)
	if err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}

	// Print the verification report
	result.PrintReport()

	// Check if fully verified
	if result.IsFullyVerified() {
		fmt.Println("\nAll fingerprint properties are correctly applied!")
	} else {
		fmt.Printf("\n%d properties failed verification\n", result.Failed)
	}

	// You can also collect and inspect individual values
	fmt.Println("\nCollecting current browser fingerprint...")
	fp, err := page.CollectBrowserFingerprint()
	if err != nil {
		return fmt.Errorf("failed to collect fingerprint: %w", err)
	}

	// Print some key values
	fmt.Println("\nKey Fingerprint Values:")
	fmt.Printf("   User Agent:   %v\n", fp["navigator.userAgent"])
	fmt.Printf("   Platform:     %v\n", fp["navigator.platform"])
	fmt.Printf("   Webdriver:    %v\n", fp["navigator.webdriver"])
	fmt.Printf("   Timezone:     %v\n", fp["timezone"])
	fmt.Printf("   Screen:       %vx%v\n", fp["screen.width"], fp["screen.height"])
	fmt.Printf("   WebGL Vendor: %v\n", fp["webGl:vendor"])

	// Keep browser open for manual inspection
	fmt.Println("\nBrowser is open. Press Ctrl+C to close.")

	// Wait for signal
	<-sigCh
	fmt.Println("\nShutting down...")

	return nil
}
