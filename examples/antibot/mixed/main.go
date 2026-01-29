package main

import (
	"fmt"
	"log"
	"time"

	cdp "github.com/uzzalhcse/undetected-cdp"
)

func main() {
	browser, err := cdp.Launch(
		cdp.WithFingerprint(cdp.FingerprintConfig{
			//OS:        "windows",
			//OSVersion: "10", // Windows 11 (use "10" for Windows 10)
			//OS:        "macos",
			//OSVersion: "14", // macOS Sonoma (use "15" for Sequoia, "13" for Ventura, etc.)
			OS:                  "linux",
			OSVersion:           "6.5", // Linux kernel version
			Locale:              "en-US",
			ScreenWidth:         1920,
			ScreenHeight:        1080,
			DeviceMemory:        8,
			HardwareConcurrency: 8,
			CanvasNoise:         true,
			CanvasNoiseSeed:     92343,
			AudioNoise:          true, // Enable OfflineAudioContext fingerprint noise
			AudioNoiseSeed:      999009,
			FontNoiseSeed:       1230,
			Timezone:            "Asia/Tokyo",
			// Speech synthesis voice spoofing - define custom voices
			Voices: []cdp.VoiceConfig{
				{Lang: "en-US", Name: "Google US English", VoiceURI: "Google US English", IsDefault: true, IsLocalService: false},
				{Lang: "en-GB", Name: "Google UK English Female", VoiceURI: "Google UK English Female", IsDefault: false, IsLocalService: false},
				{Lang: "ja-JP", Name: "Google 日本語", VoiceURI: "Google 日本語", IsDefault: false, IsLocalService: false},
			},
		}),
		cdp.WithExecutablePath("/home/uzzalh/Workplace/github/others/ungoogled-chromium/build/src/out/Release/chrome"),
		//cdp.WithHeadless(true),
		cdp.WithUserDataDir("/tmp/chromiox_mixed_10"),
		//cdp.WithProxy(cdp.Proxy{
		//	Server:   "http://82.22.73.75:7281",
		//	Username: "lnvmpyru",
		//	Password: "5un1tb1azapa",
		//}),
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
	//targetUrl := "https://accounts.hcaptcha.com/demo"
	//targetUrl := "https://bot.sannysoft.com/"
	//targetUrl := "https://pixelscan.net/fingerprint-check"
	//targetUrl := "https://demo.fingerprint.com/playground"
	//targetUrl := "https://abrahamjuliot.github.io/creepjs/"
	//targetUrl := "https://deviceandbrowserinfo.com/are_you_a_bot"
	//targetUrl := "https://bot-detector.rebrowser.net/"
	//targetUrl := "https://browserleaks.com/fonts"
	//targetUrl := "https://www.browserscan.net"
	targetUrl := "file:///home/uzzalh/Workplace/github/uzzalhcse/undetected-cdp/examples/antibot/mixed/fingerprint-test.html"
	//targetUrl := "https://shop.newbalance.jp/pd/UG1001.html"
	//targetUrl := "https://www.hoka.com/"
	//targetUrl := "https://www.asics.com/jp/ja-jp/gel-nyc-2055/p/1203A755-020.html"
	//targetUrl := "https://www.oakley.com/ja-jp/product/W0OO9208?variant=888392280022"
	//targetUrl := "https://jp.teva.com/women-slipon/reember-camp/1173975.html?dwvar_1173975_color=CLDC"
	//targetUrl := "https://converse-basketball.jp"
	//targetUrl := "https://converse-basketballwear.jp/lineup/cb452501p/?color=1911"
	//targetUrl := "https://www.timberland.com/en-us" //// PerimeterX
	//targetUrl := "https://www.kojima.net/ec/prod_detail.html?prod=4530118954729&sku=4530118954729&cate=light_bulb_002-a"
	//targetUrl := "https://www.matsukiyococokara-online.com/store/"

	log.Println("Navigating to", targetUrl)

	if err := page.Navigate(targetUrl); err != nil {
		log.Fatal(err)
	}
	fmt.Println("waiting for 30 seconds before taking screenshot...")
	time.Sleep(10 * time.Second)
	if err := page.Screenshot("amixed.png"); err != nil {
		log.Fatal(err)
	}
	log.Println("Screenshot saved to amixed.png")
	select {}
}
