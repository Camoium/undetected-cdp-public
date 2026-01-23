package main

import (
	"fmt"
	"log"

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

	if err := page.Navigate("https://httpbin.org/user-agent"); err != nil {
		log.Fatal(err)
	}

	if err := page.WaitForSelector("body"); err != nil {
		log.Fatal(err)
	}

	el, err := page.Element("body")
	if err != nil {
		log.Fatal(err)
	}

	text, _ := el.Text()
	fmt.Println("User-Agent from page:", text)
	select {}
}
