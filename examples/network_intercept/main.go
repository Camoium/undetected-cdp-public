package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	fmt.Println("Network Features Examples")
	fmt.Println("=========================")

	// Run examples - each handles its own cleanup
	if err := blockResourcesExample(); err != nil {
		log.Printf("Block resources example failed: %v", err)
	}

	if err := networkInterceptionExample(); err != nil {
		log.Printf("Network interception example failed: %v", err)
	}

	if err := xhrCaptureExample(); err != nil {
		log.Printf("XHR capture example failed: %v", err)
	}

	if err := httpClientExample(); err != nil {
		log.Printf("HTTP client example failed: %v", err)
	}
}

// blockResourcesExample demonstrates blocking images, stylesheets, and ads.
func blockResourcesExample() error {
	log.Println("\n=== Block Resources Example ===")

	browser, err := cdp.Launch()
	if err != nil {
		return err
	}
	defer browser.Close() // Always runs now - no log.Fatal!

	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	// Combine multiple types using Block()
	err = page.Block(
		cdp.Images,
		cdp.Fonts,
		cdp.Stylesheets,
		cdp.URLs("*ads*", "*analytics*"),
	)
	if err != nil {
		return err
	}

	// Navigate - page will load much faster
	start := time.Now()
	if err := page.Navigate("https://example.com"); err != nil {
		return err
	}
	log.Printf("Page loaded in %v (without images, CSS, fonts)", time.Since(start))

	page.Unblock()
	return nil
}

// networkInterceptionExample demonstrates modifying requests and responses.
func networkInterceptionExample() error {
	log.Println("\n=== Network Interception Example ===")

	browser, err := cdp.Launch()
	if err != nil {
		return err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	// Intercept all requests
	err = page.OnRequest(func(req *cdp.Request) {
		log.Printf("[%s] %s %s", req.Type, req.Method, req.URL)

		// Block tracking/ads
		if strings.Contains(req.URL, "analytics") || strings.Contains(req.URL, "ads") {
			req.Abort()
			return
		}

		// Mock API responses
		if strings.Contains(req.URL, "/api/mock") {
			req.RespondJSON(200, map[string]interface{}{
				"mocked": true,
				"data":   "This is a mocked response",
			})
			return
		}

		req.Continue()
	})
	if err != nil {
		return err
	}

	if err := page.Navigate("https://example.com"); err != nil {
		return err
	}

	log.Println("Request interception complete")
	page.StopIntercepting()
	return nil
}

// xhrCaptureExample demonstrates capturing and replaying XHR requests.
func xhrCaptureExample() error {
	log.Println("\n=== XHR Capture and Replay Example ===")

	browser, err := cdp.Launch()
	if err != nil {
		return err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	recorder, err := page.StartRecordingXHR()
	if err != nil {
		return err
	}
	defer recorder.Stop()

	if err := page.Navigate("https://httpbin.org"); err != nil {
		return err
	}

	// Trigger XHR request
	page.Evaluate(`
		fetch('https://httpbin.org/post', {
			method: 'POST',
			headers: {'Content-Type': 'application/json'},
			body: JSON.stringify({user: 'test', action: 'login'})
		})
	`)

	time.Sleep(2 * time.Second)

	log.Println("\nCaptured XHR requests:")
	for _, xhr := range recorder.All() {
		log.Printf("  %s %s -> %d", xhr.Method, xhr.URL, xhr.Status)
	}

	// Replay
	if xhr := recorder.First("post"); xhr != nil {
		log.Printf("\nReplaying request to: %s", xhr.URL)
		response, err := xhr.ReplayWith(map[string]interface{}{
			"body": `{"user": "replayed"}`,
		})
		if err != nil {
			log.Printf("Replay error: %v", err)
		} else {
			log.Printf("Response: %s", truncate(string(response), 200))
		}
	}

	return nil
}

// httpClientExample demonstrates making HTTP requests with browser session.
func httpClientExample() error {
	log.Println("\n=== HTTP Client (Browser Session) Example ===")

	browser, err := cdp.Launch()
	if err != nil {
		return err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return err
	}

	// Navigate to establish session
	if err := page.Navigate("https://httpbin.org"); err != nil {
		return err
	}

	// Simple GET
	log.Println("\n1. Simple GET request:")
	resp, err := page.Get("https://httpbin.org/get?foo=bar")
	if err != nil {
		return err
	}
	log.Printf("   Status: %d", resp.Status)

	// POST with JSON
	log.Println("\n2. POST with JSON:")
	resp, err = page.Post("https://httpbin.org/post", map[string]interface{}{
		"name": "John",
	})
	if err != nil {
		return err
	}
	log.Printf("   Status: %d", resp.Status)

	// API client with base URL
	log.Println("\n3. Using API client:")
	api := page.API("https://httpbin.org")
	resp, _ = api.Get("/get")
	log.Printf("   GET /get: %d", resp.Status)

	resp, _ = api.WithHeader("X-Custom", "test").Get("/headers")
	log.Printf("   GET /headers with custom header: %d", resp.Status)

	fmt.Println("\nDone!")
	return nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
