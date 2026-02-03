package fingerprint

// Browser version configuration
// Update these values when targeting a new Chrome version
const (
	// ChromeMajorVersion is the major version number (e.g., 131)
	ChromeMajorVersion = "143"

	// ChromeFullVersion is the complete version string (e.g., 131.0.6778.204)
	ChromeFullVersion = "143.0.7499.169 "

	// NotABrandVersion is the "Not_A Brand" version used in Client Hints
	NotABrandVersion = "99"

	// NotABrandFullVersion is the full "Not_A Brand" version
	NotABrandFullVersion = "99.0.0.0"
)

// Derived version strings (computed from constants above)
var (
	// UserAgentChrome is the Chrome portion for User-Agent strings
	UserAgentChrome = "Chrome/" + ChromeMajorVersion + ".0.0.0"

	// SecCHUA is the Sec-CH-UA header value
	SecCHUA = `"Chromium";v="` + ChromeMajorVersion + `", "Not_A Brand";v="` + NotABrandVersion + `"`

	// SecCHUAFullVersion is the Sec-CH-UA-Full-Version header
	SecCHUAFullVersion = `"` + ChromeFullVersion + `"`

	// SecCHUAFullVersionList is the Sec-CH-UA-Full-Version-List header
	SecCHUAFullVersionList = `"Chromium";v="` + ChromeFullVersion + `", "Not_A Brand";v="` + NotABrandFullVersion + `"`
)
