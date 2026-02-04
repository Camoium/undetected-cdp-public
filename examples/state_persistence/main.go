package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

const stateFile = "browser_state.json"

func main() {
	// Check if we have a saved state
	existingState := loadState()
	if existingState != nil {
		fmt.Printf("Found existing state with %d cookies, exported at %s\n",
			len(existingState.Cookies),
			time.Unix(existingState.ExportedAt, 0).Format(time.RFC3339))
	}

	// Launch browser with deterministic fingerprint
	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:       "windows",
			Seed:     1231, // Same seed = same fingerprint + same profile dir
			Timezone: "America/New_York",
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

	// Import existing state if available
	if existingState != nil {
		fmt.Println("Importing saved state...")
		if err := page.ImportState(existingState); err != nil {
			log.Printf("Warning: failed to import state: %v", err)
		}
	}
	page.Navigate("about:blank")
	time.Sleep(2 * time.Second) // Simulate "typing URL"
	// Navigate to a site that uses cookies
	if err := page.Navigate("https://shop.newbalance.jp/pd/MO53206.html"); err != nil {
		log.Fatal(err)
	}
	time.Sleep(2 * time.Second)

	// Export current state
	fmt.Println("Exporting browser state...")
	state, err := page.ExportState()
	if err != nil {
		log.Fatal(err)
	}

	// Add profile ID for reference
	state.ProfileID = cdp.GenerateProfileID("", "windows", 1231)

	// Save to file
	if err := saveState(state); err != nil {
		log.Fatal(err)
	}

	// Print summary
	fmt.Println("\n=== Exported State ===")
	fmt.Printf("Profile ID: %s\n", state.ProfileID)
	fmt.Printf("Cookies: %d\n", len(state.Cookies))
	fmt.Printf("LocalStorage origins: %d\n", len(state.LocalStorage))
	fmt.Printf("Exported at: %s\n", time.Unix(state.ExportedAt, 0).Format(time.RFC3339))

	// Print cookies
	if len(state.Cookies) > 0 {
		fmt.Println("\nCookies:")
		for _, c := range state.Cookies {
			fmt.Printf("  - %s=%s (domain: %s)\n", c.Name, truncate(c.Value, 20), c.Domain)
		}
	}

	fmt.Printf("\nState saved to %s\n", stateFile)
	fmt.Println("Run this program again to see the state being restored!")
	time.Sleep(60 * time.Second) // Keep browser open for a while
}

func saveState(state *cdp.BrowserState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile, data, 0644)
}

func loadState() *cdp.BrowserState {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return nil
	}

	var state cdp.BrowserState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil
	}

	return &state
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
