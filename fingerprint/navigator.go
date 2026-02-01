package fingerprint

import (
	"fmt"
	"strings"
)

func generateNavigator(fp map[string]interface{}, cfg Config) {
	ua := cfg.UserAgent
	if ua == "" {
		ua = buildUserAgent(cfg)
	}

	osInfo := GetOSVersionInfo(cfg.OS, cfg.OSVersion)
	platform := osInfo.Platform

	var appVersion string
	switch cfg.OS {
	case "windows":
		appVersion = fmt.Sprintf("5.0 (%s; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36", osInfo.UAFragment)
	case "macos":
		appVersion = fmt.Sprintf("5.0 (Macintosh; Intel %s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36", osInfo.UAFragment)
	default:
		appVersion = fmt.Sprintf("5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36", osInfo.UAFragment)
	}

	fp["navigator.userAgent"] = ua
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
	fp["navigator.hardwareConcurrency"] = cfg.HardwareConcurrency
	fp["navigator.deviceMemory"] = float64(cfg.DeviceMemory)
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

	generateUserAgentData(fp, cfg)
}

func buildUserAgent(cfg Config) string {
	osInfo := GetOSVersionInfo(cfg.OS, cfg.OSVersion)
	switch cfg.OS {
	case "windows":
		return fmt.Sprintf("Mozilla/5.0 (%s; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36", osInfo.UAFragment)
	case "macos":
		return fmt.Sprintf("Mozilla/5.0 (Macintosh; Intel %s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36", osInfo.UAFragment)
	default:
		return fmt.Sprintf("Mozilla/5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36", osInfo.UAFragment)
	}
}

func generateUserAgentData(fp map[string]interface{}, cfg Config) {
	osInfo := GetOSVersionInfo(cfg.OS, cfg.OSVersion)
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
		{"brand": "Chromium", "version": "143"},
		{"brand": "Not_A Brand", "version": "24"},
	}
	fp["navigator.userAgentData.fullVersionList"] = []map[string]string{
		{"brand": "Chromium", "version": "143.0.7499.169"},
		{"brand": "Not_A Brand", "version": "24.0.0.0"},
	}
	fp["navigator.userAgentData.mobile"] = false
	fp["navigator.userAgentData.model"] = ""
	fp["navigator.userAgentData.platform"] = platform
	fp["navigator.userAgentData.platformVersion"] = platformVersion
	fp["navigator.userAgentData.architecture"] = "x86"
	fp["navigator.userAgentData.bitness"] = "64"
	fp["navigator.userAgentData.uaFullVersion"] = "143.0.7499.169"
	fp["navigator.userAgentData.wow64"] = false
}

func generateScreen(fp map[string]interface{}, cfg Config) {
	w, h := cfg.Screen.Width, cfg.Screen.Height

	// OS-specific window chrome dimensions
	// Windows: ~8px border width on each side (16 total) + scrollbar, ~39px titlebar+tabs
	// macOS: ~0px border, ~28px titlebar
	// Linux: varies by WM, typically ~6px border, ~37px titlebar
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
	// Aliases for scrollX/scrollY (IE/Edge compatibility)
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

	// Visual Viewport (should match innerWidth/innerHeight)
	fp["window.visualViewport.width"] = innerW
	fp["window.visualViewport.height"] = innerH
	fp["window.visualViewport.offsetLeft"] = 0
	fp["window.visualViewport.offsetTop"] = 0
	fp["window.visualViewport.pageLeft"] = 0
	fp["window.visualViewport.pageTop"] = 0
	fp["window.visualViewport.scale"] = 1

	// Document visibility (for headless detection bypass)
	fp["document.visibilityState"] = "visible"
	fp["document.hidden"] = false
}

func generateHeaders(fp map[string]interface{}, cfg Config) {
	ua := cfg.UserAgent
	if ua == "" {
		ua = buildUserAgent(cfg)
	}

	osInfo := GetOSVersionInfo(cfg.OS, cfg.OSVersion)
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

	fp["headers.User-Agent"] = ua
	fp["headers.Accept"] = "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7"
	fp["headers.Accept-Encoding"] = "gzip, deflate, br, zstd"
	fp["headers.Accept-Language"] = fmt.Sprintf("%s,%s;q=0.9", cfg.Locale, cfg.Locale[:2])
	fp["headers.Sec-CH-UA"] = `"Chromium";v="143", "Not_A Brand";v="24"`
	fp["headers.Sec-CH-UA-Mobile"] = "?0"
	fp["headers.Sec-CH-UA-Platform"] = fmt.Sprintf(`"%s"`, platform)
	fp["headers.Sec-CH-UA-Platform-Version"] = fmt.Sprintf(`"%s"`, platformVersion)
	fp["headers.Sec-CH-UA-Arch"] = `"x86"`
	fp["headers.Sec-CH-UA-Bitness"] = `"64"`
	fp["headers.Sec-CH-UA-Full-Version"] = `"143.0.7499.169"`
	fp["headers.Sec-CH-UA-Full-Version-List"] = `"Chromium";v="143.0.7499.169", "Not_A Brand";v="24.0.0.0"`
	fp["headers.Sec-CH-UA-Model"] = `""`
	fp["headers.Sec-CH-UA-WoW64"] = "?0"
	fp["headers.Sec-Fetch-Dest"] = "document"
	fp["headers.Sec-Fetch-Mode"] = "navigate"
	fp["headers.Sec-Fetch-Site"] = "none"
	fp["headers.Sec-Fetch-User"] = "?1"
	fp["headers.Upgrade-Insecure-Requests"] = "1"
}

