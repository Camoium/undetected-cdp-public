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

func generateScreen(fp map[string]interface{}, cfg Config, profile deviceProfile, rng *seededRand) {
	w, h := profile.screen.Width, profile.screen.Height

	// OS-specific window chrome dimensions and taskbar
	var borderW, chromeH, taskbarH int
	switch cfg.OS {
	case "windows":
		borderW = 16  // 8px each side for Windows 10/11 border + scrollbar
		chromeH = 39  // titlebar + tabs
		taskbarH = 40 // Windows taskbar (can be 40-72px)
		if rng.intn(10) < 2 {
			taskbarH = 48 // Some users have larger taskbar
		}
	case "macos":
		borderW = 15  // scrollbar only, no visible border
		chromeH = 28  // titlebar
		taskbarH = 25 // macOS menu bar (dock is usually auto-hide or side)
		// Some users have dock visible at bottom
		if rng.intn(10) < 3 {
			taskbarH = 25 + 70 // menu bar + dock
		}
	default: // linux
		borderW = 15
		chromeH = 37
		taskbarH = 28 // GNOME/KDE panel
		if rng.intn(10) < 3 {
			taskbarH = 48 // Some desktop environments have larger panels
		}
	}
	innerW, innerH := w-borderW, h-chromeH-taskbarH

	// Calculate available screen (minus taskbar)
	availH := h - taskbarH

	fp["screen.width"] = w
	fp["screen.height"] = h
	fp["screen.availWidth"] = w
	fp["screen.availHeight"] = availH
	fp["screen.availLeft"] = 0
	fp["screen.availTop"] = 0 // Taskbar at bottom (most common)
	fp["screen.colorDepth"] = 24
	fp["screen.pixelDepth"] = 24

	// Window position - not always at (0,0)
	// Most users have window somewhat positioned, but many maximize
	var screenX, screenY int
	if rng.intn(10) < 6 {
		// 60% maximized or near-maximized
		screenX = 0
		screenY = 0
	} else {
		// 40% have window offset slightly
		screenX = rng.intn(100)
		screenY = rng.intn(50)
	}

	fp["window.outerWidth"] = w - screenX
	fp["window.outerHeight"] = h - taskbarH - screenY
	fp["window.innerWidth"] = innerW - screenX
	fp["window.innerHeight"] = innerH - screenY
	fp["window.screenX"] = screenX
	fp["window.screenY"] = screenY
	fp["window.screenLeft"] = screenX
	fp["window.screenTop"] = screenY
	fp["window.devicePixelRatio"] = 1
	fp["window.scrollX"] = 0
	fp["window.scrollY"] = 0
	fp["window.pageXOffset"] = 0
	fp["window.pageYOffset"] = 0

	// History length: use seeded RNG, realistic range (2-20 is common for active browsing)
	fp["window.history.length"] = 2 + rng.intn(18)

	// Document body properties
	actualInnerW := innerW - screenX
	actualInnerH := innerH - screenY
	fp["document.body.clientLeft"] = 0
	fp["document.body.clientTop"] = 0
	fp["document.body.clientWidth"] = actualInnerW
	fp["document.body.clientHeight"] = actualInnerH
	fp["document.body.scrollWidth"] = actualInnerW
	fp["document.body.scrollHeight"] = actualInnerH

	// Document element properties
	fp["document.documentElement.clientWidth"] = actualInnerW
	fp["document.documentElement.clientHeight"] = actualInnerH
	fp["document.documentElement.offsetWidth"] = actualInnerW
	fp["document.documentElement.offsetHeight"] = actualInnerH
	fp["document.documentElement.scrollWidth"] = actualInnerW
	fp["document.documentElement.scrollHeight"] = actualInnerH

	// Visual Viewport
	fp["window.visualViewport.width"] = actualInnerW
	fp["window.visualViewport.height"] = actualInnerH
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
	// Chrome's Network Information API returns specific bucketed values
	// effectiveType: "slow-2g", "2g", "3g", "4g"
	// downlink: capped at 10 Mbps, reported in specific values
	// rtt: rounded to nearest 25ms

	fp["connection.effectiveType"] = "4g"

	// Chrome downlink values are capped at 10 Mbps and use specific buckets
	// Common values: 1.4, 1.5, 2.3, 4.2, 5.6, 7.3, 8.8, 10
	downlinkOptions := []float64{1.4, 1.5, 2.3, 2.8, 4.2, 5.6, 7.3, 8.8, 10, 10, 10}
	fp["connection.downlink"] = downlinkOptions[rng.intn(len(downlinkOptions))]

	// Chrome RTT is rounded to nearest 25ms
	// Common values for 4g: 50, 75, 100, 125, 150
	rttOptions := []int{50, 50, 75, 75, 100, 100, 125, 150}
	fp["connection.rtt"] = rttOptions[rng.intn(len(rttOptions))]

	fp["connection.saveData"] = false
}

