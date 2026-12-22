//go:build linux

package browser

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	testURL          = "http://127.0.0.1:43210/"
	wantRundll32Args = "url.dll,FileProtocolHandler"
)

func absTempDir(t *testing.T) string {
	t.Helper()

	dir, err := filepath.Abs(t.TempDir())
	if err != nil {
		t.Fatalf("abs temp dir: %v", err)
	}
	return dir
}

func writeExecutable(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatalf("chmod %s: %v", path, err)
	}
	return path
}

func TestCommandArgsAndSession(t *testing.T) {
	t.Parallel()

	cmd := command(testURL)

	if len(cmd.Args) < 2 || len(cmd.Args) > 3 {
		t.Fatalf("Args = %q, want 2 or 3 elements", cmd.Args)
	}
	if got := cmd.Args[len(cmd.Args)-1]; got != testURL {
		t.Fatalf("last arg = %q, want %q", got, testURL)
	}
	if len(cmd.Args) == 2 && cmd.Args[0] != "xdg-open" {
		t.Fatalf("Args[0] = %q, want xdg-open", cmd.Args[0])
	}
	if len(cmd.Args) == 3 && cmd.Args[1] != wantRundll32Args {
		t.Fatalf("Args[1] = %q, want %q", cmd.Args[1], wantRundll32Args)
	}
	if cmd.Args[0] == "" {
		t.Fatal("Args[0] is empty")
	}
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setsid {
		t.Fatalf("SysProcAttr = %+v, want Setsid true", cmd.SysProcAttr)
	}
}

func TestCommandWSLUsesRundll32(t *testing.T) {
	dir := absTempDir(t)
	exe := writeExecutable(t, dir, "rundll32.exe", "#!/bin/sh\nexit 0\n")
	t.Setenv("PATH", dir)
	t.Setenv("WSL_DISTRO_NAME", "test")

	cmd := command(testURL)

	wantArgs := []string{exe, wantRundll32Args, testURL}
	if !slices.Equal(cmd.Args, wantArgs) {
		t.Fatalf("Args = %q, want %q", cmd.Args, wantArgs)
	}
	if cmd.Path != exe {
		t.Fatalf("Path = %q, want %q", cmd.Path, exe)
	}
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setsid {
		t.Fatalf("SysProcAttr = %+v, want Setsid true", cmd.SysProcAttr)
	}
}

func TestIsWSLUsesEnv(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "test")

	if !isWSL() {
		t.Fatal("isWSL() = false, want true when WSL_DISTRO_NAME is set")
	}
}

func TestWindowRundl32FindsPathExecutable(t *testing.T) {
	dir := absTempDir(t)
	exe := writeExecutable(t, dir, "rundll32.exe", "#!/bin/sh\nexit 0\n")
	t.Setenv("PATH", dir)

	if got := windowRundl32(); got != exe {
		t.Fatalf("windowRundl32() = %q, want %q", got, exe)
	}
}

func TestOpenStartsLauncherWithURL(t *testing.T) {
	dir := absTempDir(t)
	out := filepath.Join(dir, "args.txt")
	script := "#!/bin/sh\n" + `printf '%s\n' "$@" > "$PHANTASIA_TEST_ARGS"` + "\n"
	writeExecutable(t, dir, "rundll32.exe", script)
	t.Setenv("PATH", dir)
	t.Setenv("WSL_DISTRO_NAME", "test")
	t.Setenv("PHANTASIA_TEST_ARGS", out)

	if err := Open(testURL); err != nil {
		t.Fatalf("Open() error = %v, want nil", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	var data []byte
	for {
		var err error
		data, err = os.ReadFile(out)
		if err == nil && len(data) > 0 && data[len(data)-1] == '\n' {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("launcher did not write args file in time: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	got := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	want := []string{wantRundll32Args, testURL}
	if !slices.Equal(got, want) {
		t.Fatalf("launcher args = %q, want %q", got, want)
	}
}

func TestOpenReturnsStartError(t *testing.T) {
	dir := absTempDir(t)
	content := "#!/nonexistent/phantasia-test-interpreter\n"
	writeExecutable(t, dir, "rundll32.exe", content)
	t.Setenv("PATH", dir)
	t.Setenv("WSL_DISTRO_NAME", "test")

	if err := Open(testURL); err == nil {
		t.Fatal("Open() error = nil, want non-nil for unexecutable launcher")
	}
}
