package main

import (
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Launch browser with ShowCursor enabled to see the cursor highlighter
	browser, err := cdp.Launch(
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:         "windows",
			Seed:       12345,
			ShowCursor: true, // Enable cursor highlighter - you'll see a red dot following the mouse
		}),
	)
	if err != nil {
		return err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	// Navigate to a test form site
	fmt.Println("Navigating to httpbin form...")
	if err := page.Navigate("https://httpbin.org/forms/post"); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	// Fill customer name
	fmt.Println("Filling customer name...")
	if err := page.Click("input[name='custname']"); err != nil {
		log.Println("Click custname failed:", err)
	}
	time.Sleep(300 * time.Millisecond)

	// Type with delays between characters to simulate human typing
	typeWithDelay(page, "input[name='custname']", "John Doe")
	time.Sleep(500 * time.Millisecond)

	// Fill telephone
	fmt.Println("Filling phone number...")
	if err := page.Click("input[name='custtel']"); err != nil {
		log.Println("Click custtel failed:", err)
	}
	time.Sleep(300 * time.Millisecond)

	typeWithDelay(page, "input[name='custtel']", "555-1234")
	time.Sleep(500 * time.Millisecond)

	// Fill email
	fmt.Println("Filling email...")
	if err := page.Click("input[name='custemail']"); err != nil {
		log.Println("Click custemail failed:", err)
	}
	time.Sleep(300 * time.Millisecond)

	typeWithDelay(page, "input[name='custemail']", "john@example.com")
	time.Sleep(500 * time.Millisecond)

	// Fill comments
	fmt.Println("Filling comments...")
	if err := page.Click("textarea[name='comments']"); err != nil {
		log.Println("Click comments failed:", err)
	}
	time.Sleep(300 * time.Millisecond)

	typeWithDelay(page, "textarea[name='comments']", "This is a test order with human-like typing!")

	fmt.Println("\n========================================")
	fmt.Println("Form filled! Watch the mouse move to each field.")
	fmt.Println("The RED cursor highlighter should follow the cursor.")
	fmt.Println("Browser will stay open for 30 seconds...")
	fmt.Println("========================================\n")

	// Take a screenshot to verify
	if err := page.Screenshot("form_filled.png"); err != nil {
		log.Println("Screenshot failed:", err)
	} else {
		log.Println("Screenshot saved to form_filled.png")
	}

	time.Sleep(30 * time.Second)

	return nil
}

// typeWithDelay types text character by character with delays to simulate human typing
func typeWithDelay(page *cdp.Page, selector, text string) {
	for _, char := range text {
		if err := page.Type(selector, string(char)); err != nil {
			log.Printf("Type char '%c' failed: %v", char, err)
		}
		// Random delay between 50-150ms to simulate human typing
		time.Sleep(time.Duration(50+int(char)%100) * time.Millisecond)
	}
}
