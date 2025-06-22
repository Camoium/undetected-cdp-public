package main

import (
	"log"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	// Example with proxy (with optional auth)
	browser, err := cdp.Launch(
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

	if err := page.Navigate("https://httpbin.org/ip"); err != nil {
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
	log.Println("Response:", text)
	select {}
}
