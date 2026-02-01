package main

import (
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	fmt.Println("=== WebRTC Spoofing Test ===")
	fmt.Println("")

	// Configuration - UPDATE THESE VALUES
	proxyIP := "82.22.73.75"        // Your proxy/VPN IP (Japan)
	localIP := "192.168.1.100"      // Spoofed local IP
	publicIP := proxyIP             // Should match proxy IP
	realPublicIP := "103.157.94.28" // Your real IP (Bangladesh) - should NOT appear

	fmt.Printf("Expected Local IP:  %s\n", localIP)
	fmt.Printf("Expected Public IP: %s\n", publicIP)
	fmt.Printf("Real IP (LEAK):     %s\n", realPublicIP)
	fmt.Println("")

	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:                  "windows",
			OSVersion:           "11",
			Locale:              "en-US",
			Timezone:            "Asia/Tokyo",
			ScreenWidth:         1920,
			ScreenHeight:        1080,
			DeviceMemory:        8,
			HardwareConcurrency: 8,

			// WebRTC spoofing configuration
			WebRTCLocalIP:  localIP,
			WebRTCPublicIP: publicIP,

			// Other fingerprint settings
			CanvasNoise:     true,
			CanvasNoiseSeed: 12345,
		}),
		cdp.WithHeadless(false),
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		cdp.WithProxy(cdp.Proxy{
			Server:   "http://82.22.73.75:7281",
			Username: "lnvmpyru",
			Password: "5un1tb1azapa",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}

	// Test 1: BrowserLeaks WebRTC test
	fmt.Println("Test 1: Opening browserleaks.com/webrtc...")
	if err := page.Navigate("https://browserleaks.com/webrtc"); err != nil {
		log.Printf("Warning: Could not navigate to browserleaks: %v", err)
	}

	fmt.Println("")
	fmt.Println("=== MANUAL VERIFICATION CHECKLIST ===")
	fmt.Println("")
	fmt.Println("1. Check 'Local IP Address' section:")
	fmt.Printf("   ✓ Should show: %s\n", localIP)
	fmt.Printf("   ✗ Should NOT show your real local IP\n")
	fmt.Println("")
	fmt.Println("2. Check 'Public IP Address' section:")
	fmt.Printf("   ✓ Should show: %s (proxy IP)\n", publicIP)
	fmt.Printf("   ✗ Should NOT show: %s (real IP)\n", realPublicIP)
	fmt.Println("")
	fmt.Println("3. Check 'WebRTC Leak Test' section:")
	fmt.Println("   ✓ All IPs should match your proxy")
	fmt.Println("   ✗ No Bangladesh IPs should appear")
	fmt.Println("")
	fmt.Println("4. Check ICE Candidate types:")
	fmt.Println("   - host: should show spoofed local IP")
	fmt.Println("   - srflx (STUN): should show proxy IP")
	fmt.Println("   - relay (TURN): should show proxy IP (if available)")
	fmt.Println("")
	fmt.Println("Press Ctrl+C to run next test or exit...")

	// Wait for user to check
	time.Sleep(30 * time.Second)

	// Test 2: Local test page
	fmt.Println("")
	fmt.Println("Test 2: Opening local WebRTC test page...")

	localTestPage := "file:///home/uzzalh/Workplace/github/uzzalhcse/undetected-cdp/examples/webrtc_test/webrtc_test.html"
	if err := page.Navigate(localTestPage); err != nil {
		log.Printf("Warning: Could not open local test page: %v", err)
	}

	fmt.Println("")
	fmt.Println("Local test page opened. Click 'Run WebRTC Test' button.")
	fmt.Println("Check that no real IPs are leaked.")
	fmt.Println("")
	fmt.Println("Press Ctrl+C to exit when done testing.")

	// Keep browser open for manual testing
	select {}
}
