package main

import (
	"io"
	"log/slog"
	"strings"
	"testing"
)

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

			h := newHub()
			a := newAsset()
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))

			if err := run(strings.NewReader(tt.input), h, a, logger); err != nil {
				t.Fatalf("run() error = %v, want nil", err)
			}

			got, ok := a.get(1)
			if got != tt.wantDir || ok != tt.wantOK {
				t.Fatalf("assets.get(1) = %q, %v; want %q, %v", got, ok, tt.wantDir, tt.wantOK)
			}
		})
	}
}
