package fingerprint

import (
	"fmt"
	"strings"
)

func generateNavigator(fp map[string]interface{}, cfg Config, profile deviceProfile) {
	osInfo := GetOSVersionInfo(cfg.OS, profile.osVersion)
	platform := osInfo.Platform

	var appVersion string
	switch cfg.OS {
	case "windows":
		appVersion = fmt.Sprintf("5.0 (%s; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) %s Safari/537.36", osInfo.UAFragment, UserAgentChrome)
	case "macos":
		appVersion = fmt.Sprintf("5.0 (Macintosh; Intel %s) AppleWebKit/537.36 (KHTML, like Gecko) %s Safari/537.36", osInfo.UAFragment, UserAgentChrome)
	default:
		appVersion = fmt.Sprintf("5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) %s Safari/537.36", osInfo.UAFragment, UserAgentChrome)
	}

	fp["navigator.userAgent"] = profile.userAgent
	fp["navigator.appCodeName"] = "Mozilla"
	fp["navigator.appName"] = "Netscape"
	fp["navigator.appVersion"] = appVersion
	fp["navigator.platform"] = platform
	fp["navigator.product"] = "Gecko"
	fp["navigator.productSub"] = "20030107"
	fp["navigator.vendor"] = "Google Inc."
	fp["navigator.vendorSub"] = ""
	fp["navigator.language"] = cfg.Locale
	fp["navigator.languages"] = []string{cfg.Locale, cfg.Locale[:2]}
	fp["navigator.onLine"] = true
	fp["navigator.cookieEnabled"] = true
	fp["navigator.doNotTrack"] = nil
	fp["navigator.maxTouchPoints"] = 0
	fp["navigator.hardwareConcurrency"] = profile.hardwareConcurrency
	fp["navigator.deviceMemory"] = float64(profile.deviceMemory)
	fp["navigator.pdfViewerEnabled"] = true
	fp["navigator.webdriver"] = false

	fp["navigator.plugins"] = []map[string]string{
		{"name": "PDF Viewer", "description": "Portable Document Format", "filename": "internal-pdf-viewer"},
		{"name": "Chrome PDF Viewer", "description": "Portable Document Format", "filename": "internal-pdf-viewer"},
		{"name": "Chromium PDF Viewer", "description": "Portable Document Format", "filename": "internal-pdf-viewer"},
		{"name": "Microsoft Edge PDF Viewer", "description": "Portable Document Format", "filename": "internal-pdf-viewer"},
		{"name": "WebKit built-in PDF", "description": "Portable Document Format", "filename": "internal-pdf-viewer"},
	}

	fp["navigator.mimeTypes"] = []map[string]string{
		{"type": "application/pdf", "description": "Portable Document Format"},
		{"type": "text/pdf", "description": "Portable Document Format"},
	}

	generateUserAgentData(fp, cfg, profile)
}

func generateUserAgentData(fp map[string]interface{}, cfg Config, profile deviceProfile) {
	osInfo := GetOSVersionInfo(cfg.OS, profile.osVersion)
	platformVersion := osInfo.PlatformVersion

	var platform string
	switch cfg.OS {
	case "windows":
		platform = "Windows"
	case "macos":
		platform = "macOS"
	default:
		platform = "Linux"
	}

	fp["navigator.userAgentData.brands"] = []map[string]string{
		{"brand": "Chromium", "version": ChromeMajorVersion},
		{"brand": "Not_A Brand", "version": NotABrandVersion},
	}
	fp["navigator.userAgentData.fullVersionList"] = []map[string]string{
		{"brand": "Chromium", "version": ChromeFullVersion},
		{"brand": "Not_A Brand", "version": NotABrandFullVersion},
	}
	fp["navigator.userAgentData.mobile"] = false
	fp["navigator.userAgentData.model"] = ""
	fp["navigator.userAgentData.platform"] = platform
	fp["navigator.userAgentData.platformVersion"] = platformVersion
	fp["navigator.userAgentData.architecture"] = "x86"
	fp["navigator.userAgentData.bitness"] = "64"
	fp["navigator.userAgentData.uaFullVersion"] = ChromeFullVersion
	fp["navigator.userAgentData.wow64"] = false
}

