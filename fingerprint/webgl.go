package fingerprint

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed webgl_data.db
var embeddedDB embed.FS

var webglDB *sql.DB
var tempDBPath string

func init() {
	rand.Seed(time.Now().UnixNano())
}

func getWebGLDB() (*sql.DB, error) {
	if webglDB != nil {
		return webglDB, nil
	}

	data, err := embeddedDB.ReadFile("webgl_data.db")
	if err != nil {
		return nil, nil
	}

	tempDir := os.TempDir()
	tempDBPath = filepath.Join(tempDir, "cdp_webgl_data.db")

	if err := os.WriteFile(tempDBPath, data, 0644); err != nil {
		return nil, nil
	}

	db, err := sql.Open("sqlite", tempDBPath)
	if err != nil {
		return nil, nil
	}
	webglDB = db
	return db, nil
}

func generateWebGL(fp map[string]interface{}, cfg Config) error {
	db, err := getWebGLDB()
	if err != nil {
		return err
	}

	if db == nil {
		generateFallbackWebGL(fp, cfg)
		return nil
	}

	osCol := "lin"
	switch cfg.OS {
	case "windows":
		osCol = "win"
	case "macos":
		osCol = "mac"
	}

	var query string
	var rows *sql.Rows

	if cfg.WebGLVendor != "" && cfg.WebGLRenderer != "" {
		query = fmt.Sprintf("SELECT data FROM webgl_fingerprints WHERE vendor = ? AND renderer = ? AND %s > 0", osCol)
		rows, err = db.Query(query, cfg.WebGLVendor, cfg.WebGLRenderer)
	} else {
		query = fmt.Sprintf("SELECT data, %s FROM webgl_fingerprints WHERE %s > 0", osCol, osCol)
		rows, err = db.Query(query)
	}

	if err != nil {
		generateFallbackWebGL(fp, cfg)
		return nil
	}
	defer rows.Close()

	type webglEntry struct {
		data string
		prob float64
	}

	var entries []webglEntry
	var totalProb float64

	for rows.Next() {
		var e webglEntry
		if cfg.WebGLVendor != "" && cfg.WebGLRenderer != "" {
			if err := rows.Scan(&e.data); err != nil {
				continue
			}
			entries = append(entries, e)
			break
		} else {
			if err := rows.Scan(&e.data, &e.prob); err != nil {
				continue
			}
			entries = append(entries, e)
			totalProb += e.prob
		}
	}

	if len(entries) == 0 {
		generateFallbackWebGL(fp, cfg)
		return nil
	}

	var selectedData string
	if len(entries) == 1 {
		selectedData = entries[0].data
	} else {
		r := rand.Float64() * totalProb
		cumulative := 0.0
		for _, e := range entries {
			cumulative += e.prob
			if r <= cumulative {
				selectedData = e.data
				break
			}
		}
		if selectedData == "" {
			selectedData = entries[0].data
		}
	}

	var webglData map[string]interface{}
	if err := json.Unmarshal([]byte(selectedData), &webglData); err != nil {
		generateFallbackWebGL(fp, cfg)
		return nil
	}

	for k, v := range webglData {
		fp[k] = v
	}

	// Post-process GL_VERSION and SHADING_LANGUAGE_VERSION to match real Chrome format
	// Chrome returns: "WebGL 1.0 (OpenGL ES 2.0 Chromium)" not just "WebGL 1.0"
	fixWebGLVersionFormats(fp)

	return nil
}

func generateFallbackWebGL(fp map[string]interface{}, cfg Config) {
	fp["webGl:vendor"] = "Google Inc. (Intel)"
	fp["webGl:renderer"] = "ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11)"
	fp["webGl2Enabled"] = true

	fp["webGl:contextAttributes"] = map[string]interface{}{
		"alpha":                        true,
		"antialias":                    true,
		"depth":                        true,
		"failIfMajorPerformanceCaveat": false,
		"powerPreference":              "default",
		"premultipliedAlpha":           true,
		"preserveDrawingBuffer":        false,
		"stencil":                      false,
	}

	fp["webGl:supportedExtensions"] = []string{
		"ANGLE_instanced_arrays",
		"EXT_blend_minmax",
		"EXT_color_buffer_half_float",
		"EXT_float_blend",
		"EXT_frag_depth",
		"EXT_shader_texture_lod",
		"EXT_sRGB",
		"EXT_texture_compression_bptc",
		"EXT_texture_compression_rgtc",
		"EXT_texture_filter_anisotropic",
		"OES_element_index_uint",
		"OES_fbo_render_mipmap",
		"OES_standard_derivatives",
		"OES_texture_float",
		"OES_texture_float_linear",
		"OES_texture_half_float",
		"OES_texture_half_float_linear",
		"OES_vertex_array_object",
		"WEBGL_color_buffer_float",
		"WEBGL_compressed_texture_s3tc",
		"WEBGL_compressed_texture_s3tc_srgb",
		"WEBGL_debug_renderer_info",
		"WEBGL_debug_shaders",
		"WEBGL_depth_texture",
		"WEBGL_draw_buffers",
		"WEBGL_lose_context",
	}

	fp["webGl:parameters"] = map[string]interface{}{
		"3379":  16384,
		"3386":  []int{32767, 32767},
		"3410":  8,
		"3411":  8,
		"3412":  8,
		"3413":  8,
		"3414":  24,
		"3415":  0,
		"34921": 16,
		"34930": 16,
		"35660": 16,
		"35661": 32,
		"36347": 4095,
		"36348": 30,
		"36349": 1024,
		"37445": "Google Inc. (Intel)",
		"37446": "ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11)",
	}
}

// fixWebGLVersionFormats converts simplified GL_VERSION values to match real Chrome format.
// Chrome returns: "WebGL 1.0 (OpenGL ES 2.0 Chromium)" not just "WebGL 1.0"
// This prevents BrowserScan from detecting the format mismatch.
func fixWebGLVersionFormats(fp map[string]interface{}) {
	// Fix webGl:parameters
	if params, ok := fp["webGl:parameters"].(map[string]interface{}); ok {
		// GL_VERSION (7938): "WebGL 1.0" -> "WebGL 1.0 (OpenGL ES 2.0 Chromium)"
		if v, exists := params["7938"]; exists {
			if vs, ok := v.(string); ok && vs == "WebGL 1.0" {
				params["7938"] = "WebGL 1.0 (OpenGL ES 2.0 Chromium)"
			}
		}
		// SHADING_LANGUAGE_VERSION (35724): add suffix
		if v, exists := params["35724"]; exists {
			if vs, ok := v.(string); ok && vs == "WebGL GLSL ES 1.0" {
				params["35724"] = "WebGL GLSL ES 1.0 (OpenGL ES GLSL ES 1.0 Chromium)"
			}
		}
	}

	// Fix webGl2:parameters
	if params, ok := fp["webGl2:parameters"].(map[string]interface{}); ok {
		// WebGL2 GL_VERSION (7938): "WebGL 2.0" -> "WebGL 2.0 (OpenGL ES 3.0 Chromium)"
		if v, exists := params["7938"]; exists {
			if vs, ok := v.(string); ok && vs == "WebGL 2.0" {
				params["7938"] = "WebGL 2.0 (OpenGL ES 3.0 Chromium)"
			}
		}
		// SHADING_LANGUAGE_VERSION (35724): add suffix
		if v, exists := params["35724"]; exists {
			if vs, ok := v.(string); ok && vs == "WebGL GLSL ES 3.00" {
				params["35724"] = "WebGL GLSL ES 3.00 (OpenGL ES GLSL ES 3.0 Chromium)"
			}
		}
	}
}