func generateCanvas(fp map[string]interface{}, cfg Config) {
	fp["canvas:noise:enabled"] = cfg.CanvasNoise
	if cfg.CanvasNoise {
		if cfg.CanvasNoiseSeed != 0 {
			fp["canvas:noise:seed"] = cfg.CanvasNoiseSeed
		} else {
			fp["canvas:noise:seed"] = randInt(-1000, 1000)
		}
		fp["canvas:noise:offset"] = 0.0001
	}
}

func generateAudio(fp map[string]interface{}, cfg Config) {
	// Audio fingerprint spoofing - minimal approach (like Camoufox)
	// Only spoof: maxChannelCount and outputLatency
	// Do NOT spoof: sampleRate (causes mismatch), baseLatency (hardware-dependent)
	// Do NOT add noise to audio data (easily detected as modification)

	// Standard channel count for most systems
	fp["AudioContext:maxChannelCount"] = 2

	// Only set outputLatency - typical values by OS
	// Do NOT set baseLatency to avoid detection (let hardware value through)
	switch cfg.OS {
	case "windows":
		// Windows typically has higher latency due to WASAPI
		fp["AudioContext:outputLatency"] = 0.02 // 20ms typical
	case "macos":
		// macOS CoreAudio has lower latency
		fp["AudioContext:outputLatency"] = 0.013 // ~13ms
	default: // linux
		// Linux with PulseAudio/ALSA
		fp["AudioContext:outputLatency"] = 0.01 // ~10ms
	}

	// NOTE: Audio noise is DISABLED as it causes detection
	// Adding noise to OfflineAudioContext creates unique fingerprints
	// that don't match known browser profiles
	// The cfg.AudioNoise setting is intentionally ignored
}

func generateConnection(fp map[string]interface{}) {
	fp["connection.effectiveType"] = "4g"
	// 4G typically has 25-100 Mbps downlink, use realistic values
	fp["connection.downlink"] = float64(randInt(25, 75))
	fp["connection.rtt"] = randInt(30, 100)
	fp["connection.saveData"] = false
}

func generateBattery(fp map[string]interface{}) {
	// Generate realistic battery values
	// Level varies between 0.70 and 1.0 (70-100%)
	level := 0.70 + float64(randInt(0, 30))/100.0

	if level >= 1.0 {
		// Fully charged
		fp["battery:charging"] = true
		fp["battery:chargingTime"] = 0
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = 1.0
	} else {
		// Charging with time remaining
		fp["battery:charging"] = true
		// Estimate charging time: ~3600 seconds per 10% when charging
		remainingPercent := (1.0 - level) * 100
		chargingTime := int(remainingPercent * 360) // seconds to full
		fp["battery:chargingTime"] = chargingTime
		fp["battery:dischargingTime"] = nil
		fp["battery:level"] = level
	}
}

func generateMediaDevices(fp map[string]interface{}, cfg Config) {
	// Generate realistic device IDs (random hex strings)
	audioInputId := generateDeviceId()
	audioOutputId := generateDeviceId()
	groupId := generateDeviceId()

	// OS-specific audio device labels
	var audioInputLabel, audioOutputLabel string
	switch cfg.OS {
	case "windows":
		audioInputLabel = "Microphone (Realtek High Definition Audio)"
		audioOutputLabel = "Speakers (Realtek High Definition Audio)"
	case "macos":
		audioInputLabel = "MacBook Pro Microphone"
		audioOutputLabel = "MacBook Pro Speakers"
	default: // linux
		audioInputLabel = "Built-in Audio Analog Stereo"
		audioOutputLabel = "Built-in Audio Analog Stereo"
	}

	// Generate media devices in the format expected by CamoConfig::MMediaDevices()
	// The C++ code expects a nested structure with device arrays
	fp["mediaDevices"] = map[string]interface{}{
		"audioinput": []map[string]string{
			{"deviceId": audioInputId, "label": audioInputLabel, "groupId": groupId},
		},
		"audiooutput": []map[string]string{
			{"deviceId": audioOutputId, "label": audioOutputLabel, "groupId": groupId},
		},
		"videoinput": []map[string]string{},
	}

	// Also keep the simple format for verification purposes
	fp["mediaDevices:enabled"] = true
	fp["mediaDevices:micros"] = 1
	fp["mediaDevices:speakers"] = 1
	fp["mediaDevices:webcams"] = 0
}

