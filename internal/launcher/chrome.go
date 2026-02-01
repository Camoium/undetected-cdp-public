package launcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

type Chrome struct {
	cmd         *exec.Cmd
	userDataDir string
	tempDir     bool
	port        int
	wsURL       string
	stderr      *bytes.Buffer
}

type Options struct {
	Headless           bool
	UserDataDir        string
	ExecutablePath     string
	Args               []string
	Proxy              *Proxy
	FingerprintEnvVars map[string]string
	TargetOS           string // Target OS for fontconfig selection (linux, windows, macos)
	WebRTCIPPolicy     string // WebRTC IP handling policy (empty = disabled, or "default_public_and_private_interfaces")
}

type Proxy struct {
	Server   string
	Username string
	Password string
}

// FontConfigPaths holds the paths for fontconfig environment variables
type FontConfigPaths struct {
	ConfigPath string // FONTCONFIG_PATH - directory containing fonts.conf
	ConfigFile string // FONTCONFIG_FILE - full path to fonts.conf
	FontsDir   string // Directory containing font files
}

func Launch(ctx context.Context, opts Options) (*Chrome, error) {
	var path string
	var err error

	if opts.ExecutablePath != "" {
		path = opts.ExecutablePath
	} else {
		path, err = findChrome()
		if err != nil {
			return nil, err
		}
	}

	port, err := freePort()
	if err != nil {
		return nil, err
	}

	c := &Chrome{port: port}

	if opts.UserDataDir == "" {
		dir, err := os.MkdirTemp("", "cdp-profile-*")
		if err != nil {
			return nil, err
		}
		c.userDataDir = dir
		c.tempDir = true
	} else {
		c.userDataDir = opts.UserDataDir
		// Clean up stale Chrome lock files from previous crashed sessions
		cleanupStaleLockFiles(opts.UserDataDir)
	}

	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", port),
		fmt.Sprintf("--user-data-dir=%s", c.userDataDir),
	}

	if opts.Headless {
		args = append(args, "--headless=new")
	}

	if opts.Proxy != nil && opts.Proxy.Server != "" {
		args = append(args, fmt.Sprintf("--proxy-server=%s", opts.Proxy.Server))
	}

	// Add WebRTC IP handling policy flag if configured
	// This overrides the default disabled policy when WebRTC spoofing is configured
	if opts.WebRTCIPPolicy != "" {
		args = append(args, fmt.Sprintf("--force-webrtc-ip-handling-policy=%s", opts.WebRTCIPPolicy))
		fmt.Printf("[undetected-cdp] WebRTC enabled with policy: %s\n", opts.WebRTCIPPolicy)
	}

	args = append(args, opts.Args...)
	args = append(args, "about:blank")

	c.cmd = exec.Command(path, args...)
	c.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	// Capture stderr for debugging
	c.stderr = &bytes.Buffer{}
	c.cmd.Stderr = c.stderr

	// Always set environment variables
	c.cmd.Env = os.Environ()

	// Set fontconfig paths based on target OS if specified
	if opts.TargetOS != "" {
		fontconfigPaths := detectFontConfigPaths(path, opts.TargetOS)
		if fontconfigPaths != nil {
			fmt.Printf("[undetected-cdp] FontConfig detected for OS=%s:\n", opts.TargetOS)
			fmt.Printf("  FONTCONFIG_PATH=%s\n", fontconfigPaths.ConfigPath)
			fmt.Printf("  FONTCONFIG_FILE=%s\n", fontconfigPaths.ConfigFile)
			c.cmd.Env = append(c.cmd.Env, "FONTCONFIG_PATH="+fontconfigPaths.ConfigPath)
			c.cmd.Env = append(c.cmd.Env, "FONTCONFIG_FILE="+fontconfigPaths.ConfigFile)
		} else {
			fmt.Printf("[undetected-cdp] WARNING: FontConfig not found for OS=%s near %s\n", opts.TargetOS, path)
		}
	}

	// Add fingerprint environment variables
	if len(opts.FingerprintEnvVars) > 0 {
		fmt.Printf("[undetected-cdp] Setting %d fingerprint env vars\n", len(opts.FingerprintEnvVars))
		for k, v := range opts.FingerprintEnvVars {
			c.cmd.Env = append(c.cmd.Env, k+"="+v)
			// Debug: show first 100 chars of each chunk
			preview := v
			if len(preview) > 100 {
				preview = preview[:100] + "..."
			}
			fmt.Printf("[undetected-cdp] %s=%s\n", k, preview)
		}
	}

	if err := c.cmd.Start(); err != nil {
		return nil, err
	}

	wsURL, err := c.waitForDevTools(ctx)
	if err != nil {
		if c.stderr.Len() > 0 {
			log.Printf("Chrome stderr:\n%s", c.stderr.String())
		}
		c.Close()
		return nil, err
	}
	c.wsURL = wsURL

	return c, nil
}

