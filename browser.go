package cdp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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

type FingerprintConfig struct {
	OS                  string // windows, macos, linux
	OSVersion           string // e.g. "10", "11" for Windows; "14", "15" for macOS; "6.5" for Linux
	Locale              string
	Timezone            string
	ScreenWidth         int
	ScreenHeight        int
	DeviceMemory        int
	HardwareConcurrency int
	UserAgent           string
	WebGLVendor         string
	WebGLRenderer       string
	CanvasNoise         bool              // Enable canvas fingerprint noise
	CanvasNoiseSeed     int               // Seed for canvas noise (0 = random)
	FontNoiseSeed       int               // Seed for font noise (0 = random)
	Permissions         map[string]string // Permission states, e.g. {"notifications": "granted"}
	Geolocation         *GeoConfig        // Geolocation coordinates for spoofing
	Voices              []VoiceConfig     // Speech synthesis voices to spoof

	// New fingerprint protection features
	RectsNoise     bool   // Enable getClientRects/getBoundingClientRect noise
	RectsNoiseSeed int    // Seed for rects noise (0 = use CanvasNoiseSeed or random)
	WebRTCLocalIP  string // Spoofed local IP for WebRTC ICE candidates (e.g. "192.168.1.100")
	WebRTCPublicIP string // Spoofed public IP for WebRTC STUN candidates (e.g. "1.2.3.4")
	DisableWebRTC  bool   // Completely disable WebRTC to prevent IP leaks
	TextMetrics    bool   // Enable text metrics noise (uses canvas seed)
	PerformanceAPI bool   // Enable performance API timing offset (uses canvas seed)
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

	var fpEnvVars map[string]string
	if cfg.Fingerprint != nil {
		fpConfig := fingerprint.Config{
			OS:                  cfg.Fingerprint.OS,
			OSVersion:           cfg.Fingerprint.OSVersion,
			Locale:              cfg.Fingerprint.Locale,
			Timezone:            cfg.Fingerprint.Timezone,
			Screen:              fingerprint.Screen{Width: cfg.Fingerprint.ScreenWidth, Height: cfg.Fingerprint.ScreenHeight},
			DeviceMemory:        cfg.Fingerprint.DeviceMemory,
			HardwareConcurrency: cfg.Fingerprint.HardwareConcurrency,
			UserAgent:           cfg.Fingerprint.UserAgent,
			WebGLVendor:         cfg.Fingerprint.WebGLVendor,
			WebGLRenderer:       cfg.Fingerprint.WebGLRenderer,
			CanvasNoise:         cfg.Fingerprint.CanvasNoise,
			CanvasNoiseSeed:     cfg.Fingerprint.CanvasNoiseSeed,
			FontNoiseSeed:       cfg.Fingerprint.FontNoiseSeed,
			Permissions:         cfg.Fingerprint.Permissions,
			// New fingerprint protection features
			RectsNoise:     cfg.Fingerprint.RectsNoise,
			RectsNoiseSeed: cfg.Fingerprint.RectsNoiseSeed,
			WebRTCLocalIP:  cfg.Fingerprint.WebRTCLocalIP,
			WebRTCPublicIP: cfg.Fingerprint.WebRTCPublicIP,
			DisableWebRTC:  cfg.Fingerprint.DisableWebRTC,
			TextMetrics:    cfg.Fingerprint.TextMetrics,
			PerformanceAPI: cfg.Fingerprint.PerformanceAPI,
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

		// save fp data to json file
		fileName := fmt.Sprintf("fingerprint_%s.json", cfg.Fingerprint.OS)
		err = saveToFile(fp, fileName)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Fingerprint data saved to %s\n", fileName)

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
		return nil, err
	}

	if b.proxyAuth != nil {
		if err := page.setupProxyAuth(b.proxyAuth.Username, b.proxyAuth.Password); err != nil {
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
