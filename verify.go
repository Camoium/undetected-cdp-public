package cdp

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
)

// FingerprintVerificationResult holds the result of fingerprint verification
type FingerprintVerificationResult struct {
	TotalChecks int                        `json:"total_checks"`
	Passed      int                        `json:"passed"`
	Failed      int                        `json:"failed"`
	Warnings    int                        `json:"warnings"`
	Details     []VerificationDetail       `json:"details"`
	ByCategory  map[string]CategorySummary `json:"by_category"`
}

// CategorySummary holds verification summary for a category
type CategorySummary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Warning int `json:"warning"`
}

// VerificationDetail holds a single verification check
type VerificationDetail struct {
	Property string      `json:"property"`
	Category string      `json:"category"`
	Expected interface{} `json:"expected"`
	Actual   interface{} `json:"actual"`
	Status   string      `json:"status"` // "pass", "fail", "warn"
	Message  string      `json:"message,omitempty"`
}

// VerifyFingerprint verifies browser fingerprint against expected values
func (p *Page) VerifyFingerprint(expectedFpPath string) (*FingerprintVerificationResult, error) {
	// Load expected fingerprint from file
	data, err := os.ReadFile(expectedFpPath)
	if err != nil {
		return nil, wrapError("verify_fingerprint", err)
	}

	var expected map[string]interface{}
	if err := json.Unmarshal(data, &expected); err != nil {
		return nil, wrapError("verify_fingerprint", err)
	}

	return p.VerifyFingerprintMap(expected)
}

// VerifyFingerprintMap verifies browser fingerprint against expected map
func (p *Page) VerifyFingerprintMap(expected map[string]interface{}) (*FingerprintVerificationResult, error) {
	// Collect actual browser values
	actual, err := p.CollectBrowserFingerprint()
	if err != nil {
		return nil, err
	}

	result := &FingerprintVerificationResult{
		Details:    []VerificationDetail{},
		ByCategory: make(map[string]CategorySummary),
	}

	// Properties to skip (internal config, can't be verified directly via JS)
	skipProps := map[string]bool{
		// Noise seeds - internal config
		"canvas:noise:enabled": true,
		"canvas:noise:offset":  true,
		"canvas:noise:seed":    true,
		"audio:noise:enabled":  true,
		"audio:noise:seed":     true,
		"fonts:noise:seed":     true,
		// WebGL parameters - huge nested objects, verified separately
		"webGl:parameters":              true,
		"webGl2:parameters":             true,
		"webGl:shaderPrecisionFormats":  true,
		"webGl2:shaderPrecisionFormats": true,
		// WebGL context attributes - browser may add extra keys
		"webGl:contextAttributes":  true,
		"webGl2:contextAttributes": true,
		// WebGL2 enabled - depends on GPU/driver availability (not yet spoofed)
		"webGl2Enabled": true,
		// Fonts array - too large, verified via sampling
		"fonts": true,
		// Media devices - requires user permission/gesture
		"mediaDevices:enabled":  true,
		"mediaDevices:micros":   true,
		"mediaDevices:speakers": true,
		"mediaDevices:webcams":  true,
	}

	for key, expectedVal := range expected {
		// Skip internal properties and headers (verified differently)
		if skipProps[key] || strings.HasPrefix(key, "headers.") {
			continue
		}

		category := categorizeProperty(key)
		actualVal, exists := actual[key]

		var detail VerificationDetail
		detail.Property = key
		detail.Category = category
		detail.Expected = expectedVal
		detail.Actual = actualVal

		if !exists {
			detail.Status = "warn"
			detail.Message = "Property not collected from browser"
		} else if compareValues(expectedVal, actualVal) {
			detail.Status = "pass"
		} else {
			detail.Status = "fail"
			detail.Message = "Value mismatch"
		}

		result.Details = append(result.Details, detail)
		result.TotalChecks++

		// Update category summary
		catSum := result.ByCategory[category]
		catSum.Total++
		switch detail.Status {
		case "pass":
			result.Passed++
			catSum.Passed++
		case "fail":
			result.Failed++
			catSum.Failed++
		case "warn":
			result.Warnings++
			catSum.Warning++
		}
		result.ByCategory[category] = catSum
	}

	return result, nil
}

