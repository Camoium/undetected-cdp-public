package installer

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// DefaultDownloadURL is the default URL for the Camoium browser .deb package
	DefaultDownloadURL = "https://github.com/Camoium/undetected-cdp-public/releases/download/1.0.0.1/camoium-browser_143.0.7499.169_amd64.deb"

	// SystemInstallDir is the system-wide install location
	SystemInstallDir = "/opt/camoium"

	// UserInstallDir is the per-user install location (relative to home)
	UserInstallDir = ".local/share/camoium"
)

// Result contains information about the installation
type Result struct {
	Path      string `json:"path"`
	Installed bool   `json:"installed"`
	Message   string `json:"message"`
}

// ProgressFunc is called during installation with stage, percent (0-100), and detail message
type ProgressFunc func(stage string, percent int, detail string)

// Install downloads and installs the Camoium browser.
// If force is true, any existing installation is removed first.
// downloadURL can be empty to use the default.
// onProgress can be nil if progress reporting is not needed.
func Install(force bool, downloadURL string, onProgress ProgressFunc) (*Result, error) {
	if downloadURL == "" {
		downloadURL = DefaultDownloadURL
	}
	if onProgress == nil {
		onProgress = func(string, int, string) {}
	}

	installDir := getInstallDir()
	chromePath := filepath.Join(installDir, "chrome")

	// Check existing installation
	if _, err := os.Stat(chromePath); err == nil {
		if !force {
			return &Result{
				Path:      chromePath,
				Installed: false,
				Message:   "Browser already installed. Use force=true to reinstall.",
			}, nil
		}
		onProgress("removing", 0, "Removing existing installation...")
		if err := os.RemoveAll(installDir); err != nil {
			return nil, fmt.Errorf("failed to remove existing installation: %w", err)
		}
	}

	// Create install directory
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create install directory %s: %w", installDir, err)
	}

	// Download the .deb package to a temp file
	onProgress("downloading", 0, "Starting download...")
	tmpFile, err := os.CreateTemp("", "camoium-browser-*.deb")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	resp, err := http.Get(downloadURL)
	if err != nil {
		tmpFile.Close()
		return nil, fmt.Errorf("failed to download browser: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		tmpFile.Close()
		return nil, fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	totalSize := resp.ContentLength
	written, err := copyWithProgress(tmpFile, resp.Body, totalSize, func(downloaded int64) {
		if totalSize > 0 {
			pct := int(downloaded * 100 / totalSize)
			mb := float64(downloaded) / 1024 / 1024
			totalMB := float64(totalSize) / 1024 / 1024
			onProgress("downloading", pct, fmt.Sprintf("Downloading... %.1f / %.1f MB", mb, totalMB))
		} else {
			mb := float64(downloaded) / 1024 / 1024
			onProgress("downloading", 50, fmt.Sprintf("Downloading... %.1f MB", mb))
		}
	})
	tmpFile.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to save download: %w", err)
	}
	_ = written

	onProgress("downloading", 100, "Download complete")

	// Extract the .deb package
	onProgress("extracting", 0, "Extracting browser package...")
	if err := extractDeb(tmpPath, installDir); err != nil {
		return nil, fmt.Errorf("failed to extract browser: %w", err)
	}
	onProgress("extracting", 50, "Organizing files...")

	// Verify the chrome binary exists
	if _, err := os.Stat(chromePath); os.IsNotExist(err) {
		if err := flattenInstall(installDir); err != nil {
			return nil, fmt.Errorf("chrome binary not found after extraction: %w", err)
		}
	}

	// Make chrome executable
	if err := os.Chmod(chromePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to make chrome executable: %w", err)
	}

	onProgress("complete", 100, "Browser installed successfully")

	return &Result{
		Path:      chromePath,
		Installed: true,
		Message:   "Browser installed successfully",
	}, nil
}

// Status checks if the browser is installed and returns info
func Status() *Result {
	installDir := getInstallDir()
	chromePath := filepath.Join(installDir, "chrome")

	if _, err := os.Stat(chromePath); err == nil {
		return &Result{
			Path:      chromePath,
			Installed: true,
			Message:   "Browser is installed",
		}
	}

	return &Result{
		Path:      chromePath,
		Installed: false,
		Message:   "Browser is not installed",
	}
}

