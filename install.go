package cdp

import (
	"github.com/uzzalhcse/undetected-cdp/internal/installer"
)

// InstallResult contains information about a browser installation
type InstallResult = installer.Result

// ProgressFunc is called during installation with stage, percent, and detail
type ProgressFunc = installer.ProgressFunc

// InstallBrowser downloads and installs the Camoium browser.
// If force is true, any existing installation is removed and reinstalled.
// downloadURL can be empty to use the default release URL.
// onProgress can be nil if progress reporting is not needed.
func InstallBrowser(force bool, downloadURL string, onProgress ProgressFunc) (*InstallResult, error) {
	return installer.Install(force, downloadURL, onProgress)
}

// BrowserStatus checks if the Camoium browser is installed
func BrowserStatus() *InstallResult {
	return installer.Status()
}
