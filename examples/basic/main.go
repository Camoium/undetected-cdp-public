package main

import (
	"log"
	"os"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	browser, err := cdp.Launch()
	if err != nil {
		return err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	if err := page.Navigate("https://example.com"); err != nil {
		return err
	}

	if err := page.WaitForSelector("h1"); err != nil {
		return err
	}

	el, err := page.Element("h1")
	if err != nil {
		return err
	}

	text, err := el.Text()
	if err != nil {
		return err
	}
	log.Println("Page title:", text)

	if err := page.Screenshot("screenshot.png"); err != nil {
		return err
	}
	log.Println("Screenshot saved to screenshot.png")

	// Remove this if you don't want to keep the browser open
	if os.Getenv("KEEP_OPEN") != "" {
		select {}
	}

	return nil
}
