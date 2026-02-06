package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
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
	// Setup signal handler for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:       "linux",
			Seed:     92343, // Deterministic fingerprint
			Locale:   "en-US",
			Timezone: "Asia/Tokyo",
			// Speech synthesis voice spoofing - define custom voices
			Voices: []cdp.VoiceConfig{
				{Lang: "en-US", Name: "Google US English", VoiceURI: "Google US English", IsDefault: true, IsLocalService: false},
				{Lang: "en-GB", Name: "Google UK English Female", VoiceURI: "Google UK English Female", IsDefault: false, IsLocalService: false},
				{Lang: "ja-JP", Name: "Google 日本語", VoiceURI: "Google 日本語", IsDefault: false, IsLocalService: false},
			},
		}),
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		cdp.WithUserDataDir("/tmp/chromiox_mixed_10"),
	)
	if err != nil {
		return err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return err
	}
	targetUrl := "file:///home/uzzalh/Workplace/github/uzzalhcse/undetected-cdp/examples/antibot/mixed/fingerprint-test.html"

	log.Println("Navigating to", targetUrl)

	if err := page.Navigate(targetUrl); err != nil {
		return err
	}
	fmt.Println("waiting for 10 seconds before taking screenshot...")
	time.Sleep(10 * time.Second)
	if err := page.Screenshot("amixed.png"); err != nil {
		return err
	}
	log.Println("Screenshot saved to amixed.png")

	// Wait for signal instead of blocking forever
	fmt.Println("Press Ctrl+C to exit...")
	<-sigCh
	fmt.Println("Shutting down...")

	return nil
}
