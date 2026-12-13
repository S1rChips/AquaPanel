package xray

import (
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
	xrayInstallScript = "https://github.com/XTLS/Xray-install/raw/main/install-release.sh"
	xrayBinaryPath    = "/usr/local/bin/xray"
	xrayAssetDir      = "/usr/local/share/xray"
)

// IsInstalled returns true if the xray binary is on disk and executable.
func IsInstalled(path string) bool {
	if path == "" {
		path = xrayBinaryPath
	}
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return true
	}
	if _, err := exec.LookPath("xray"); err == nil {
		return true
	}
	return false
}

// Version returns the xray version string, or empty if unavailable.
func Version(path string) string {
	if path == "" {
		path = xrayBinaryPath
	}
	if _, err := os.Stat(path); err != nil {
		if p, e := exec.LookPath("xray"); e == nil {
			path = p
		} else {
			return ""
		}
	}
	out, err := exec.Command(path, "version").CombinedOutput()
	if err != nil {
		return ""
	}
	// first non-empty line, e.g. "Xray 1.8.23 (Xray, Penetrates Everything.) ..."
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// Install downloads and runs the official Xray install script.
// Returns the binary path and any error.
func Install() (string, error) {
	// Try official install script (requires root + curl + bash)
	if _, err := exec.LookPath("bash"); err != nil {
		return "", fmt.Errorf("bash not found: %w", err)
	}
	curl, err := exec.LookPath("curl")
	if err != nil {
		// fall back to wget
		wget, e := exec.LookPath("wget")
		if e != nil {
			return "", fmt.Errorf("neither curl nor wget available")
		}
		// download script then run
		scriptPath := "/tmp/xray-install.sh"
		if err := runCmd(wget, "-qO", scriptPath, xrayInstallScript); err != nil {
			return "", fmt.Errorf("wget install script: %w", err)
		}
		if err := runCmd("bash", scriptPath, "install"); err != nil {
			return "", fmt.Errorf("install script: %w", err)
		}
	} else {
		// pipe curl | bash
		cmd := exec.Command("bash", "-c", curl+" -fsSL "+xrayInstallScript+" | bash -s -- install")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("install script: %w", err)
		}
	}
	if !IsInstalled(xrayBinaryPath) {
		return "", fmt.Errorf("install completed but binary not found at %s", xrayBinaryPath)
	}
	// ensure asset dir exists
	_ = os.MkdirAll(xrayAssetDir, 0o755)
	return xrayBinaryPath, nil
}

// EnsureInstalled checks if xray is installed; if not, installs it.
// Returns the binary path and any error.
func EnsureInstalled(preferredPath string) (string, error) {
	if IsInstalled(preferredPath) {
		if preferredPath != "" {
			return preferredPath, nil
		}
		return xrayBinaryPath, nil
	}
	return Install()
}

// DownloadGeoFiles downloads geoip.dat and geosite.dat to the asset dir.
func DownloadGeoFiles(assetDir string) error {
	if assetDir == "" {
		assetDir = xrayAssetDir
	}
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		return err
	}
	files := []struct{ name, url string }{
		{"geoip.dat", "https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat"},
		{"geosite.dat", "https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat"},
	}
	for _, f := range files {
		dest := filepath.Join(assetDir, f.name)
		if _, err := os.Stat(dest); err == nil {
			continue // already present
		}
		resp, err := http.Get(f.url)
		if err != nil {
			return fmt.Errorf("download %s: %w", f.name, err)
		}
		defer resp.Body.Close()
		out, err := os.Create(dest)
		if err != nil {
			resp.Body.Close()
			return err
		}
		_, err = io.Copy(out, resp.Body)
		out.Close()
		if err != nil {
			return fmt.Errorf("write %s: %w", f.name, err)
		}
	}
	return nil
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ArchString returns the current GOARCH-like arch string.
func ArchString() string {
	return runtime.GOARCH
}
