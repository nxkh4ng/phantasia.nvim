package main

import (
	"errors"
	"io"
	"log/slog"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"phantasia.nvim/renderer"
	"phantasia.nvim/web"
)

func TestRun(t *testing.T) {
	t.Parallel()

	largeText := strings.Repeat("a", 70*1024)
	darkTheme := &web.Theme{
		Background: "dark",
		FG:         "#c6ba9f",
		BG:         "",
		Groups: map[string]string{
			"h1": "#e77e80",
			"h2": "",
		},
	}
	lightTheme := &web.Theme{
		Background: "light",
		FG:         "#000000",
		BG:         "#ffffff",
		Groups:     map[string]string{"h1": "#aa0000"},
	}

	tests := []struct {
		name      string
		input     string
		wantHas   bool
		wantState web.Message
	}{
		{
			name:      "single message",
			input:     `{"event":"cursor","buf":1,"row":12,"winline":9}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "cursor", Buf: 1, Row: 12, Winline: 9},
		},
		{
			name: "three messages",
			input: `{"event":"cursor","buf":1,"row":1,"winline":1}` + "\n" +
				`{"event":"cursor","buf":1,"row":2,"winline":2}` + "\n" +
				`{"event":"cursor","buf":1,"row":3,"winline":3}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "cursor", Buf: 1, Row: 3, Winline: 3},
		},
		{
			name:      "garbage before a good message",
			input:     "not json\n" + `{"event":"cursor","buf":2,"row":7,"winline":1}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "cursor", Buf: 2, Row: 7, Winline: 1},
		},
		{
			name:      "garbage after a good message keeps previous state",
			input:     `{"event":"cursor","buf":2,"row":7,"winline":1}` + "\n" + "not json\n",
			wantHas:   true,
			wantState: web.Message{Event: "cursor", Buf: 2, Row: 7, Winline: 1},
		},
		{
			name:      "missing fields decode to zero values",
			input:     `{"event":"cursor"}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "cursor"},
		},
		{
			name:      "empty input",
			input:     "",
			wantHas:   false,
			wantState: web.Message{},
		},
		{
			name:      "truncated message is a clean exit",
			input:     `{"event":"cursor","buf":1,"row":5`,
			wantHas:   false,
			wantState: web.Message{},
		},
		{
			name:    "text message with newline",
			input:   `{"event":"content","buf":1,"content":"a\nb"}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event:   "content",
				Buf:     1,
				Content: "<p data-line=\"1\">a\nb</p>\n",
			},
		},
		{
			name:      "empty text field",
			input:     `{"event":"content","buf":1,"content":""}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "content", Buf: 1},
		},
		{
			name: "large text line followed by cursor",
			input: `{"event":"content","buf":1,"content":"` + largeText + `"}` + "\n" +
				`{"event":"cursor","buf":1,"row":3,"winline":2}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event: "cursor",
				Buf:   1, Row: 3, Winline: 2,
				Content: "<p data-line=\"1\">" + largeText + "</p>\n",
			},
		},
		{
			name:    "content message carries path",
			input:   `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event:   "content",
				Buf:     1,
				Path:    "/home/me/project/docs/guide.md",
				Content: "<p data-line=\"1\">a</p>\n",
			},
		},
		{
			name: "cursor keeps path from content",
			input: `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n" +
				`{"event":"cursor","buf":1,"row":2,"winline":1}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event: "cursor", Buf: 1, Row: 2, Winline: 1,
				Path:    "/home/me/project/docs/guide.md",
				Content: "<p data-line=\"1\">a</p>\n",
			},
		},
		{
			name: "empty path clears previous path",
			input: `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n" +
				`{"event":"content","buf":1,"path":"","content":"b"}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event:   "content",
				Buf:     1,
				Path:    "",
				Content: "<p data-line=\"1\">b</p>\n",
			},
		},
		{
			name:      "theme message alone",
			input:     `{"event":"theme","theme":{"background":"dark","fg":"#c6ba9f","bg":null,"groups":{"h1":"#e77e80","h2":null}}}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "theme", Theme: darkTheme},
		},
		{
			name: "content then theme keeps content and path",
			input: `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n" +
				`{"event":"theme","theme":{"background":"light","fg":"#000000","bg":"#ffffff","groups":{"h1":"#aa0000"}}}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event:   "theme",
				Buf:     1,
				Path:    "/home/me/project/docs/guide.md",
				Content: "<p data-line=\"1\">a</p>\n",
				Theme:   lightTheme,
			},
		},
		{
			name: "theme then content keeps theme",
			input: `{"event":"theme","theme":{"background":"dark","fg":"#c6ba9f","bg":null,"groups":{"h1":"#e77e80","h2":null}}}` + "\n" +
				`{"event":"content","buf":1,"content":"a"}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event:   "content",
				Buf:     1,
				Content: "<p data-line=\"1\">a</p>\n",
				Theme:   darkTheme,
			},
		},
		{
			name: "cursor after theme keeps theme",
			input: `{"event":"theme","theme":{"background":"dark","fg":"#c6ba9f","bg":null,"groups":{"h1":"#e77e80","h2":null}}}` + "\n" +
				`{"event":"cursor","buf":1,"row":2,"winline":1}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event:   "cursor",
				Buf:     1,
				Row:     2,
				Winline: 1,
				Theme:   darkTheme,
			},
		},
		{
			name: "second theme replaces first",
			input: `{"event":"theme","theme":{"background":"dark","fg":"#c6ba9f","bg":null,"groups":{"h1":"#e77e80","h2":null}}}` + "\n" +
				`{"event":"theme","theme":{"background":"light","fg":"#000000","bg":"#ffffff","groups":{"h1":"#aa0000"}}}` + "\n",
			wantHas:   true,
			wantState: web.Message{Event: "theme", Theme: lightTheme},
		},
		{
			name:    "theme message decodes selection colors",
			input:   `{"event":"theme","theme":{"background":"dark","fg":"#c6ba9f","bg":"#1d2225","selection_fg":"#000000","selection_bg":"#4c3743","groups":{"h1":"#e77e80"}}}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event: "theme",
				Theme: &web.Theme{
					Background:  "dark",
					FG:          "#c6ba9f",
					BG:          "#1d2225",
					SelectionFG: "#000000",
					SelectionBG: "#4c3743",
					Groups:      map[string]string{"h1": "#e77e80"},
				},
			},
		},
		{
			name:    "theme message decodes null selection fg",
			input:   `{"event":"theme","theme":{"background":"dark","fg":"#c6ba9f","bg":"#1d2225","selection_fg":null,"selection_bg":"#4c3743","groups":{"h1":"#e77e80"}}}` + "\n",
			wantHas: true,
			wantState: web.Message{
				Event: "theme",
				Theme: &web.Theme{
					Background:  "dark",
					FG:          "#c6ba9f",
					BG:          "#1d2225",
					SelectionBG: "#4c3743",
					Groups:      map[string]string{"h1": "#e77e80"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := web.NewHub()
			a := renderer.NewAssets()
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))

			if err := run(strings.NewReader(tt.input), h, a, logger); err != nil {
				t.Fatalf("run() error = %v, want nil", err)
			}

			got, ok, _ := h.Subscribe()
			if ok != tt.wantHas {
				t.Fatalf("has state = %v, want %v", ok, tt.wantHas)
			}
			if !reflect.DeepEqual(got, tt.wantState) {
				t.Fatalf("state = %+v, want %+v", got, tt.wantState)
			}
		})
	}
}

