package cdp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/uzzalhcse/undetected-cdp/fingerprint"
	"github.com/uzzalhcse/undetected-cdp/internal/launcher"
	"github.com/uzzalhcse/undetected-cdp/internal/protocol"
)

type Browser struct {
	chrome      *launcher.Chrome
	conn        *protocol.Conn
	ctx         context.Context
	cancel      context.CancelFunc
	pages       []*Page
	mu          sync.Mutex
	proxyAuth   *Proxy
	timezone    string
	geolocation *GeoConfig
}

type LaunchOptions struct {
	Headless       bool
	UserDataDir    string
	ExecutablePath string
	Args           []string
	Timeout        time.Duration
	Proxy          *Proxy
	Fingerprint    *FingerprintConfig
}

type Proxy struct {
	Server   string
	Username string
	Password string
}

// FingerprintConfig provides a simplified interface for fingerprint generation.
// Most values are automatically generated based on OS and Seed for realistic profiles.
type FingerprintConfig struct {
	// OS target: "windows", "macos", or "linux" (auto-detected if empty)
	OS string

	// Seed for deterministic fingerprint generation. All noise values, screen
	// resolutions, hardware specs are derived from this single seed.
	// Use 0 for random. Same seed = same fingerprint every time.
	Seed int64

	// Locale for browser language (e.g., "en-US"). Default: "en-US"
	Locale string

	// Timezone for browser (e.g., "America/New_York"). Default: "America/New_York"
	Timezone string

	// Geolocation coordinates for spoofing (optional)
	Geolocation *GeoConfig

	// WebRTC IP spoofing
	WebRTCLocalIP  string // Spoofed local IP (e.g., "192.168.1.100")
	WebRTCPublicIP string // Spoofed public IP - set to proxy/VPN exit IP
	DisableWebRTC  bool   // Completely disable WebRTC

	// Permissions override (e.g., {"notifications": "granted"})
	Permissions map[string]string

	// Custom voices (optional - OS-appropriate defaults used if empty)
	Voices []VoiceConfig

	// ShowCursor enables a visual cursor highlighter overlay for debugging/testing.
	// The highlighter is rendered in the browser UI layer and is undetectable by web content.
	ShowCursor bool
}

// GeoConfig holds geolocation spoofing coordinates
type GeoConfig struct {
	Latitude  float64
	Longitude float64
	Accuracy  float64 // Accuracy in meters (default: 10)
}

// VoiceConfig represents a speech synthesis voice for spoofing
type VoiceConfig struct {
	Lang           string // e.g. "en-US"
	Name           string // e.g. "Google US English"
	VoiceURI       string // e.g. "Google US English"
	IsDefault      bool   // Whether this is the default voice
	IsLocalService bool   // Whether this is a local (not network) voice
}

type Option func(*LaunchOptions)

func WithHeadless(headless bool) Option {
	return func(o *LaunchOptions) {
		o.Headless = headless
	}
}

func WithUserDataDir(dir string) Option {
	return func(o *LaunchOptions) {
		o.UserDataDir = dir
	}
}

func WithArgs(args ...string) Option {
	return func(o *LaunchOptions) {
		o.Args = append(o.Args, args...)
	}
}

func WithTimeout(d time.Duration) Option {
	return func(o *LaunchOptions) {
		o.Timeout = d
	}
}

func WithProxy(proxy Proxy) Option {
	return func(o *LaunchOptions) {
		o.Proxy = &proxy
	}
}

func WithExecutablePath(path string) Option {
	return func(o *LaunchOptions) {
		o.ExecutablePath = path
	}
}

func WithFingerprint(fp FingerprintConfig) Option {
	return func(o *LaunchOptions) {
		o.Fingerprint = &fp
	}
}

