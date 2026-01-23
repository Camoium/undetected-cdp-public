package main

import (
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

const camoiumPath = "/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"

func main() {
	// Test permissions spoofing - set notifications to "granted"
	browser, err := cdp.Launch(
		cdp.WithExecutablePath(camoiumPath),
		cdp.WithArgs("--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"),
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS: "windows",
			Permissions: map[string]string{
				"notifications": "granted",
				"geolocation":   "prompt",
				"microphone":    "denied",
				"camera":        "granted",
			},
		}),
	)
	if err != nil {
		log.Fatal("Failed to launch:", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}

	// Navigate to a test page that checks permissions
	testHTML := `data:text/html,
	<html>
	<body>
	<h1>Permissions API Test</h1>
	<pre id="result">Loading...</pre>
	<script>
		async function checkPermissions() {
			const permissions = [
				'geolocation',
				'notifications', 
				'camera',
				'microphone'
			];
			
			let results = [];
			for (const name of permissions) {
				try {
					const result = await navigator.permissions.query({name: name});
					results.push(name + ': ' + result.state);
				} catch(e) {
					results.push(name + ': error - ' + e.message);
				}
			}
			
			document.getElementById('result').textContent = results.join('\\n');
		}
		checkPermissions();
	</script>
	</body>
	</html>`

	if err := page.Navigate(testHTML); err != nil {
		log.Fatal(err)
	}

	time.Sleep(3 * time.Second)

	el, err := page.Element("#result")
	if err != nil {
		log.Fatal(err)
	}

	text, _ := el.Text()
	fmt.Printf("=== Permissions API Test ===\n%s\n", text)
	fmt.Println("\nNote: To test spoofing, add 'permissions:notifications': 'granted' to fingerprint config")
}
