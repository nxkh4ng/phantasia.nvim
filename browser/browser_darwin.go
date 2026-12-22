//go:build darwin

package browser

import (
	"os/exec"
	"syscall"
)

func command(url string) *exec.Cmd {
	cmd := exec.Command("open", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}
