package fingerprint

import "fmt"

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
	innerW, innerH := w-17, h-111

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
	fp["window.history.length"] = randInt(1, 10)

	fp["document.body.clientWidth"] = innerW
	fp["document.body.clientHeight"] = innerH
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
	sampleRate := cfg.AudioSampleRate
	if sampleRate == 0 {
		sampleRate = 48000
	}
	fp["AudioContext:sampleRate"] = sampleRate
	fp["AudioContext:maxChannelCount"] = 6

	// Audio latency values (in seconds)
	// baseLatency: The base latency of the AudioContext
	// outputLatency: The output latency of the audio context
	// These values vary by OS and audio hardware
	switch cfg.OS {
	case "windows":
		// Windows typically has higher latency due to WASAPI/DirectSound
		fp["AudioContext:baseLatency"] = 0.01   // 10ms - typical for Windows
		fp["AudioContext:outputLatency"] = 0.02 // 20ms
	case "macos":
		// macOS CoreAudio has lower latency
		fp["AudioContext:baseLatency"] = 0.005333333333333333   // ~5.3ms
		fp["AudioContext:outputLatency"] = 0.013333333333333334 // ~13.3ms
	default: // linux
		// Linux with PulseAudio/ALSA
		fp["AudioContext:baseLatency"] = 0.005333333333333333   // ~5.3ms
		fp["AudioContext:outputLatency"] = 0.010666666666666666 // ~10.7ms
	}

	// Audio noise for OfflineAudioContext fingerprint protection
	fp["audio:noise:enabled"] = cfg.AudioNoise
	if cfg.AudioNoise {
		// Use AudioNoiseSeed if provided, otherwise fall back to CanvasNoiseSeed, then random
		if cfg.AudioNoiseSeed != 0 {
			fp["audio:noise:seed"] = cfg.AudioNoiseSeed
		} else if cfg.CanvasNoiseSeed != 0 {
			fp["audio:noise:seed"] = cfg.CanvasNoiseSeed
		} else {
			fp["audio:noise:seed"] = randInt(0, 1073741823)
		}
	}
}

func generateConnection(fp map[string]interface{}) {
	fp["connection.effectiveType"] = "4g"
	fp["connection.downlink"] = 10
	fp["connection.rtt"] = randInt(50, 150)
	fp["connection.saveData"] = false
}

func generateBattery(fp map[string]interface{}) {
	fp["battery:charging"] = true
	fp["battery:chargingTime"] = 0
	fp["battery:dischargingTime"] = nil
	fp["battery:level"] = 0.85
}

func generateMediaDevices(fp map[string]interface{}) {
	// Generate media devices in the format expected by CamoConfig::MMediaDevices()
	// The C++ code expects a nested structure with device arrays
	fp["mediaDevices"] = map[string]interface{}{
		"audioinput": []map[string]string{
			{"deviceId": "default", "label": "Default", "groupId": "default"},
		},
		"audiooutput": []map[string]string{
			{"deviceId": "default", "label": "Default", "groupId": "default"},
		},
		"videoinput": []map[string]string{},
	}

	// Also keep the simple format for verification purposes
	fp["mediaDevices:enabled"] = true
	fp["mediaDevices:micros"] = 1
	fp["mediaDevices:speakers"] = 1
	fp["mediaDevices:webcams"] = 0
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
	if len(cfg.Voices) == 0 {
		return
	}
	// Convert to the format expected by CamoConfig::MVoices()
	voices := make([]map[string]interface{}, len(cfg.Voices))
	for i, v := range cfg.Voices {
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
