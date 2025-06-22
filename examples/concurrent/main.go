package main

import (
	"fmt"
	"log"
	"sync"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	urls := []string{
		"https://example.com",
		"https://httpbin.org/html",
		"https://www.google.com",
		"https://github.com",
		"https://golang.org",
	}

	var wg sync.WaitGroup
	results := make(chan Result, len(urls))

	for i, url := range urls {
		wg.Add(1)
		go func(id int, url string) {
			defer wg.Done()
			results <- scrape(id, url)
		}(i, url)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.Err != nil {
			log.Printf("[%d] %s - ERROR: %v", r.ID, r.URL, r.Err)
		} else {
			log.Printf("[%d] %s - Title: %s", r.ID, r.URL, r.Title)
		}
	}

	log.Println("All browsers closed successfully")
}

type Result struct {
	ID    int
	URL   string
	Title string
	Err   error
}

func scrape(id int, url string) Result {
	result := Result{ID: id, URL: url}

	browser, err := cdp.Launch()
	if err != nil {
		result.Err = fmt.Errorf("launch: %w", err)
		return result
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		result.Err = fmt.Errorf("new page: %w", err)
		return result
	}

	if err := page.Navigate(url); err != nil {
		result.Err = fmt.Errorf("navigate: %w", err)
		return result
	}

	if err := page.WaitForSelector("body"); err != nil {
		result.Err = fmt.Errorf("wait: %w", err)
		return result
	}

	el, err := page.Element("title")
	if err == nil {
		result.Title, _ = el.Text()
	}

	if result.Title == "" {
		result.Title = "(no title)"
	}

	screenshot := fmt.Sprintf("screenshot_%d.png", id)
	if err := page.Screenshot(screenshot); err != nil {
		result.Err = fmt.Errorf("screenshot: %w", err)
		return result
	}

	return result
}
