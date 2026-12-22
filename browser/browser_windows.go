//go:build windows

package browser

import (
	"os/exec"
	"syscall"
)

const rundll32Args = "url.dll,FileProtocolHandler"

func command(url string) *exec.Cmd {
	cmd := exec.Command("rundll32", rundll32Args, url)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd
}
