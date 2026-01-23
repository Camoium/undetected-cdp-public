package main

import (
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			OS: "windows",
			//OS:                  "linux",
			Locale:              "en-US",
			ScreenWidth:         1920,
			ScreenHeight:        1080,
			DeviceMemory:        8,
			HardwareConcurrency: 8,
			CanvasNoise:         true,
			CanvasNoiseSeed:     2333,
		}),
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		//cdp.WithHeadless(true),
		//cdp.WithUserDataDir("/tmp/chromiox_mixed_01"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}
	//targetUrl := "https://google.com"
	//targetUrl := "https://demo.fingerprint.com/playground"
	//targetUrl := "https://deviceandbrowserinfo.com/are_you_a_bot"
	//targetUrl := "https://bot-detector.rebrowser.net/"
	//targetUrl := "https://browserleaks.com/webgl"
	//targetUrl := "https://www.browserscan.net"
	//targetUrl := "https://shop.newbalance.jp/pd/UG1001.html"
	targetUrl := "https://www.hoka.com/"
	//targetUrl := "https://www.asics.com/jp/ja-jp/gel-nyc-2055/p/1203A755-020.html"
	//targetUrl := "https://www.oakley.com/ja-jp/product/W0OO9208?variant=888392280022"
	//targetUrl := "https://jp.teva.com/women-slipon/reember-camp/1173975.html?dwvar_1173975_color=CLDC"
	//targetUrl := "https://converse-basketball.jp"
	//targetUrl := "https://converse-basketballwear.jp/lineup/cb452501p/?color=1911"

	log.Println("Navigating to", targetUrl)

	if err := page.Navigate(targetUrl); err != nil {
		log.Fatal(err)
	}

	time.Sleep(30 * time.Second)
	if err := page.Screenshot("amixed.png"); err != nil {
		log.Fatal(err)
	}
	log.Println("Screenshot saved to amixed.png")
	select {}
}