func generateScreen(fp map[string]interface{}, cfg Config, profile deviceProfile) {
	w, h := profile.screen.Width, profile.screen.Height

	// OS-specific window chrome dimensions
	var borderW, chromeH int
	switch cfg.OS {
	case "windows":
		borderW = 16 // 8px each side for Windows 10/11 border + scrollbar
		chromeH = 39 // titlebar + tabs
	case "macos":
		borderW = 15 // scrollbar only, no visible border
		chromeH = 28 // titlebar
	default: // linux
		borderW = 15
		chromeH = 37
	}
	innerW, innerH := w-borderW, h-chromeH

	fp["screen.width"] = w
	fp["screen.height"] = h
	fp["screen.availWidth"] = w
	fp["screen.availHeight"] = h
	fp["screen.availLeft"] = 0
	fp["screen.availTop"] = 0
	fp["screen.colorDepth"] = 24
	fp["screen.pixelDepth"] = 24

	fp["window.outerWidth"] = w
	fp["window.outerHeight"] = h
	fp["window.innerWidth"] = innerW
	fp["window.innerHeight"] = innerH
	fp["window.screenX"] = 0
	fp["window.screenY"] = 0
	fp["window.screenLeft"] = 0
	fp["window.screenTop"] = 0
	fp["window.devicePixelRatio"] = 1
	fp["window.scrollX"] = 0
	fp["window.scrollY"] = 0
	fp["window.pageXOffset"] = 0
	fp["window.pageYOffset"] = 0
	fp["window.history.length"] = randInt(1, 10)

	// Document body properties
	fp["document.body.clientLeft"] = 0
	fp["document.body.clientTop"] = 0
	fp["document.body.clientWidth"] = innerW
	fp["document.body.clientHeight"] = innerH
	fp["document.body.scrollWidth"] = innerW
	fp["document.body.scrollHeight"] = innerH

	// Document element properties
	fp["document.documentElement.clientWidth"] = innerW
	fp["document.documentElement.clientHeight"] = innerH
	fp["document.documentElement.offsetWidth"] = innerW
	fp["document.documentElement.offsetHeight"] = innerH
	fp["document.documentElement.scrollWidth"] = innerW
	fp["document.documentElement.scrollHeight"] = innerH

	// Visual Viewport
	fp["window.visualViewport.width"] = innerW
	fp["window.visualViewport.height"] = innerH
	fp["window.visualViewport.offsetLeft"] = 0
	fp["window.visualViewport.offsetTop"] = 0
	fp["window.visualViewport.pageLeft"] = 0
	fp["window.visualViewport.pageTop"] = 0
	fp["window.visualViewport.scale"] = 1

	// Document visibility
	fp["document.visibilityState"] = "visible"
	fp["document.hidden"] = false
}

func generateHeaders(fp map[string]interface{}, cfg Config, profile deviceProfile) {
	osInfo := GetOSVersionInfo(cfg.OS, profile.osVersion)
	platformVersion := osInfo.PlatformVersion

	var platform string
	switch cfg.OS {
	case "windows":
		platform = "Windows"
	case "macos":
		platform = "macOS"
	default:
		platform = "Linux"
	}

	fp["headers.User-Agent"] = profile.userAgent
	fp["headers.Accept"] = "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7"
	fp["headers.Accept-Encoding"] = "gzip, deflate, br, zstd"
	fp["headers.Accept-Language"] = fmt.Sprintf("%s,%s;q=0.9", cfg.Locale, cfg.Locale[:2])
	fp["headers.Sec-CH-UA"] = SecCHUA
	fp["headers.Sec-CH-UA-Mobile"] = "?0"
	fp["headers.Sec-CH-UA-Platform"] = fmt.Sprintf(`"%s"`, platform)
	fp["headers.Sec-CH-UA-Platform-Version"] = fmt.Sprintf(`"%s"`, platformVersion)
	fp["headers.Sec-CH-UA-Arch"] = `"x86"`
	fp["headers.Sec-CH-UA-Bitness"] = `"64"`
	fp["headers.Sec-CH-UA-Full-Version"] = SecCHUAFullVersion
	fp["headers.Sec-CH-UA-Full-Version-List"] = SecCHUAFullVersionList
	fp["headers.Sec-CH-UA-Model"] = `""`
	fp["headers.Sec-CH-UA-WoW64"] = "?0"
	fp["headers.Sec-Fetch-Dest"] = "document"
	fp["headers.Sec-Fetch-Mode"] = "navigate"
	fp["headers.Sec-Fetch-Site"] = "none"
	fp["headers.Sec-Fetch-User"] = "?1"
	fp["headers.Upgrade-Insecure-Requests"] = "1"
}

