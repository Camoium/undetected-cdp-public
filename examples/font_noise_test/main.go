package main

import (
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

const camoiumPath = "/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"

func main() {
	// Run test with a specific seed for deterministic noise
	seed := int64(100945)

	browser, err := cdp.Launch(
		cdp.WithExecutablePath(camoiumPath),
		cdp.WithArgs("--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"),
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS:   "windows",
			Seed: seed, // All noise (canvas, fonts, rects) derived from this seed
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

	// Navigate to test page
	testHTML := `data:text/html,
	<html>
	<body>
	<canvas id="c" width="500" height="100"></canvas>
	<pre id="result"></pre>
	<script>
		const canvas = document.getElementById('c');
		const ctx = canvas.getContext('2d');
		ctx.font = '16px Arial';

		const testStrings = [
			'Hello World',
			'The quick brown fox',
			'ABCDEFGHIJKLMNOPQRSTUVWXYZ',
			'1234567890'
		];

		let results = [];
		testStrings.forEach(str => {
			const width = ctx.measureText(str).width;
			results.push(str + ': ' + width.toFixed(6));
		});

		document.getElementById('result').textContent = results.join('\\n');
	</script>
	</body>
	</html>`

	if err := page.Navigate(testHTML); err != nil {
		log.Fatal(err)
	}

	time.Sleep(2 * time.Second)

	el, err := page.Element("#result")
	if err != nil {
		log.Fatal(err)
	}

	text, _ := el.Text()
	fmt.Printf("=== Font Noise Test (seed=%d) ===\n%s\n", seed, text)
	fmt.Println("\nNote: Font noise is now derived from the main Seed value")
}
