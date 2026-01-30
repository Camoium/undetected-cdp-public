package main

import (
	"fmt"
	"log"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	// Full fingerprint configuration with all new features
	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			// OS and locale
			OS:       "windows",
			OSVersion: "11",
			Locale:   "en-US",
			Timezone: "America/New_York",

			// Screen dimensions
			ScreenWidth:  1920,
			ScreenHeight: 1080,

			// Hardware
			DeviceMemory:        8,
			HardwareConcurrency: 8,

			// Canvas fingerprint noise
			CanvasNoise:     true,
			CanvasNoiseSeed: 12345, // Deterministic seed for reproducibility

			// Audio fingerprint noise
			AudioNoise:      true,
			AudioNoiseSeed:  12345,
			AudioSampleRate: 48000,

			// Font noise
			FontNoiseSeed: 12345,

			// NEW: Client rects noise (getClientRects/getBoundingClientRect)
			RectsNoise:     true,
			RectsNoiseSeed: 12345,

			// NEW: WebRTC IP spoofing - prevents local IP disclosure
			WebRTCLocalIP: "192.168.1.100",

			// NEW: Text metrics noise (uses canvas seed)
			TextMetrics: true,

			// NEW: Performance API timing offset (uses canvas seed)
			PerformanceAPI: true,

			// Permission spoofing
			Permissions: map[string]string{
				"notifications": "denied",
				"geolocation":   "prompt",
				"camera":        "denied",
				"microphone":    "denied",
			},

			// Geolocation spoofing
			Geolocation: &cdp.GeoConfig{
				Latitude:  40.7128,  // New York City
				Longitude: -74.0060,
				Accuracy:  10,
			},

			// Speech synthesis voices
			Voices: []cdp.VoiceConfig{
				{Lang: "en-US", Name: "Microsoft David - English (United States)", VoiceURI: "Microsoft David - English (United States)", IsDefault: true, IsLocalService: true},
				{Lang: "en-US", Name: "Microsoft Zira - English (United States)", VoiceURI: "Microsoft Zira - English (United States)", IsDefault: false, IsLocalService: true},
			},
		}),
		cdp.WithHeadless(false),
		// cdp.WithExecutablePath("/path/to/chromiox"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}

	// Navigate to a fingerprint test site
	if err := page.Navigate("https://browserleaks.com/webrtc"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Browser launched with full fingerprint spoofing:")
	fmt.Println("- Canvas noise: enabled (seed: 12345)")
	fmt.Println("- Audio noise: enabled")
	fmt.Println("- Rects noise: enabled")
	fmt.Println("- WebRTC IP: 192.168.1.100 (spoofed)")
	fmt.Println("- Text metrics: noise enabled")
	fmt.Println("- Performance API: timing offset enabled")
	fmt.Println("")
	fmt.Println("Check WebRTC page to verify IP is spoofed.")
	fmt.Println("Press Ctrl+C to exit.")

	select {}
}