// CollectBrowserFingerprint collects current browser fingerprint values
func (p *Page) CollectBrowserFingerprint() (map[string]interface{}, error) {
	script := `
(async function() {
	const fp = {};

	// Navigator properties
	fp['navigator.userAgent'] = navigator.userAgent;
	fp['navigator.appCodeName'] = navigator.appCodeName;
	fp['navigator.appName'] = navigator.appName;
	fp['navigator.appVersion'] = navigator.appVersion;
	fp['navigator.platform'] = navigator.platform;
	fp['navigator.product'] = navigator.product;
	fp['navigator.productSub'] = navigator.productSub;
	fp['navigator.vendor'] = navigator.vendor;
	fp['navigator.vendorSub'] = navigator.vendorSub;
	fp['navigator.language'] = navigator.language;
	fp['navigator.languages'] = Array.from(navigator.languages || []);
	fp['navigator.onLine'] = navigator.onLine;
	fp['navigator.cookieEnabled'] = navigator.cookieEnabled;
	fp['navigator.doNotTrack'] = navigator.doNotTrack;
	fp['navigator.maxTouchPoints'] = navigator.maxTouchPoints;
	fp['navigator.hardwareConcurrency'] = navigator.hardwareConcurrency;
	fp['navigator.deviceMemory'] = navigator.deviceMemory;
	fp['navigator.pdfViewerEnabled'] = navigator.pdfViewerEnabled;
	fp['navigator.webdriver'] = navigator.webdriver;

	// Plugins
	const plugins = [];
	for (let i = 0; i < navigator.plugins.length; i++) {
		plugins.push({
			name: navigator.plugins[i].name,
			description: navigator.plugins[i].description,
			filename: navigator.plugins[i].filename
		});
	}
	fp['navigator.plugins'] = plugins;

	// MimeTypes
	const mimeTypes = [];
	for (let i = 0; i < navigator.mimeTypes.length; i++) {
		mimeTypes.push({
			type: navigator.mimeTypes[i].type,
			description: navigator.mimeTypes[i].description
		});
	}
	fp['navigator.mimeTypes'] = mimeTypes;

	// User Agent Data (Client Hints)
	if (navigator.userAgentData) {
		fp['navigator.userAgentData.brands'] = navigator.userAgentData.brands;
		fp['navigator.userAgentData.mobile'] = navigator.userAgentData.mobile;
		fp['navigator.userAgentData.platform'] = navigator.userAgentData.platform;

		try {
			const highEntropy = await navigator.userAgentData.getHighEntropyValues([
				'architecture', 'bitness', 'fullVersionList', 'model',
				'platformVersion', 'uaFullVersion', 'wow64'
			]);
			fp['navigator.userAgentData.architecture'] = highEntropy.architecture;
			fp['navigator.userAgentData.bitness'] = highEntropy.bitness;
			fp['navigator.userAgentData.fullVersionList'] = highEntropy.fullVersionList;
			fp['navigator.userAgentData.model'] = highEntropy.model;
			fp['navigator.userAgentData.platformVersion'] = highEntropy.platformVersion;
			fp['navigator.userAgentData.uaFullVersion'] = highEntropy.uaFullVersion;
			fp['navigator.userAgentData.wow64'] = highEntropy.wow64;
		} catch (e) {}
	}

	// Screen properties
	fp['screen.width'] = screen.width;
	fp['screen.height'] = screen.height;
	fp['screen.availWidth'] = screen.availWidth;
	fp['screen.availHeight'] = screen.availHeight;
	fp['screen.availLeft'] = screen.availLeft || 0;
	fp['screen.availTop'] = screen.availTop || 0;
	fp['screen.colorDepth'] = screen.colorDepth;
	fp['screen.pixelDepth'] = screen.pixelDepth;

	// Window properties
	fp['window.outerWidth'] = window.outerWidth;
	fp['window.outerHeight'] = window.outerHeight;
	fp['window.innerWidth'] = window.innerWidth;
	fp['window.innerHeight'] = window.innerHeight;
	fp['window.screenX'] = window.screenX;
	fp['window.screenY'] = window.screenY;
	fp['window.screenLeft'] = window.screenLeft;
	fp['window.screenTop'] = window.screenTop;
	fp['window.devicePixelRatio'] = window.devicePixelRatio;

	// Timezone
	fp['timezone'] = Intl.DateTimeFormat().resolvedOptions().timeZone;

	// Locale
	fp['locale:language'] = Intl.DateTimeFormat().resolvedOptions().locale;

	// WebGL
	const canvas = document.createElement('canvas');
	const gl = canvas.getContext('webgl');
	const gl2 = canvas.getContext('webgl2');

	if (gl) {
		const debugInfo = gl.getExtension('WEBGL_debug_renderer_info');
		if (debugInfo) {
			fp['webGl:vendor'] = gl.getParameter(debugInfo.UNMASKED_VENDOR_WEBGL);
			fp['webGl:renderer'] = gl.getParameter(debugInfo.UNMASKED_RENDERER_WEBGL);
		}
		fp['webGl:contextAttributes'] = gl.getContextAttributes();
		fp['webGl:supportedExtensions'] = gl.getSupportedExtensions();
	}

	fp['webGl2Enabled'] = !!gl2;
	if (gl2) {
		fp['webGl2:contextAttributes'] = gl2.getContextAttributes();
		fp['webGl2:supportedExtensions'] = gl2.getSupportedExtensions();
	}

	// Audio Context
	try {
		const audioCtx = new (window.AudioContext || window.webkitAudioContext)();
		fp['AudioContext:sampleRate'] = audioCtx.sampleRate;
		fp['AudioContext:maxChannelCount'] = audioCtx.destination.maxChannelCount;
		fp['AudioContext:baseLatency'] = audioCtx.baseLatency;
		fp['AudioContext:outputLatency'] = audioCtx.outputLatency;
		audioCtx.close();
	} catch (e) {}

	// Network Information
	if (navigator.connection) {
		fp['connection.effectiveType'] = navigator.connection.effectiveType;
		fp['connection.downlink'] = navigator.connection.downlink;
		fp['connection.rtt'] = navigator.connection.rtt;
		fp['connection.saveData'] = navigator.connection.saveData;
	}

	// Battery
	try {
		const battery = await navigator.getBattery();
		fp['battery:charging'] = battery.charging;
		fp['battery:chargingTime'] = battery.chargingTime;
		fp['battery:dischargingTime'] = battery.dischargingTime === Infinity ? null : battery.dischargingTime;
		fp['battery:level'] = battery.level;
	} catch (e) {}

	// Media Devices
	try {
		const devices = await navigator.mediaDevices.enumerateDevices();
		let micros = 0, speakers = 0, webcams = 0;
		devices.forEach(d => {
			if (d.kind === 'audioinput') micros++;
			if (d.kind === 'audiooutput') speakers++;
			if (d.kind === 'videoinput') webcams++;
		});
		fp['mediaDevices:enabled'] = true;
		fp['mediaDevices:micros'] = micros;
		fp['mediaDevices:speakers'] = speakers;
		fp['mediaDevices:webcams'] = webcams;
	} catch (e) {
		fp['mediaDevices:enabled'] = false;
	}

	// Permissions API
	if (navigator.permissions) {
		const permissionNames = ['notifications', 'geolocation', 'microphone', 'camera'];
		for (const name of permissionNames) {
			try {
				const result = await navigator.permissions.query({ name });
				fp['permissions:' + name] = result.state;
			} catch (e) {}
		}
	}

	return fp;
})()
`

	result, err := p.Evaluate(script)
	if err != nil {
		return nil, wrapError("collect_fingerprint", err)
	}

	fp, ok := result.(map[string]interface{})
	if !ok {
		return nil, wrapError("collect_fingerprint", fmt.Errorf("unexpected result type: %T", result))
	}

	return fp, nil
}

