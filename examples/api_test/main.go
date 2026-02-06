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
		cdp.WithHeadless(false),
		cdp.WithTimeout(60*time.Second),
	)
	if err != nil {
		return err
	}
	defer browser.Close()

	// Run tests in a goroutine so we can handle signals
	done := make(chan error, 1)
	go func() {
		done <- runTests(browser)
	}()

	select {
	case err := <-done:
		if err != nil {
			log.Printf("Tests failed: %v", err)
		} else {
			log.Println("All tests passed!")
		}
	case <-sigCh:
		log.Println("Interrupted, cleaning up...")
	}

	return nil
}

func runTests(browser *cdp.Browser) error {
	page, err := browser.NewPage()
	if err != nil {
		return fmt.Errorf("NewPage: %w", err)
	}
	defer page.Close()

	// Test SetViewport
	fmt.Println("\n=== Testing SetViewport ===")
	if err := page.SetViewport(1280, 720); err != nil {
		return fmt.Errorf("SetViewport: %w", err)
	}
	fmt.Println("SetViewport(1280, 720): OK")

	// Test Navigate
	fmt.Println("\n=== Testing Navigate ===")
	if err := page.Navigate("https://example.com"); err != nil {
		return fmt.Errorf("Navigate: %w", err)
	}
	fmt.Println("Navigate to example.com: OK")

	// Test WaitForNetworkIdle
	fmt.Println("\n=== Testing WaitForNetworkIdle ===")
	if err := page.WaitForNetworkIdle(); err != nil {
		return fmt.Errorf("WaitForNetworkIdle: %w", err)
	}
	fmt.Println("WaitForNetworkIdle: OK")

	// Test Title
	fmt.Println("\n=== Testing Title ===")
	title, err := page.Title()
	if err != nil {
		return fmt.Errorf("Title: %w", err)
	}
	fmt.Printf("Title: %q\n", title)

	// Test HTML
	fmt.Println("\n=== Testing HTML ===")
	html, err := page.HTML()
	if err != nil {
		return fmt.Errorf("HTML: %w", err)
	}
	fmt.Printf("HTML length: %d bytes\n", len(html))

	// Test Element
	fmt.Println("\n=== Testing Element ===")
	h1, err := page.Element("h1")
	if err != nil {
		return fmt.Errorf("Element h1: %w", err)
	}
	text, err := h1.Text()
	if err != nil {
		return fmt.Errorf("Element.Text: %w", err)
	}
	fmt.Printf("h1 text: %q\n", text)

	// Test Elements (querySelectorAll)
	fmt.Println("\n=== Testing Elements ===")
	paragraphs, err := page.Elements("p")
	if err != nil {
		return fmt.Errorf("Elements: %w", err)
	}
	fmt.Printf("Found %d <p> elements\n", len(paragraphs))

	// Test Element.Hover (re-query element to get fresh node ID)
	fmt.Println("\n=== Testing Hover ===")
	h1Fresh, err := page.Element("h1")
	if err != nil {
		return fmt.Errorf("Element h1 for hover: %w", err)
	}
	if err := h1Fresh.Hover(); err != nil {
		return fmt.Errorf("Hover: %w", err)
	}
	fmt.Println("Hover on h1: OK")

	// Test Screenshot
	fmt.Println("\n=== Testing Screenshot ===")
	if err := page.Screenshot("test_screenshot.png"); err != nil {
		return fmt.Errorf("Screenshot: %w", err)
	}
	fmt.Println("Screenshot saved to test_screenshot.png")

	// Navigate to a page with a form for input testing
	fmt.Println("\n=== Testing Form Inputs ===")
	if err := page.Navigate("https://httpbin.org/forms/post"); err != nil {
		return fmt.Errorf("Navigate to form: %w", err)
	}
	if err := page.WaitForNetworkIdle(); err != nil {
		return fmt.Errorf("WaitForNetworkIdle: %w", err)
	}
	fmt.Println("Navigated to httpbin.org form")

	// Test WaitForSelector
	fmt.Println("\n=== Testing WaitForSelector ===")
	if err := page.WaitForSelector("input[name='custname']"); err != nil {
		return fmt.Errorf("WaitForSelector: %w", err)
	}
	fmt.Println("WaitForSelector for input: OK")

	// Test Element.Focus
	fmt.Println("\n=== Testing Focus ===")
	input, err := page.Element("input[name='custname']")
	if err != nil {
		return fmt.Errorf("Element input: %w", err)
	}
	if err := input.Focus(); err != nil {
		return fmt.Errorf("Focus: %w", err)
	}
	fmt.Println("Focus on input: OK")

	// Test Element.Type
	fmt.Println("\n=== Testing Type ===")
	if err := input.Type("John Doe"); err != nil {
		return fmt.Errorf("Type: %w", err)
	}
	fmt.Println("Typed 'John Doe': OK")

	// Test Element.Clear
	fmt.Println("\n=== Testing Clear ===")
	if err := input.Clear(); err != nil {
		return fmt.Errorf("Clear: %w", err)
	}
	fmt.Println("Clear input: OK")

	// Test Element.Fill (clear + type)
	fmt.Println("\n=== Testing Fill ===")
	if err := input.Fill("Jane Smith"); err != nil {
		return fmt.Errorf("Fill: %w", err)
	}
	fmt.Println("Fill with 'Jane Smith': OK")

	// Test Page.Type (convenience method)
	fmt.Println("\n=== Testing Page.Type ===")
	if err := page.Type("input[name='custtel']", "555-1234"); err != nil {
		return fmt.Errorf("Page.Type: %w", err)
	}
	fmt.Println("Page.Type phone number: OK")

	// Test Page.Fill (convenience method)
	fmt.Println("\n=== Testing Page.Fill ===")
	if err := page.Fill("input[name='custemail']", "test@example.com"); err != nil {
		return fmt.Errorf("Page.Fill: %w", err)
	}
	fmt.Println("Page.Fill email: OK")

	// Test Click
	fmt.Println("\n=== Testing Click ===")
	if err := page.Click("input[name='size'][value='medium']"); err != nil {
		return fmt.Errorf("Click radio: %w", err)
	}
	fmt.Println("Click radio button: OK")

	// Take screenshot of filled form
	if err := page.Screenshot("test_form_filled.png"); err != nil {
		return fmt.Errorf("Screenshot form: %w", err)
	}
	fmt.Println("Screenshot of filled form saved")

	// Test navigation history
	fmt.Println("\n=== Testing Navigation History ===")

	// First navigate to another page to build history
	if err := page.Navigate("https://example.com"); err != nil {
		return fmt.Errorf("Navigate back to example: %w", err)
	}
	fmt.Println("Navigated to example.com (building history)")

	// Test GoBack
	fmt.Println("\n=== Testing GoBack ===")
	if err := page.GoBack(); err != nil {
		return fmt.Errorf("GoBack: %w", err)
	}
	title, _ = page.Title()
	fmt.Printf("GoBack: OK (now at: %s)\n", title)

	// Test GoForward
	fmt.Println("\n=== Testing GoForward ===")
	if err := page.GoForward(); err != nil {
		return fmt.Errorf("GoForward: %w", err)
	}
	title, _ = page.Title()
	fmt.Printf("GoForward: OK (now at: %s)\n", title)

	// Test Reload
	fmt.Println("\n=== Testing Reload ===")
	if err := page.Reload(); err != nil {
		return fmt.Errorf("Reload: %w", err)
	}
	fmt.Println("Reload: OK")

	// Test PDF (note: works best in headless mode)
	fmt.Println("\n=== Testing PDF ===")
	if err := page.PDF("test_output.pdf"); err != nil {
		// PDF might fail in non-headless mode, that's expected
		fmt.Printf("PDF: %v (expected in non-headless mode)\n", err)
	} else {
		fmt.Println("PDF saved to test_output.pdf")
	}

	// Test PDFWithOptions
	fmt.Println("\n=== Testing PDFWithOptions ===")
	if err := page.PDFWithOptions("test_output_landscape.pdf", cdp.PDFOptions{
		Landscape:       true,
		PrintBackground: true,
		Scale:           0.8,
	}); err != nil {
		fmt.Printf("PDFWithOptions: %v (expected in non-headless mode)\n", err)
	} else {
		fmt.Println("PDF with options saved to test_output_landscape.pdf")
	}

	// Cleanup test files
	fmt.Println("\n=== Cleanup ===")
	os.Remove("test_screenshot.png")
	os.Remove("test_form_filled.png")
	os.Remove("test_output.pdf")
	os.Remove("test_output_landscape.pdf")
	fmt.Println("Removed test files")

	return nil
}