func Launch(opts ...Option) (*Browser, error) {
	cfg := &LaunchOptions{
		Headless: false,
		Timeout:  30 * time.Second,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	ctx, cancel := context.WithCancel(context.Background())

	var proxy *launcher.Proxy
	if cfg.Proxy != nil {
		proxy = &launcher.Proxy{
			Server:   cfg.Proxy.Server,
			Username: cfg.Proxy.Username,
			Password: cfg.Proxy.Password,
		}
	}

	// Auto-generate deterministic profile directory when:
	// - UserDataDir is not specified
	// - Fingerprint config is provided with a Seed
	// This ensures consistent browser state (cookies, localStorage) per identity
	if cfg.UserDataDir == "" && cfg.Fingerprint != nil && cfg.Fingerprint.Seed != 0 {
		proxyServer := ""
		if cfg.Proxy != nil {
			proxyServer = cfg.Proxy.Server
		}
		targetOS := cfg.Fingerprint.OS
		if targetOS == "" {
			targetOS = "auto"
		}
		profileDir, err := GenerateProfileDir(proxyServer, targetOS, cfg.Fingerprint.Seed)
		if err != nil {
			cancel()
			return nil, wrapError("profile_dir", err)
		}
		cfg.UserDataDir = profileDir
		fmt.Printf("[undetected-cdp] Using persistent profile: %s\n", profileDir)
	}

	var fpEnvVars map[string]string
	if cfg.Fingerprint != nil {
		fpConfig := fingerprint.Config{
			OS:             cfg.Fingerprint.OS,
			Seed:           cfg.Fingerprint.Seed,
			Locale:         cfg.Fingerprint.Locale,
			Timezone:       cfg.Fingerprint.Timezone,
			WebRTCLocalIP:  cfg.Fingerprint.WebRTCLocalIP,
			WebRTCPublicIP: cfg.Fingerprint.WebRTCPublicIP,
			DisableWebRTC:  cfg.Fingerprint.DisableWebRTC,
			Permissions:    cfg.Fingerprint.Permissions,
			ShowCursor:     cfg.Fingerprint.ShowCursor,
		}
		// Map geolocation if provided
		if cfg.Fingerprint.Geolocation != nil {
			fpConfig.Geolocation = &fingerprint.Geolocation{
				Latitude:  cfg.Fingerprint.Geolocation.Latitude,
				Longitude: cfg.Fingerprint.Geolocation.Longitude,
				Accuracy:  cfg.Fingerprint.Geolocation.Accuracy,
			}
		}
		// Map voices if provided
		if len(cfg.Fingerprint.Voices) > 0 {
			fpConfig.Voices = make([]fingerprint.Voice, len(cfg.Fingerprint.Voices))
			for i, v := range cfg.Fingerprint.Voices {
				fpConfig.Voices[i] = fingerprint.Voice{
					Lang:           v.Lang,
					Name:           v.Name,
					VoiceURI:       v.VoiceURI,
					IsDefault:      v.IsDefault,
					IsLocalService: v.IsLocalService,
				}
			}
		}
		fp, err := fingerprint.Generate(fpConfig)
		if err != nil {
			cancel()
			return nil, wrapError("fingerprint", err)
		}
		fpJSON, err := fingerprint.ToJSON(fp)
		if err != nil {
			cancel()
			return nil, wrapError("fingerprint", err)
		}

		// save fp data to json file (non-critical, log warning on failure)
		fileName := fmt.Sprintf("fingerprint_%s.json", cfg.Fingerprint.OS)
		if err = saveToFile(fp, fileName); err != nil {
			log.Printf("Warning: failed to save fingerprint to %s: %v", fileName, err)
		} else {
			fmt.Printf("Fingerprint data saved to %s\n", fileName)
		}

		fpEnvVars = fingerprint.ChunkConfig(fpJSON, 32000)

		// Extract and set actual window size from fingerprint config
		// This ensures the actual Chrome window matches the spoofed dimensions
		if width, height := extractWindowSize(fp); width > 0 && height > 0 {
			cfg.Args = append(cfg.Args, fmt.Sprintf("--window-size=%d,%d", width, height))
		}
	}

	// Determine target OS for fontconfig selection
	var targetOS string
	if cfg.Fingerprint != nil && cfg.Fingerprint.OS != "" {
		targetOS = cfg.Fingerprint.OS
	}

	// Determine WebRTC IP handling policy
	// Priority: DisableWebRTC > WebRTCLocalIP spoofing > default (no policy override)
	var webrtcIPPolicy string
	if cfg.Fingerprint != nil {
		if cfg.Fingerprint.DisableWebRTC {
			// Disable WebRTC completely - prevents IP leaks via ICE candidates
			webrtcIPPolicy = "disable_non_proxied_udp"
		} else if cfg.Fingerprint.WebRTCLocalIP != "" {
			// Enable WebRTC with IP spoofing
			webrtcIPPolicy = "default_public_and_private_interfaces"
		}
	}

	chrome, err := launcher.Launch(ctx, launcher.Options{
		Headless:           cfg.Headless,
		UserDataDir:        cfg.UserDataDir,
		ExecutablePath:     cfg.ExecutablePath,
		Args:               cfg.Args,
		Proxy:              proxy,
		FingerprintEnvVars: fpEnvVars,
		TargetOS:           targetOS,
		WebRTCIPPolicy:     webrtcIPPolicy,
	})
	if err != nil {
		cancel()
		return nil, wrapError("launch", err)
	}

	conn, err := protocol.Dial(chrome.WebSocketURL())
	if err != nil {
		chrome.Close()
		cancel()
		return nil, wrapError("connect", err)
	}

	b := &Browser{
		chrome: chrome,
		conn:   conn,
		ctx:    ctx,
		cancel: cancel,
	}

	// Store timezone and geolocation for CDP emulation
	if cfg.Fingerprint != nil {
		if cfg.Fingerprint.Timezone != "" {
			b.timezone = cfg.Fingerprint.Timezone
		}
		if cfg.Fingerprint.Geolocation != nil {
			b.geolocation = cfg.Fingerprint.Geolocation
		}
	}

	if cfg.Proxy != nil && cfg.Proxy.Username != "" {
		b.proxyAuth = cfg.Proxy
	}

	return b, nil
}

func (b *Browser) NewPage() (*Page, error) {
	result, err := b.conn.Call("Target.createTarget", map[string]interface{}{
		"url": "about:blank",
	})
	if err != nil {
		return nil, wrapError("new_page", err)
	}

	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := json.Unmarshal(result, &target); err != nil {
		return nil, wrapError("new_page", err)
	}

	page, err := b.attachToTarget(target.TargetID)
	if err != nil {
		// Clean up the created target on attach failure
		b.conn.Call("Target.closeTarget", map[string]interface{}{
			"targetId": target.TargetID,
		})
		return nil, err
	}

	b.mu.Lock()
	b.pages = append(b.pages, page)
	b.mu.Unlock()

	return page, nil
}

func (b *Browser) attachToTarget(targetID string) (*Page, error) {
	result, err := b.conn.Call("Target.attachToTarget", map[string]interface{}{
		"targetId": targetID,
		"flatten":  true,
	})
	if err != nil {
		return nil, wrapError("attach", err)
	}

	var session struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(result, &session); err != nil {
		return nil, wrapError("attach", err)
	}

	page := &Page{
		browser:   b,
		targetID:  targetID,
		sessionID: session.SessionID,
		timeout:   30 * time.Second,
	}

	if err := page.enable(); err != nil {
		// Detach target on enable failure
		b.conn.Call("Target.detachFromTarget", map[string]interface{}{
			"sessionId": session.SessionID,
		})
		return nil, err
	}

	if b.proxyAuth != nil {
		if err := page.setupProxyAuth(b.proxyAuth.Username, b.proxyAuth.Password); err != nil {
			// Detach target on proxy auth setup failure
			b.conn.Call("Target.detachFromTarget", map[string]interface{}{
				"sessionId": session.SessionID,
			})
			return nil, err
		}
	}

	return page, nil
}

func (b *Browser) Close() error {
	b.mu.Lock()
	pages := b.pages
	b.pages = nil
	b.mu.Unlock()

	for _, p := range pages {
		p.Close()
	}

	if b.conn != nil {
		b.conn.Call("Browser.close", nil)
		b.conn.Close()
	}

	b.cancel()

	if b.chrome != nil {
		b.chrome.Close()
	}

	return nil
}

func (b *Browser) Context() context.Context {
	return b.ctx
}

// extractWindowSize extracts window dimensions from fingerprint config.
// Priority: window.outerWidth/Height -> window.innerWidth/Height+100 -> screen dimensions
func extractWindowSize(fp map[string]interface{}) (width, height int) {
	// Try outerWidth/outerHeight first (actual browser window size)
	if w, ok := getIntFromFP(fp, "window.outerWidth"); ok {
		if h, ok := getIntFromFP(fp, "window.outerHeight"); ok {
			return w, h
		}
	}

	// Fallback to innerWidth/innerHeight (add offset for browser chrome)
	if w, ok := getIntFromFP(fp, "window.innerWidth"); ok {
		if h, ok := getIntFromFP(fp, "window.innerHeight"); ok {
			return w, h + 100
		}
	}

	// Last fallback: screen dimensions
	if w, ok := getIntFromFP(fp, "screen.width"); ok {
		if h, ok := getIntFromFP(fp, "screen.height"); ok {
			return w, h
		}
	}

	return 0, 0
}

func getIntFromFP(fp map[string]interface{}, key string) (int, bool) {
	val, ok := fp[key]
	if !ok {
		return 0, false
	}
	switch v := val.(type) {
	case int:
		return v, true
	case float64:
		return int(v), true
	case int64:
		return int(v), true
	}
	return 0, false
}

// GenerateProfileID creates a deterministic profile ID from configuration.
// This ID can be used as a storage key for browser state (cookies, localStorage).
// Same inputs always produce the same ID.
func GenerateProfileID(proxyServer, targetOS string, seed int64) string {
	identity := fmt.Sprintf("%s|%s|%d", proxyServer, targetOS, seed)
	hash := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(hash[:8]) // 16 hex chars
}

// GenerateProfileDir creates a deterministic profile directory path based on
// proxy server, OS, and seed. This ensures the same configuration always uses
// the same browser profile, which is more realistic and helps avoid detection.
//
// The path format is: ~/.undetected-cdp/profiles/{hash}
// where hash is derived from: proxy_server + os + seed
//
// This approach provides:
// - Consistent browser state (cookies, localStorage, history) per identity
// - Realistic behavior matching real users who don't use random profiles
// - Better anti-detection since fingerprint matches persistent browser state
func GenerateProfileDir(proxyServer, targetOS string, seed int64) (string, error) {
	// Build identity string from configuration
	identity := fmt.Sprintf("%s|%s|%d", proxyServer, targetOS, seed)

	// Create a short hash for the directory name
	hash := sha256.Sum256([]byte(identity))
	hashStr := hex.EncodeToString(hash[:8]) // Use first 8 bytes (16 hex chars)

	// Get home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	// Create profile directory path
	profileDir := filepath.Join(homeDir, ".undetected-cdp", "profiles", hashStr)

	// Ensure directory exists
	if err := os.MkdirAll(profileDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create profile directory: %w", err)
	}

	return profileDir, nil
}