// copyWithProgress copies from src to dst, calling onProgress periodically
func copyWithProgress(dst io.Writer, src io.Reader, totalSize int64, onProgress func(downloaded int64)) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	lastReport := int64(0)

	for {
		nr, readErr := src.Read(buf)
		if nr > 0 {
			nw, writeErr := dst.Write(buf[0:nr])
			if nw < 0 || nr < nw {
				nw = 0
				if writeErr == nil {
					writeErr = fmt.Errorf("invalid write result")
				}
			}
			written += int64(nw)
			if writeErr != nil {
				return written, writeErr
			}
			if nr != nw {
				return written, io.ErrShortWrite
			}
			// Report every ~500KB
			if written-lastReport > 512*1024 {
				onProgress(written)
				lastReport = written
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				onProgress(written) // final report
				break
			}
			return written, readErr
		}
	}

	return written, nil
}

// getInstallDir returns the appropriate install directory.
func getInstallDir() string {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		homeDir, _ := os.UserHomeDir()
		return filepath.Join(homeDir, UserInstallDir)
	}

	// Try system-wide directory first
	if err := os.MkdirAll(SystemInstallDir, 0755); err == nil {
		testFile := filepath.Join(SystemInstallDir, ".write-test")
		if f, err := os.Create(testFile); err == nil {
			f.Close()
			os.Remove(testFile)
			return SystemInstallDir
		}
	}

	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, UserInstallDir)
}

// extractDeb extracts a .deb file to the target directory.
func extractDeb(debPath, targetDir string) error {
	if dpkg, err := exec.LookPath("dpkg-deb"); err == nil {
		cmd := exec.Command(dpkg, "-x", debPath, targetDir)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("dpkg-deb failed: %s: %w", string(out), err)
		}
		return nil
	}

	if ar, err := exec.LookPath("ar"); err == nil {
		return extractDebWithAr(ar, debPath, targetDir)
	}

	return extractDebManual(debPath, targetDir)
}

func extractDebWithAr(arPath, debPath, targetDir string) error {
	tmpDir, err := os.MkdirTemp("", "deb-extract-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	cmd := exec.Command(arPath, "x", debPath)
	cmd.Dir = tmpDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ar extraction failed: %s: %w", string(out), err)
	}

	return extractDataTar(tmpDir, targetDir)
}

func extractDebManual(debPath, targetDir string) error {
	f, err := os.Open(debPath)
	if err != nil {
		return err
	}
	defer f.Close()

	magic := make([]byte, 8)
	if _, err := io.ReadFull(f, magic); err != nil {
		return fmt.Errorf("not a valid ar archive: %w", err)
	}
	if string(magic) != "!<arch>\n" {
		return fmt.Errorf("not a valid ar archive: bad magic %q", string(magic))
	}

	tmpDir, err := os.MkdirTemp("", "deb-extract-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	for {
		header := make([]byte, 60)
		_, err := io.ReadFull(f, header)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read ar header: %w", err)
		}

		name := strings.TrimRight(string(header[0:16]), " /")
		sizeStr := strings.TrimSpace(string(header[48:58]))
		var size int64
		fmt.Sscanf(sizeStr, "%d", &size)

		if strings.HasPrefix(name, "data.tar") {
			memberPath := filepath.Join(tmpDir, name)
			outFile, err := os.Create(memberPath)
			if err != nil {
				return err
			}
			if _, err := io.CopyN(outFile, f, size); err != nil {
				outFile.Close()
				return err
			}
			outFile.Close()
			return extractDataTar(tmpDir, targetDir)
		}

		skip := size
		if size%2 != 0 {
			skip++
		}
		if _, err := io.CopyN(io.Discard, f, skip); err != nil {
			return err
		}
	}

	return fmt.Errorf("data.tar.* not found in .deb archive")
}

