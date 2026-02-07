package fingerprint

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/big"
	"runtime"
)

// Config holds the minimal fingerprint configuration.
// Most values are auto-generated based on OS and Seed for realistic, consistent fingerprints.
type Config struct {
	// OS target: "windows", "macos", or "linux" (auto-detected if empty)
	OS string

	// Seed for deterministic fingerprint generation. All noise values and random
	// selections are derived from this single seed. Use 0 for random.
	// The same seed produces the same fingerprint every time.
	Seed int64

	// Locale for browser language (e.g., "en-US", "de-DE"). Default: "en-US"
	Locale string

	// Timezone for browser (e.g., "America/New_York"). Default: "America/New_York"
	Timezone string

	// Geolocation coordinates for spoofing (optional)
	Geolocation *Geolocation

	// WebRTC IP spoofing
	WebRTCLocalIP  string // Spoofed local IP (e.g., "192.168.1.100")
	WebRTCPublicIP string // Spoofed public IP - set to proxy/VPN exit IP
	DisableWebRTC  bool   // Completely disable WebRTC

	// Permissions override (e.g., {"notifications": "granted"})
	Permissions map[string]string

	// Custom voices (optional - OS-appropriate defaults used if empty)
	Voices []Voice

	// ShowCursor enables a visual cursor highlighter overlay for debugging/testing.
	// The highlighter is rendered in the browser UI layer and is undetectable by web content.
	ShowCursor bool
}

// Geolocation holds GPS coordinates for spoofing
type Geolocation struct {
	Latitude  float64
	Longitude float64
	Accuracy  float64 // Accuracy in meters (default: 10)
}

// Voice represents a speech synthesis voice
type Voice struct {
	Lang           string `json:"lang"`
	Name           string `json:"name"`
	VoiceURI       string `json:"voiceUri"`
	IsDefault      bool   `json:"isDefault"`
	IsLocalService bool   `json:"isLocalService"`
}

// Screen holds display dimensions
type Screen struct {
	Width  int
	Height int
}

// seededRand provides deterministic random number generation from a seed
type seededRand struct {
	seed  int64
	state uint64
}

func newSeededRand(seed int64) *seededRand {
	if seed == 0 {
		// Generate random seed
		n, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
		seed = n.Int64()
	}
	return &seededRand{seed: seed, state: uint64(seed)}
}

// next returns next pseudo-random number using xorshift64
func (r *seededRand) next() uint64 {
	r.state ^= r.state << 13
	r.state ^= r.state >> 7
	r.state ^= r.state << 17
	return r.state
}

func (r *seededRand) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next() % uint64(n))
}

func (r *seededRand) int64n(n int64) int64 {
	if n <= 0 {
		return 0
	}
	return int64(r.next() % uint64(n))
}

func (r *seededRand) float64() float64 {
	return float64(r.next()) / float64(1<<63)
}

// deriveSeed creates a sub-seed for a specific purpose
func (r *seededRand) deriveSeed(purpose string) int {
	h := fnv.New64a()
	h.Write([]byte(purpose))
	h.Write([]byte(fmt.Sprintf("%d", r.seed)))
	return int(h.Sum64() & 0x7FFFFFFF) // Positive int32
}

// Generate creates a complete fingerprint from minimal configuration.
// Uses the Seed to deterministically generate all values.
func Generate(cfg Config) (map[string]interface{}, error) {
	fp := make(map[string]interface{})

	// Set defaults
	if cfg.OS == "" {
		cfg.OS = detectOS()
	}
	if cfg.Locale == "" {
		cfg.Locale = "en-US"
	}
	if cfg.Timezone == "" {
		cfg.Timezone = "America/New_York"
	}

	// Create seeded random generator
	rng := newSeededRand(cfg.Seed)

	// Store the master seed for reference
	fp["fingerprint:seed"] = rng.seed

	// Generate profile based on OS and seed
	profile := generateProfile(cfg.OS, rng)

	// Generate all fingerprint components
	generateNavigator(fp, cfg, profile)
	generateScreen(fp, cfg, profile, rng)
	generateHeaders(fp, cfg, profile)
	generateTimezoneLocale(fp, cfg)
	generateCanvas(fp, rng)
	generateAudio(fp, cfg)
	generateConnection(fp, rng)
	generateBattery(fp, cfg, rng)
	generateMediaDevices(fp, cfg, rng)
	generateFonts(fp, cfg, rng)
	generateGeolocation(fp)
	generatePermissions(fp, cfg)
	generateVoices(fp, cfg)
	generateRectsNoise(fp, rng)
	generateWebRTC(fp, cfg)

	// Add cursor highlighter setting
	if cfg.ShowCursor {
		fp["showCursor"] = true
	}

	if err := generateWebGL(fp, cfg, rng); err != nil {
		return nil, err
	}

	return fp, nil
}

