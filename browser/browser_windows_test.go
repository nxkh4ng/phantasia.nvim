//go:build windows

package browser

import (
	"slices"
	"syscall"
	"testing"
)

func TestCommandArgs(t *testing.T) {
	t.Parallel()

	const url = "http://127.0.0.1:43210/"
	cmd := command(url)

	want := []string{"rundll32", "url.dll,FileProtocolHandler", url}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("Args = %q, want %q", cmd.Args, want)
	}
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr = nil, want HideWindow and new process group")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("SysProcAttr.HideWindow = false, want true")
	}
	if flags := cmd.SysProcAttr.CreationFlags; flags&syscall.CREATE_NEW_PROCESS_GROUP == 0 {
		t.Fatalf("CreationFlags = %#x, want CREATE_NEW_PROCESS_GROUP", flags)
	}
}
