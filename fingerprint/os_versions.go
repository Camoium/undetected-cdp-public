package fingerprint

// OSVersionInfo holds version-specific strings for fingerprint generation
type OSVersionInfo struct {
	Platform        string // navigator.platform
	UAFragment      string // User-Agent OS fragment (e.g. "Windows NT 10.0")
	PlatformVersion string // userAgentData.platformVersion
}

// Windows version mappings
// Windows NT version mapping: 10 -> "10.0", 11 -> "10.0" (both use NT 10.0)
// Platform version for Sec-CH-UA: Windows 10 -> "10.0.0", Windows 11 -> "15.0.0"
var windowsVersions = map[string]OSVersionInfo{
	"10": {
		Platform:        "Win32",
		UAFragment:      "Windows NT 10.0",
		PlatformVersion: "10.0.0",
	},
	"11": {
		Platform:        "Win32",
		UAFragment:      "Windows NT 10.0",
		PlatformVersion: "15.0.0",
	},
}

// macOS version mappings
// Version string is the marketing version (e.g., "14" for Sonoma, "15" for Sequoia)
var macosVersions = map[string]OSVersionInfo{
	"10.15": {
		Platform:        "MacIntel",
		UAFragment:      "Mac OS X 10_15_7",
		PlatformVersion: "10.15.7",
	},
	"11": {
		Platform:        "MacIntel",
		UAFragment:      "Mac OS X 11_0_0",
		PlatformVersion: "11.0.0",
	},
	"12": {
		Platform:        "MacIntel",
		UAFragment:      "Mac OS X 12_0_0",
		PlatformVersion: "12.0.0",
	},
	"13": {
		Platform:        "MacIntel",
		UAFragment:      "Mac OS X 13_0_0",
		PlatformVersion: "13.0.0",
	},
	"14": {
		Platform:        "MacIntel",
		UAFragment:      "Mac OS X 14_0_0",
		PlatformVersion: "14.0.0",
	},
	"15": {
		Platform:        "MacIntel",
		UAFragment:      "Mac OS X 15_0_0",
		PlatformVersion: "15.0.0",
	},
}

// Linux version mappings (kernel versions)
var linuxVersions = map[string]OSVersionInfo{
	"5.15": {
		Platform:        "Linux x86_64",
		UAFragment:      "X11; Linux x86_64",
		PlatformVersion: "5.15.0",
	},
	"6.1": {
		Platform:        "Linux x86_64",
		UAFragment:      "X11; Linux x86_64",
		PlatformVersion: "6.1.0",
	},
	"6.5": {
		Platform:        "Linux x86_64",
		UAFragment:      "X11; Linux x86_64",
		PlatformVersion: "6.5.0",
	},
	"6.8": {
		Platform:        "Linux x86_64",
		UAFragment:      "X11; Linux x86_64",
		PlatformVersion: "6.8.0",
	},
}

// GetOSVersionInfo returns version-specific info for the given OS and version.
// Falls back to default version if the specific version is not found.
func GetOSVersionInfo(os, version string) OSVersionInfo {
	switch os {
	case "windows":
		if info, ok := windowsVersions[version]; ok {
			return info
		}
		return windowsVersions["11"] // default to Windows 11

	case "macos":
		if info, ok := macosVersions[version]; ok {
			return info
		}
		return macosVersions["14"] // default to macOS 14 (Sonoma)

	default: // linux
		if info, ok := linuxVersions[version]; ok {
			return info
		}
		return linuxVersions["6.5"] // default to kernel 6.5
	}
}

// GetDefaultOSVersion returns the default version for a given OS
func GetDefaultOSVersion(os string) string {
	switch os {
	case "windows":
		return "11"
	case "macos":
		return "14"
	default:
		return "6.5"
	}
}
