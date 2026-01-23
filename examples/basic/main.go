package main

import (
	"log"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	browser, err := cdp.Launch(
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}

	if err := page.Navigate("https://example.com"); err != nil {
		log.Fatal(err)
	}

	if err := page.WaitForSelector("h1"); err != nil {
		log.Fatal(err)
	}

	el, err := page.Element("h1")
	if err != nil {
		log.Fatal(err)
	}

	text, err := el.Text()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Page title:", text)

	if err := page.Screenshot("screenshot.png"); err != nil {
		log.Fatal(err)
	}
	log.Println("Screenshot saved to screenshot.png")
	select {}
}
