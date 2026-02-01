package fingerprint

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"runtime"
)

type Config struct {
	OS                  string
	OSVersion           string // e.g. "10", "11" for Windows; "14", "15" for macOS; "6.5.0" for Linux
	Locale              string
	Timezone            string
	Screen              Screen
	DeviceMemory        int
	HardwareConcurrency int
	UserAgent           string
	WebGLVendor         string
	WebGLRenderer       string
	CanvasNoise         bool
	CanvasNoiseSeed     int
	FontNoiseSeed       int
	Permissions         map[string]string // e.g. {"notifications": "granted", "geolocation": "prompt"}
	Geolocation         *Geolocation      // Geolocation coordinates for spoofing
	Voices              []Voice           // Speech synthesis voices to spoof

	// New fingerprint protection features
	RectsNoise     bool   // Enable getClientRects/getBoundingClientRect noise
	RectsNoiseSeed int    // Seed for rects noise (0 = use CanvasNoiseSeed or random)
	WebRTCLocalIP  string // Spoofed local IP for WebRTC ICE candidates (e.g. "192.168.1.100")
	WebRTCPublicIP string // Spoofed public IP for WebRTC STUN candidates (e.g. "1.2.3.4")
	DisableWebRTC  bool   // Completely disable WebRTC to prevent IP leaks
	TextMetrics    bool   // Enable text metrics noise (uses canvas seed)
	PerformanceAPI bool   // Enable performance API timing offset (uses canvas seed)
}
type Geolocation struct {
	Latitude  float64
	Longitude float64
	Accuracy  float64 // Accuracy in meters (default: 10)
}

// Voice represents a speech synthesis voice for spoofing
type Voice struct {
	Lang           string `json:"lang"`
	Name           string `json:"name"`
	VoiceURI       string `json:"voiceUri"`
	IsDefault      bool   `json:"isDefault"`
	IsLocalService bool   `json:"isLocalService"`
}

type Screen struct {
	Width  int
	Height int
}

func Generate(cfg Config) (map[string]interface{}, error) {
	fp := make(map[string]interface{})

	if cfg.OS == "" {
		cfg.OS = detectOS()
	}
	if cfg.Locale == "" {
		cfg.Locale = "en-US"
	}
	if cfg.Timezone == "" {
		cfg.Timezone = "America/New_York"
	}
	if cfg.Screen.Width == 0 {
		cfg.Screen = Screen{Width: 1920, Height: 1080}
	}
	if cfg.DeviceMemory == 0 {
		cfg.DeviceMemory = 8
	}
	if cfg.HardwareConcurrency == 0 {
		cfg.HardwareConcurrency = 8
	}

	generateNavigator(fp, cfg)
	generateScreen(fp, cfg)
	generateHeaders(fp, cfg)
	generateTimezoneLocale(fp, cfg)
	generateCanvas(fp, cfg)
	generateAudio(fp, cfg)
	generateConnection(fp)
	generateBattery(fp)
	generateMediaDevices(fp, cfg)
	generateFonts(fp, cfg)
	generateGeolocation(fp)
	generatePermissions(fp, cfg)
	generateVoices(fp, cfg)
	generateRectsNoise(fp, cfg)
	generateWebRTC(fp, cfg)
	generateTextMetrics(fp, cfg)
	generatePerformanceAPI(fp, cfg)

	if err := generateWebGL(fp, cfg); err != nil {
		return nil, err
	}

	return fp, nil
}

func detectOS() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	default:
		return "linux"
	}
}

func randInt(min, max int) int {
	if max <= min {
		return min
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max-min)))
	return int(n.Int64()) + min
}

func ToJSON(fp map[string]interface{}) (string, error) {
	data, err := json.Marshal(fp)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ChunkConfig(config string, chunkSize int) map[string]string {
	chunks := make(map[string]string)
	for i := 0; i < len(config); i += chunkSize {
		end := i + chunkSize
		if end > len(config) {
			end = len(config)
		}
		key := fmt.Sprintf("CHROMIOX_PERSONA_%d", (i/chunkSize)+1)
		chunks[key] = config[i:end]
	}
	return chunks
}