func TestRunUpdatesAssets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantDir string
		wantOK  bool
	}{
		{
			name:    "content sets dir from path",
			input:   `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n",
			wantDir: "/home/me/project/docs",
			wantOK:  true,
		},
		{
			name: "empty path clears dir",
			input: `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n" +
				`{"event":"content","buf":1,"path":"","content":"b"}` + "\n",
			wantOK: false,
		},
		{
			name: "cursor leaves dir untouched",
			input: `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n" +
				`{"event":"cursor","buf":1,"row":2,"winline":1}` + "\n",
			wantDir: "/home/me/project/docs",
			wantOK:  true,
		},
		{
			name:   "cursor alone does not set dir",
			input:  `{"event":"cursor","buf":1,"row":2,"winline":1}` + "\n",
			wantOK: false,
		},
		{
			name:   "unknown event with path does not set dir",
			input:  `{"event":"other","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n",
			wantOK: false,
		},
		{
			name:   "theme event with path does not set dir",
			input:  `{"event":"theme","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := web.NewHub()
			a := renderer.NewAssets()
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))

			if err := run(strings.NewReader(tt.input), h, a, logger); err != nil {
				t.Fatalf("run() error = %v, want nil", err)
			}

			got, ok := a.Get(1)
			if got != tt.wantDir || ok != tt.wantOK {
				t.Fatalf("assets.get(1) = %q, %v; want %q, %v", got, ok, tt.wantDir, tt.wantOK)
			}
		})
	}
}

func TestCLI(t *testing.T) {
	t.Parallel()

	bin := buildPhantasia(t)

	t.Run("help lists port flag", func(t *testing.T) {
		out, err := exec.Command(bin, "-h").CombinedOutput()
		if err != nil {
			t.Fatalf("help exit error = %v; output:\n%s", err, out)
		}
		for _, want := range []string{"-port", "port to listen on"} {
			if !strings.Contains(string(out), want) {
				t.Fatalf("help output missing %q:\n%s", want, out)
			}
		}
	})

	tests := []struct {
		name string
		port string
	}{
		{name: "negative port", port: "-1"},
		{name: "port above 65535", port: "65536"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := exec.Command(bin, "-port="+tt.port).CombinedOutput()

			exitErr, ok := errors.AsType[*exec.ExitError](err)
			if !ok {
				t.Fatalf("err = %v, want *exec.ExitError; output:\n%s", err, out)
			}
			if got := exitErr.ExitCode(); got != 1 {
				t.Fatalf("exit code = %d, want 1; output:\n%s", got, out)
			}
			wantAddr := "127.0.0.1:" + tt.port
			for _, want := range []string{"listen failed", wantAddr} {
				if !strings.Contains(string(out), want) {
					t.Fatalf("output missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func buildPhantasia(t *testing.T) string {
	t.Helper()

	name := "phantasia"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", bin, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}