func extractDataTar(dir, targetDir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, "data.tar") {
			continue
		}

		dataPath := filepath.Join(dir, name)
		switch {
		case strings.HasSuffix(name, ".gz"):
			return extractTarGz(dataPath, targetDir)
		case strings.HasSuffix(name, ".xz"):
			return extractWithCmd("xz", dataPath, targetDir)
		case strings.HasSuffix(name, ".zst"):
			return extractWithCmd("zstd", dataPath, targetDir)
		case name == "data.tar":
			return extractTarFile(dataPath, targetDir)
		}
	}

	return fmt.Errorf("no data.tar.* found in extracted .deb")
}

func extractTarGz(path, targetDir string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	return extractTar(gz, targetDir)
}

func extractTarFile(path, targetDir string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return extractTar(f, targetDir)
}

func extractWithCmd(decompressor, path, targetDir string) error {
	var cmd *exec.Cmd
	switch decompressor {
	case "xz":
		cmd = exec.Command("tar", "xJf", path, "-C", targetDir)
	case "zstd":
		cmd = exec.Command("tar", "--zstd", "-xf", path, "-C", targetDir)
	default:
		return fmt.Errorf("unsupported decompressor: %s", decompressor)
	}

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s extraction failed: %s: %w", decompressor, string(out), err)
	}
	return nil
}

func extractTar(r io.Reader, targetDir string) error {
	tr := tar.NewReader(r)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar read error: %w", err)
		}

		cleanName := filepath.Clean(hdr.Name)
		cleanName = strings.TrimPrefix(cleanName, "./")
		cleanName = strings.TrimPrefix(cleanName, "/")

		if cleanName == "" || cleanName == "." {
			continue
		}

		outPath := filepath.Join(targetDir, cleanName)

		if !strings.HasPrefix(outPath, filepath.Clean(targetDir)+string(os.PathSeparator)) && outPath != filepath.Clean(targetDir) {
			continue
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(outPath, os.FileMode(hdr.Mode)|0755); err != nil {
				return err
			}

		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
				return err
			}
			outFile, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return err
			}
			outFile.Close()

		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
				return err
			}
			os.Remove(outPath)
			if err := os.Symlink(hdr.Linkname, outPath); err != nil {
				return err
			}

		case tar.TypeLink:
			linkTarget := filepath.Join(targetDir, strings.TrimPrefix(filepath.Clean(hdr.Linkname), "/"))
			if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
				return err
			}
			os.Remove(outPath)
			if err := os.Link(linkTarget, outPath); err != nil {
				if copyErr := copyFile(linkTarget, outPath); copyErr != nil {
					return fmt.Errorf("link failed: %v, copy fallback failed: %w", err, copyErr)
				}
			}
		}
	}

	return nil
}

func flattenInstall(installDir string) error {
	searchDirs := []string{
		filepath.Join(installDir, "opt", "camoium"),
		filepath.Join(installDir, "opt", "camoium-browser"),
		filepath.Join(installDir, "usr", "lib", "camoium"),
		filepath.Join(installDir, "usr", "lib", "camoium-browser"),
	}

	for _, dir := range searchDirs {
		chromePath := filepath.Join(dir, "chrome")
		if _, err := os.Stat(chromePath); err == nil {
			return moveContents(dir, installDir)
		}
		chromePath = filepath.Join(dir, "camoium-browser")
		if _, err := os.Stat(chromePath); err == nil {
			os.Rename(chromePath, filepath.Join(dir, "chrome"))
			return moveContents(dir, installDir)
		}
	}

	var foundDir string
	filepath.Walk(installDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.Name() == "chrome" && !info.IsDir() {
			foundDir = filepath.Dir(path)
			return filepath.SkipAll
		}
		return nil
	})

	if foundDir != "" && foundDir != installDir {
		return moveContents(foundDir, installDir)
	}

	return fmt.Errorf("chrome binary not found in extracted files")
}

func moveContents(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if srcPath == dstPath {
			continue
		}

		os.RemoveAll(dstPath)

		if err := os.Rename(srcPath, dstPath); err != nil {
			if entry.IsDir() {
				if err := copyDir(srcPath, dstPath); err != nil {
					return err
				}
			} else {
				if err := copyFile(srcPath, dstPath); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}