func (c *Chrome) WebSocketURL() string {
	return c.wsURL
}

func (c *Chrome) Close() error {
	if c.cmd == nil || c.cmd.Process == nil {
		return nil
	}

	pid := c.cmd.Process.Pid

	syscall.Kill(-pid, syscall.SIGKILL)
	c.cmd.Wait()

	if c.tempDir && c.userDataDir != "" {
		os.RemoveAll(c.userDataDir)
	}

	return nil
}

func (c *Chrome) waitForDevTools(ctx context.Context) (string, error) {
	deadline := time.Now().Add(30 * time.Second)
	url := fmt.Sprintf("http://127.0.0.1:%d/json/version", c.port)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		resp, err := http.Get(url)
		if err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		var info struct {
			WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			resp.Body.Close()
			time.Sleep(100 * time.Millisecond)
			continue
		}
		resp.Body.Close()

		if info.WebSocketDebuggerURL != "" {
			return info.WebSocketDebuggerURL, nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return "", fmt.Errorf("timeout waiting for DevTools")
}

func findChrome() (string, error) {
	homeDir, _ := os.UserHomeDir()

	var candidates []string

	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			filepath.Join(homeDir, ".local/share/camoium/chrome"),
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	case "windows":
		for _, base := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("PROGRAMFILES"), os.Getenv("PROGRAMFILES(X86)")} {
			if base == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(base, "Camoium", "chrome.exe"),
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Chromium", "Application", "chrome.exe"),
			)
		}
	default:
		candidates = []string{
			filepath.Join(homeDir, ".local/share/camoium/chrome"),
			"/opt/camoium/chrome",
			"google-chrome",
			"google-chrome-stable",
			"chromium",
			"chromium-browser",
			"/usr/bin/google-chrome",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/snap/bin/chromium",
		}
	}

	for _, c := range candidates {
		if strings.Contains(c, string(os.PathSeparator)) {
			if _, err := os.Stat(c); err == nil {
				return c, nil
			}
		} else {
			if path, err := exec.LookPath(c); err == nil {
				return path, nil
			}
		}
	}

	return "", fmt.Errorf("chrome executable not found")
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// detectFontConfigPaths finds the fontconfig paths for the given target OS
// relative to the Chrome executable path.
// It looks for fontconfig/{targetOS}/fonts.conf (Chromiox build structure)
func detectFontConfigPaths(executablePath, targetOS string) *FontConfigPaths {
	if executablePath == "" || targetOS == "" {
		return nil
	}

	// Get the directory containing the Chrome executable
	exeDir := filepath.Dir(executablePath)

	// Check for fontconfig directory relative to executable
	// Chromiox uses: fontconfig/{linux,macos,windows}/fonts.conf
	configPaths := []string{
		filepath.Join(exeDir, "fontconfig", targetOS),
		filepath.Join(exeDir, "..", "fontconfig", targetOS),
		filepath.Join(exeDir, "..", "..", "fontconfig", targetOS),
		// Legacy bundle paths for compatibility
		filepath.Join(exeDir, "bundle", "fontconfigs", targetOS),
		filepath.Join(exeDir, "..", "bundle", "fontconfigs", targetOS),
	}

	for _, configPath := range configPaths {
		configFile := filepath.Join(configPath, "fonts.conf")
		if _, err := os.Stat(configFile); err == nil {
			// Also look for fonts directory
			fontsDir := filepath.Join(configPath, "fonts")
			return &FontConfigPaths{
				ConfigPath: configPath,
				ConfigFile: configFile,
				FontsDir:   fontsDir,
			}
		}
	}

	return nil
}

// cleanupStaleLockFiles removes Chrome's lock files from a user data directory.
// These files may be left behind if Chrome crashes or is killed without proper shutdown,
// preventing new instances from starting with the same profile.
func cleanupStaleLockFiles(userDataDir string) {
	lockFiles := []string{
		"SingletonLock",
		"SingletonSocket",
		"SingletonCookie",
	}
	for _, name := range lockFiles {
		path := filepath.Join(userDataDir, name)
		os.Remove(path) // ignore errors - file may not exist
	}
}
