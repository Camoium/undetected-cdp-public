package launcher

import (
	"context"
	"encoding/json"
	"fmt"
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
}

type Options struct {
	Headless           bool
	UserDataDir        string
	ExecutablePath     string
	Args               []string
	Proxy              *Proxy
	FingerprintEnvVars map[string]string
}

type Proxy struct {
	Server   string
	Username string
	Password string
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
	}

	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", port),
		fmt.Sprintf("--user-data-dir=%s", c.userDataDir),
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-networking",
		"--disable-client-side-phishing-detection",
		"--disable-default-apps",
		"--disable-extensions",
		"--disable-hang-monitor",
		"--disable-popup-blocking",
		"--disable-prompt-on-repost",
		"--disable-sync",
		"--disable-translate",
		"--metrics-recording-only",
		"--safebrowsing-disable-auto-update",
	}

	if opts.Headless {
		args = append(args, "--headless=new")
	}

	if opts.Proxy != nil && opts.Proxy.Server != "" {
		args = append(args, fmt.Sprintf("--proxy-server=%s", opts.Proxy.Server))
	}

	args = append(args, opts.Args...)
	args = append(args, "about:blank")

	c.cmd = exec.Command(path, args...)
	c.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if len(opts.FingerprintEnvVars) > 0 {
		c.cmd.Env = os.Environ()
		for k, v := range opts.FingerprintEnvVars {
			c.cmd.Env = append(c.cmd.Env, k+"="+v)
		}
	}

	if err := c.cmd.Start(); err != nil {
		return nil, err
	}

	wsURL, err := c.waitForDevTools(ctx)
	if err != nil {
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
			filepath.Join(homeDir, ".local/share/camoium/ungoogled-chromium"),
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
