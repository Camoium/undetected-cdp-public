package main

import (
	"fmt"
	"log"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	// Simplified fingerprint configuration
	// Most values are auto-generated based on OS and Seed
	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			// Just specify OS - everything else is auto-generated
			OS: "windows",

			// Single seed controls all noise and randomization
			// Same seed = same fingerprint every time (deterministic)
			// Use 0 for random seed
			Seed: 12345,

			// Optional: locale and timezone
			Locale:   "en-US",
			Timezone: "Asia/Tokyo",

			// Optional: WebRTC IP spoofing
			WebRTCLocalIP:  "192.168.1.100",
			WebRTCPublicIP: "82.22.73.75", // Set to your proxy/VPN IP

			// Optional: custom voices (OS defaults used if empty)
			Voices: []cdp.VoiceConfig{
				{Lang: "en-US", Name: "Microsoft David - English (United States)", VoiceURI: "Microsoft David - English (United States)", IsDefault: true, IsLocalService: true},
			},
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

	targetUrl := "https://demo.fingerprint.com/playground"
	if err := page.Navigate(targetUrl); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Browser launched with simplified fingerprint config:")
	fmt.Println("- OS: windows (screen, hardware, WebGL auto-selected)")
	fmt.Println("- Seed: 12345 (deterministic fingerprint)")
	fmt.Println("- Profile directory: auto-generated from proxy+os+seed")
	fmt.Println("  (Same config = same browser profile = persistent cookies/history)")
	fmt.Println("- Canvas/Font/Rects noise: auto-enabled")
	fmt.Println("- WebRTC IP: spoofed")
	fmt.Println("")
	fmt.Println("Press Ctrl+C to exit.")

	select {}
}