func generateBattery(fp map[string]interface{}, cfg Config, rng *seededRand) {
	// Desktop PCs typically don't have battery API (returns null/rejected promise)
	// But Chrome on desktop still exposes the API, just with default values
	// Laptops have real battery data

	// Determine if this is likely a "laptop" based on screen size and OS
	// macOS is almost always laptop, Windows/Linux can be either
	isLaptop := cfg.OS == "macos" || rng.intn(10) < 6 // 60% of Win/Linux are laptops

	if !isLaptop {
		// Desktop: fully charged, plugged in (simulates AC power)
		fp["battery:charging"] = true
		fp["battery:chargingTime"] = 0
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = 1.0
		return
	}

	// Laptop: realistic battery behavior
	// Charging probability: ~40% of laptop users are plugged in
	isCharging := rng.intn(10) < 4

	// Battery level distribution (weighted toward higher levels - users charge before low)
	levelOptions := []float64{0.45, 0.52, 0.61, 0.68, 0.75, 0.82, 0.89, 0.95, 1.0, 1.0}
	level := levelOptions[rng.intn(len(levelOptions))]

	if level >= 1.0 {
		// Fully charged
		fp["battery:charging"] = isCharging
		fp["battery:chargingTime"] = 0
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = 1.0
	} else if isCharging {
		// Charging but not full
		remainingPercent := (1.0 - level) * 100
		// Charging time: roughly 1-2 hours for full charge from current level
		chargingTime := int(remainingPercent * float64(180+rng.intn(180))) // 3-6 min per %
		fp["battery:charging"] = true
		fp["battery:chargingTime"] = chargingTime
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = level
	} else {
		// On battery (not charging)
		// Discharging time: roughly 2-6 hours depending on level
		dischargingTime := int(level * float64(7200+rng.intn(14400))) // 2-6 hours scaled
		fp["battery:charging"] = false
		fp["battery:chargingTime"] = nil
		fp["battery:dischargingTime"] = dischargingTime
		fp["battery:level"] = level
	}
}

func generateMediaDevices(fp map[string]interface{}, cfg Config, rng *seededRand) {
	audioInputId := generateDeviceIdSeeded(rng)
	audioOutputId := generateDeviceIdSeeded(rng)
	groupId := generateDeviceIdSeeded(rng)

	var audioInputLabel, audioOutputLabel string
	var hasWebcam bool
	var webcamLabel string

	switch cfg.OS {
	case "windows":
		audioInputLabel = "Microphone (Realtek High Definition Audio)"
		audioOutputLabel = "Speakers (Realtek High Definition Audio)"
		// ~70% of Windows laptops/desktops have webcam
		hasWebcam = rng.intn(10) < 7
		if hasWebcam {
			webcamLabels := []string{
				"Integrated Webcam",
				"HD Webcam",
				"USB2.0 HD UVC WebCam",
				"Logitech HD Webcam C270",
				"HP TrueVision HD Camera",
			}
			webcamLabel = webcamLabels[rng.intn(len(webcamLabels))]
		}
	case "macos":
		audioInputLabel = "MacBook Pro Microphone"
		audioOutputLabel = "MacBook Pro Speakers"
		// ~95% of Macs have FaceTime camera
		hasWebcam = rng.intn(20) < 19
		webcamLabel = "FaceTime HD Camera"
	default: // linux
		audioInputLabel = "Built-in Audio Analog Stereo"
		audioOutputLabel = "Built-in Audio Analog Stereo"
		// ~50% of Linux users have webcam (mix of desktops/laptops)
		hasWebcam = rng.intn(10) < 5
		if hasWebcam {
			webcamLabels := []string{
				"Integrated Camera",
				"USB 2.0 Camera",
				"HD Webcam",
			}
			webcamLabel = webcamLabels[rng.intn(len(webcamLabels))]
		}
	}

	videoInputs := []map[string]string{}
	webcamCount := 0
	if hasWebcam {
		webcamId := generateDeviceIdSeeded(rng)
		webcamGroupId := generateDeviceIdSeeded(rng)
		videoInputs = append(videoInputs, map[string]string{
			"deviceId": webcamId,
			"label":    webcamLabel,
			"groupId":  webcamGroupId,
		})
		webcamCount = 1
	}

	fp["mediaDevices"] = map[string]interface{}{
		"audioinput": []map[string]string{
			{"deviceId": audioInputId, "label": audioInputLabel, "groupId": groupId},
		},
		"audiooutput": []map[string]string{
			{"deviceId": audioOutputId, "label": audioOutputLabel, "groupId": groupId},
		},
		"videoinput": videoInputs,
	}

	fp["mediaDevices:enabled"] = true
	fp["mediaDevices:micros"] = 1
	fp["mediaDevices:speakers"] = 1
	fp["mediaDevices:webcams"] = webcamCount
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
