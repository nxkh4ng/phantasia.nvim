package main

import (
	"io"
	"log/slog"
	"strings"
	"testing"

	"phantasia.nvim/renderer"
	"phantasia.nvim/web"
)

func TestRun(t *testing.T) {
	t.Parallel()

	largeText := strings.Repeat("a", 70*1024)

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
			if got != tt.wantState {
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