func generateCanvas(fp map[string]interface{}, rng *seededRand) {
	// Canvas noise is always enabled for fingerprint protection
	fp["canvas:noise:enabled"] = true
	fp["canvas:noise:seed"] = rng.deriveSeed("canvas")
	fp["canvas:noise:offset"] = 0.0001
}

func generateAudio(fp map[string]interface{}, cfg Config) {
	fp["AudioContext:maxChannelCount"] = 2

	switch cfg.OS {
	case "windows":
		fp["AudioContext:outputLatency"] = 0.02
	case "macos":
		fp["AudioContext:outputLatency"] = 0.013
	default:
		fp["AudioContext:outputLatency"] = 0.01
	}
}

func generateConnection(fp map[string]interface{}, rng *seededRand) {
	fp["connection.effectiveType"] = "4g"
	fp["connection.downlink"] = float64(25 + rng.intn(50))
	fp["connection.rtt"] = 30 + rng.intn(70)
	fp["connection.saveData"] = false
}

func generateBattery(fp map[string]interface{}, rng *seededRand) {
	level := 0.70 + float64(rng.intn(30))/100.0

	if level >= 1.0 {
		fp["battery:charging"] = true
		fp["battery:chargingTime"] = 0
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = 1.0
	} else {
		fp["battery:charging"] = true
		remainingPercent := (1.0 - level) * 100
		chargingTime := int(remainingPercent * 360)
		fp["battery:chargingTime"] = chargingTime
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = level
	}
}

func generateMediaDevices(fp map[string]interface{}, cfg Config, rng *seededRand) {
	audioInputId := generateDeviceIdSeeded(rng)
	audioOutputId := generateDeviceIdSeeded(rng)
	groupId := generateDeviceIdSeeded(rng)

	var audioInputLabel, audioOutputLabel string
	switch cfg.OS {
	case "windows":
		audioInputLabel = "Microphone (Realtek High Definition Audio)"
		audioOutputLabel = "Speakers (Realtek High Definition Audio)"
	case "macos":
		audioInputLabel = "MacBook Pro Microphone"
		audioOutputLabel = "MacBook Pro Speakers"
	default:
		audioInputLabel = "Built-in Audio Analog Stereo"
		audioOutputLabel = "Built-in Audio Analog Stereo"
	}

	fp["mediaDevices"] = map[string]interface{}{
		"audioinput": []map[string]string{
			{"deviceId": audioInputId, "label": audioInputLabel, "groupId": groupId},
		},
		"audiooutput": []map[string]string{
			{"deviceId": audioOutputId, "label": audioOutputLabel, "groupId": groupId},
		},
		"videoinput": []map[string]string{},
	}

	fp["mediaDevices:enabled"] = true
	fp["mediaDevices:micros"] = 1
	fp["mediaDevices:speakers"] = 1
	fp["mediaDevices:webcams"] = 0
}

func generateDeviceIdSeeded(rng *seededRand) string {
	const chars = "0123456789abcdef"
	result := make([]byte, 64)
	for i := range result {
		result[i] = chars[rng.intn(16)]
	}
	return string(result)
}

func generateTimezoneLocale(fp map[string]interface{}, cfg Config) {
	fp["timezone"] = cfg.Timezone

	lang := cfg.Locale
	region := "US"
	if len(lang) >= 5 && lang[2] == '-' {
		region = lang[3:5]
	}

	fp["locale:language"] = lang
	fp["locale:region"] = region
}

func generateFonts(fp map[string]interface{}, cfg Config, rng *seededRand) {
	fonts := GetFontsForOS(cfg.OS)
	fp["fonts"] = fonts
	fp["fonts:noise:seed"] = rng.deriveSeed("fonts")
}

func generateGeolocation(fp map[string]interface{}) {
	fp["geolocation:latitude"] = nil
	fp["geolocation:longitude"] = nil
	fp["geolocation:accuracy"] = nil
}

