//go:build linux

package browser

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const rundll32Args = "url.dll,FileProtocolHandler"

func command(url string) *exec.Cmd {
	cmd := exec.Command("xdg-open", url)
	if isWSL() {
		if exe := windowRundl32(); exe != "" {
			cmd = exec.Command(exe, rundll32Args, url)
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

func isWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}

	version, err := os.ReadFile("/proc/version")
	return err == nil && bytes.Contains(bytes.ToLower(version), []byte("microsoft"))
}

func windowRundl32() string {
	if path, err := exec.LookPath("rundll32.exe"); err == nil {
		return path
	}

	matches, _ := filepath.Glob("/mnt/*/Windows/System32/rundll32.exe")
	if len(matches) > 0 {
		return matches[0]
	}

	return ""
}
