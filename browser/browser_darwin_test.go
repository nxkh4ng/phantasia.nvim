//go:build darwin

package browser

import (
	"slices"
	"testing"
)

func TestCommandArgs(t *testing.T) {
	t.Parallel()

	const url = "http://127.0.0.1:43210/"
	cmd := command(url)

	want := []string{"open", url}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("Args = %q, want %q", cmd.Args, want)
	}
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setsid {
		t.Fatalf("SysProcAttr = %+v, want Setsid true", cmd.SysProcAttr)
	}
}