func generatePermissions(fp map[string]interface{}, cfg Config) {
	if cfg.Permissions == nil {
		return
	}
	for name, state := range cfg.Permissions {
		key := "permissions:" + name
		fp[key] = state
	}
}

func generateVoices(fp map[string]interface{}, cfg Config) {
	var voicesToUse []Voice

	if len(cfg.Voices) > 0 {
		voicesToUse = cfg.Voices
	} else {
		voicesToUse = getDefaultVoicesForOS(cfg.OS)
	}

	if len(voicesToUse) == 0 {
		return
	}

	voices := make([]map[string]interface{}, len(voicesToUse))
	for i, v := range voicesToUse {
		voices[i] = map[string]interface{}{
			"lang":           v.Lang,
			"name":           v.Name,
			"voiceUri":       v.VoiceURI,
			"isDefault":      v.IsDefault,
			"isLocalService": v.IsLocalService,
		}
	}
	fp["voices"] = voices
}

func getDefaultVoicesForOS(os string) []Voice {
	switch os {
	case "windows":
		return []Voice{
			{Lang: "en-US", Name: "Microsoft David - English (United States)", VoiceURI: "Microsoft David - English (United States)", IsDefault: true, IsLocalService: true},
			{Lang: "en-US", Name: "Microsoft Zira - English (United States)", VoiceURI: "Microsoft Zira - English (United States)", IsDefault: false, IsLocalService: true},
			{Lang: "en-US", Name: "Microsoft Mark - English (United States)", VoiceURI: "Microsoft Mark - English (United States)", IsDefault: false, IsLocalService: true},
		}
	case "macos":
		return []Voice{
			{Lang: "en-US", Name: "Samantha", VoiceURI: "Samantha", IsDefault: true, IsLocalService: true},
			{Lang: "en-US", Name: "Alex", VoiceURI: "Alex", IsDefault: false, IsLocalService: true},
			{Lang: "en-GB", Name: "Daniel", VoiceURI: "Daniel", IsDefault: false, IsLocalService: true},
		}
	default:
		return []Voice{
			{Lang: "en-US", Name: "English (America)", VoiceURI: "English (America)", IsDefault: true, IsLocalService: true},
			{Lang: "en-GB", Name: "English (Great Britain)", VoiceURI: "English (Great Britain)", IsDefault: false, IsLocalService: true},
		}
	}
}

func generateRectsNoise(fp map[string]interface{}, rng *seededRand) {
	// Rects noise is always enabled for fingerprint protection
	fp["rects:noise:enabled"] = true
	fp["rects:noise:seed"] = rng.deriveSeed("rects")
}

func isValidIPv4(ip string) bool {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if len(part) == 0 || len(part) > 3 {
			return false
		}
		n := 0
		for _, c := range part {
			if c < '0' || c > '9' {
				return false
			}
			n = n*10 + int(c-'0')
		}
		if n > 255 {
			return false
		}
		if len(part) > 1 && part[0] == '0' {
			return false
		}
	}
	return true
}

func isValidIPv6(ip string) bool {
	if !strings.Contains(ip, ":") {
		return false
	}
	for _, c := range ip {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || c == ':') {
			return false
		}
	}
	return true
}

func isValidIP(ip string) bool {
	return isValidIPv4(ip) || isValidIPv6(ip)
}

func generateWebRTC(fp map[string]interface{}, cfg Config) {
	if cfg.DisableWebRTC {
		fp["webrtc:disabled"] = true
		return
	}

	if cfg.WebRTCLocalIP != "" {
		if !isValidIP(cfg.WebRTCLocalIP) {
			fmt.Printf("WARNING: WebRTCLocalIP '%s' does not appear to be a valid IP address\n", cfg.WebRTCLocalIP)
		}
		fp["webrtc:localIp"] = cfg.WebRTCLocalIP
	}
	if cfg.WebRTCPublicIP != "" {
		if !isValidIP(cfg.WebRTCPublicIP) {
			fmt.Printf("WARNING: WebRTCPublicIP '%s' does not appear to be a valid IP address\n", cfg.WebRTCPublicIP)
		}
		fp["webrtc:publicIp"] = cfg.WebRTCPublicIP
	}
}