// deviceProfile holds auto-generated hardware specs
type deviceProfile struct {
	screen              Screen
	deviceMemory        int
	hardwareConcurrency int
	userAgent           string
	osVersion           string
}

// generateProfile creates a realistic device profile based on OS and seed
func generateProfile(os string, rng *seededRand) deviceProfile {
	// Common screen resolutions weighted by popularity
	type screenRes struct {
		w, h   int
		weight int
	}

	var screens []screenRes
	var memoryOptions []int
	var cpuOptions []int
	var defaultOSVersion string

	switch os {
	case "windows":
		screens = []screenRes{
			{1920, 1080, 45}, // Most common
			{2560, 1440, 20},
			{1366, 768, 15},
			{1536, 864, 8},
			{1280, 720, 5},
			{3840, 2160, 4}, // 4K
			{1680, 1050, 3},
		}
		// Realistic memory distribution (Chrome caps at 8, but reports actual buckets)
		// Values: 2, 4, 8 with realistic weights
		memoryOptions = []int{4, 4, 8, 8, 8, 2} // ~50% 8GB, ~33% 4GB, ~17% 2GB
		// Realistic CPU cores: 4-16 covers 99% of users
		cpuOptions = []int{4, 4, 6, 8, 8, 8, 12, 16} // Weighted toward 4-8 cores
		defaultOSVersion = "11"

	case "macos":
		screens = []screenRes{
			{1920, 1080, 25},
			{2560, 1440, 30}, // Retina scaled
			{1440, 900, 20},  // MacBook Air
			{2880, 1800, 15}, // MacBook Pro
			{1680, 1050, 10},
		}
		// Mac users typically have more RAM
		memoryOptions = []int{8, 8, 8, 16, 16} // Macs usually 8-16GB
		// Apple Silicon: 8-12 cores typical, Intel Macs: 4-8
		cpuOptions = []int{4, 6, 8, 8, 8, 10, 10, 12}
		defaultOSVersion = "14"

	default: // linux
		screens = []screenRes{
			{1920, 1080, 50},
			{2560, 1440, 20},
			{1366, 768, 15},
			{3840, 2160, 10},
			{1280, 1024, 5},
		}
		// Linux users vary widely
		memoryOptions = []int{4, 8, 8, 8, 16, 2} // Mix of setups
		cpuOptions = []int{4, 4, 6, 8, 8, 12, 16}
		defaultOSVersion = "6.5"
	}

	// Select screen based on weighted random
	totalWeight := 0
	for _, s := range screens {
		totalWeight += s.weight
	}
	pick := rng.intn(totalWeight)
	cumulative := 0
	var selectedScreen Screen
	for _, s := range screens {
		cumulative += s.weight
		if pick < cumulative {
			selectedScreen = Screen{Width: s.w, Height: s.h}
			break
		}
	}
	if selectedScreen.Width == 0 {
		selectedScreen = Screen{Width: 1920, Height: 1080}
	}

	// Select memory and CPU (correlated - more memory often means more cores)
	memIdx := rng.intn(len(memoryOptions))
	memory := memoryOptions[memIdx]
	// CPU selection: use separate random but keep some correlation
	// Higher memory index tends toward higher CPU counts
	cpuBaseIdx := memIdx % len(cpuOptions)
	cpuVariation := rng.intn(3) - 1 // -1, 0, or 1
	cpuIdx := cpuBaseIdx + cpuVariation
	if cpuIdx < 0 {
		cpuIdx = 0
	}
	if cpuIdx >= len(cpuOptions) {
		cpuIdx = len(cpuOptions) - 1
	}
	cpu := cpuOptions[cpuIdx]

	// Build user agent using version constants
	osInfo := GetOSVersionInfo(os, defaultOSVersion)
	var ua string
	switch os {
	case "windows":
		ua = fmt.Sprintf("Mozilla/5.0 (%s; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) %s Safari/537.36", osInfo.UAFragment, UserAgentChrome)
	case "macos":
		ua = fmt.Sprintf("Mozilla/5.0 (Macintosh; Intel %s) AppleWebKit/537.36 (KHTML, like Gecko) %s Safari/537.36", osInfo.UAFragment, UserAgentChrome)
	default:
		ua = fmt.Sprintf("Mozilla/5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) %s Safari/537.36", osInfo.UAFragment, UserAgentChrome)
	}

	return deviceProfile{
		screen:              selectedScreen,
		deviceMemory:        memory,
		hardwareConcurrency: cpu,
		userAgent:           ua,
		osVersion:           defaultOSVersion,
	}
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

// randInt generates a cryptographically random int in [min, max)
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