// PrintVerificationReport prints a formatted verification report
func (r *FingerprintVerificationResult) PrintReport() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("           FINGERPRINT VERIFICATION REPORT")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("\n  Total Checks: %d\n", r.TotalChecks)
	fmt.Printf("  ✅ Passed:    %d\n", r.Passed)
	fmt.Printf("  ❌ Failed:    %d\n", r.Failed)
	fmt.Printf("  ⚠️  Warnings:  %d\n", r.Warnings)

	// Print by category
	fmt.Println("\n" + strings.Repeat("-", 60))
	fmt.Println("  BY CATEGORY")
	fmt.Println(strings.Repeat("-", 60))
	for cat, sum := range r.ByCategory {
		status := "✅"
		if sum.Failed > 0 {
			status = "❌"
		} else if sum.Warning > 0 {
			status = "⚠️"
		}
		fmt.Printf("  %s %-30s Pass: %d, Fail: %d, Warn: %d\n",
			status, cat, sum.Passed, sum.Failed, sum.Warning)
	}

	// Print failed checks
	if r.Failed > 0 {
		fmt.Println("\n" + strings.Repeat("-", 60))
		fmt.Println("  FAILED CHECKS")
		fmt.Println(strings.Repeat("-", 60))
		for _, d := range r.Details {
			if d.Status == "fail" {
				fmt.Printf("\n  ❌ %s\n", d.Property)
				fmt.Printf("     Expected: %v\n", formatValueShort(d.Expected))
				fmt.Printf("     Actual:   %v\n", formatValueShort(d.Actual))
			}
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
}

// IsFullyVerified returns true if all checks passed
func (r *FingerprintVerificationResult) IsFullyVerified() bool {
	return r.Failed == 0
}

// categorizeProperty returns the category for a fingerprint property
func categorizeProperty(key string) string {
	switch {
	case strings.HasPrefix(key, "navigator.userAgentData"):
		return "User Agent Data"
	case strings.HasPrefix(key, "navigator"):
		return "Navigator"
	case strings.HasPrefix(key, "screen"):
		return "Screen"
	case strings.HasPrefix(key, "window"):
		return "Window"
	case strings.HasPrefix(key, "document"):
		return "Document"
	case strings.HasPrefix(key, "webGl2"):
		return "WebGL 2.0"
	case strings.HasPrefix(key, "webGl"):
		return "WebGL"
	case strings.HasPrefix(key, "AudioContext"), strings.HasPrefix(key, "audio"):
		return "Audio"
	case strings.HasPrefix(key, "canvas"):
		return "Canvas"
	case strings.HasPrefix(key, "connection"):
		return "Network"
	case strings.HasPrefix(key, "battery"):
		return "Battery"
	case strings.HasPrefix(key, "mediaDevices"):
		return "Media Devices"
	case strings.HasPrefix(key, "geolocation"):
		return "Geolocation"
	case strings.HasPrefix(key, "permissions"):
		return "Permissions"
	case strings.HasPrefix(key, "fonts"):
		return "Fonts"
	case strings.HasPrefix(key, "voices"):
		return "Speech Synthesis"
	case strings.HasPrefix(key, "headers"):
		return "HTTP Headers"
	case strings.HasPrefix(key, "locale"), key == "timezone":
		return "Locale & Timezone"
	default:
		return "Other"
	}
}

// compareValues compares expected and actual values with type flexibility
func compareValues(expected, actual interface{}) bool {
	if expected == nil && actual == nil {
		return true
	}
	if expected == nil || actual == nil {
		return false
	}

	// Direct equality
	if reflect.DeepEqual(expected, actual) {
		return true
	}

	// Handle numeric type differences (json numbers can be float64)
	expectedNum, expectedIsNum := toFloat64(expected)
	actualNum, actualIsNum := toFloat64(actual)
	if expectedIsNum && actualIsNum {
		return expectedNum == actualNum
	}

	// Handle string comparison
	expectedStr := fmt.Sprintf("%v", expected)
	actualStr := fmt.Sprintf("%v", actual)
	return expectedStr == actualStr
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	}
	return 0, false
}

func formatValueShort(v interface{}) string {
	if v == nil {
		return "null"
	}

	switch val := v.(type) {
	case string:
		if len(val) > 80 {
			return val[:80] + "..."
		}
		return val
	case []interface{}:
		if len(val) > 3 {
			return fmt.Sprintf("[%d items]", len(val))
		}
		data, _ := json.Marshal(val)
		return string(data)
	case map[string]interface{}:
		return fmt.Sprintf("{%d keys}", len(val))
	default:
		return fmt.Sprintf("%v", v)
	}
}