// generateDeviceId creates a random device ID similar to real browser device IDs
func generateDeviceId() string {
	const chars = "0123456789abcdef"
	result := make([]byte, 64)
	for i := range result {
		result[i] = chars[randInt(0, 15)]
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

func generateFonts(fp map[string]interface{}, cfg Config) {
	// Get fonts from fonts.json based on target OS
	fonts := GetFontsForOS(cfg.OS)
	fp["fonts"] = fonts
	fmt.Println("len", cfg.OS, len(fonts))

	// Use provided seed or generate random
	if cfg.FontNoiseSeed != 0 {
		fp["fonts:noise:seed"] = cfg.FontNoiseSeed
	} else {
		fp["fonts:noise:seed"] = randInt(0, 1073741823)
	}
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
		// Map short names to full config keys
		key := "permissions:" + name
		fp[key] = state
	}
}

func generateVoices(fp map[string]interface{}, cfg Config) {
	var voicesToUse []Voice

	if len(cfg.Voices) > 0 {
		voicesToUse = cfg.Voices
	} else {
		// Generate default OS-specific voices
		voicesToUse = getDefaultVoicesForOS(cfg.OS)
	}

	if len(voicesToUse) == 0 {
		return
	}

	// Convert to the format expected by CamoConfig::MVoices()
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

// getDefaultVoicesForOS returns default speech synthesis voices for the target OS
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
	default: // linux
		return []Voice{
			{Lang: "en-US", Name: "English (America)", VoiceURI: "English (America)", IsDefault: true, IsLocalService: true},
			{Lang: "en-GB", Name: "English (Great Britain)", VoiceURI: "English (Great Britain)", IsDefault: false, IsLocalService: true},
		}
	}
}

// generateRectsNoise enables noise for getClientRects and getBoundingClientRect APIs
// This prevents fingerprinting via rect dimension analysis
func generateRectsNoise(fp map[string]interface{}, cfg Config) {
	fp["rects:noise:enabled"] = cfg.RectsNoise
	if cfg.RectsNoise {
		// Use RectsNoiseSeed if provided, otherwise fall back to CanvasNoiseSeed, then random
		if cfg.RectsNoiseSeed != 0 {
			fp["rects:noise:seed"] = cfg.RectsNoiseSeed
		} else if cfg.CanvasNoiseSeed != 0 {
			fp["rects:noise:seed"] = cfg.CanvasNoiseSeed
		} else {
			fp["rects:noise:seed"] = randInt(0, 1073741823)
		}
	}
}

// isValidIPv4 checks if a string is a valid IPv4 address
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
		// No leading zeros (except for "0" itself)
		if len(part) > 1 && part[0] == '0' {
			return false
		}
	}
	return true
}

// isValidIPv6 checks if a string looks like a valid IPv6 address (basic check)
func isValidIPv6(ip string) bool {
	// Basic check: must contain at least one colon and valid hex characters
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

// isValidIP checks if a string is a valid IP address (IPv4 or IPv6)
func isValidIP(ip string) bool {
	return isValidIPv4(ip) || isValidIPv6(ip)
}

// generateWebRTC configures WebRTC IP spoofing
// This prevents local and public IP address leakage via ICE candidates
// IMPORTANT: WebRTCPublicIP should be set to your PROXY/VPN IP (the IP you want to appear as)
// NOT your real public IP!
func generateWebRTC(fp map[string]interface{}, cfg Config) {
	// If WebRTC is disabled, mark it in the fingerprint
	if cfg.DisableWebRTC {
		fp["webrtc:disabled"] = true
		return
	}

	if cfg.WebRTCLocalIP != "" {
		if !isValidIP(cfg.WebRTCLocalIP) {
			// Log warning but still set the value - let the C++ layer handle it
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

// generateTextMetrics enables text metrics noise
// This adds deterministic noise to canvas measureText() results
func generateTextMetrics(fp map[string]interface{}, cfg Config) {
	// Text metrics noise uses the same settings as canvas noise
	// It's automatically enabled when canvas noise is enabled
	// No additional configuration needed as it reads canvas:noise:enabled and canvas:noise:seed
	if cfg.TextMetrics && cfg.CanvasNoise {
		// Text metrics already uses canvas noise settings, just ensure it's configured
		// The C++ patch reads canvas:noise:enabled and canvas:noise:seed
	}
}

// generatePerformanceAPI enables performance API timing offset
// This adds small deterministic offsets to performance.now() and timeOrigin
func generatePerformanceAPI(fp map[string]interface{}, cfg Config) {
	// Performance API spoofing uses the same seed as canvas noise
	// The C++ patch reads canvas:noise:seed and applies timing offsets
	// No additional configuration needed
	if cfg.PerformanceAPI && cfg.CanvasNoise {
		// Performance API already uses canvas noise seed
		// The C++ patch automatically applies offsets when canvas:noise:seed is set
	}
}
