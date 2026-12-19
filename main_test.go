package main

import (
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()

	largeText := strings.Repeat("a", 70*1024)

	tests := []struct {
		name      string
		input     string
		wantHas   bool
		wantState message
	}{
		{
			name:      "single message",
			input:     `{"event":"cursor","buf":1,"row":12,"winline":9}` + "\n",
			wantHas:   true,
			wantState: message{Event: "cursor", Buf: 1, Row: 12, Winline: 9},
		},
		{
			name: "three messages",
			input: `{"event":"cursor","buf":1,"row":1,"winline":1}` + "\n" +
				`{"event":"cursor","buf":1,"row":2,"winline":2}` + "\n" +
				`{"event":"cursor","buf":1,"row":3,"winline":3}` + "\n",
			wantHas:   true,
			wantState: message{Event: "cursor", Buf: 1, Row: 3, Winline: 3},
		},
		{
			name:      "garbage before a good message",
			input:     "not json\n" + `{"event":"cursor","buf":2,"row":7,"winline":1}` + "\n",
			wantHas:   true,
			wantState: message{Event: "cursor", Buf: 2, Row: 7, Winline: 1},
		},
		{
			name:      "garbage after a good message keeps previous state",
			input:     `{"event":"cursor","buf":2,"row":7,"winline":1}` + "\n" + "not json\n",
			wantHas:   true,
			wantState: message{Event: "cursor", Buf: 2, Row: 7, Winline: 1},
		},
		{
			name:      "missing fields decode to zero values",
			input:     `{"event":"cursor"}` + "\n",
			wantHas:   true,
			wantState: message{Event: "cursor"},
		},
		{
			name:      "empty input",
			input:     "",
			wantHas:   false,
			wantState: message{},
		},
		{
			name:      "truncated message is a clean exit",
			input:     `{"event":"cursor","buf":1,"row":5`,
			wantHas:   false,
			wantState: message{},
		},
		{
			name:      "text message with newline",
			input:     `{"event":"content","buf":1,"content":"a\nb"}` + "\n",
			wantHas:   true,
			wantState: message{Event: "content", Buf: 1, Content: "<p data-line=\"1\">a\nb</p>\n"},
		},
		{
			name:      "empty text field",
			input:     `{"event":"content","buf":1,"content":""}` + "\n",
			wantHas:   true,
			wantState: message{Event: "content", Buf: 1},
		},
		{
			name: "large text line followed by cursor",
			input: `{"event":"content","buf":1,"content":"` + largeText + `"}` + "\n" +
				`{"event":"cursor","buf":1,"row":3,"winline":2}` + "\n",
			wantHas: true,
			wantState: message{
				Event: "cursor",
				Buf:   1, Row: 3, Winline: 2,
				Content: "<p data-line=\"1\">" + largeText + "</p>\n",
			},
		},
		{
			name:    "content message carries path",
			input:   `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n",
			wantHas: true,
			wantState: message{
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
			wantState: message{
				Event: "cursor", Buf: 1, Row: 2, Winline: 1,
				Path:    "/home/me/project/docs/guide.md",
				Content: "<p data-line=\"1\">a</p>\n",
			},
		},
		{
			name: "empty path clears previous path",
			input: `{"event":"content","buf":1,"path":"/home/me/project/docs/guide.md","content":"a"}` + "\n" +
				`{"event":"content","buf":1,"path":"","content":"b"}` + "\n",
			wantHas:   true,
			wantState: message{Event: "content", Buf: 1, Path: "", Content: "<p data-line=\"1\">b</p>\n"},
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

			got, ok, _ := h.subscribe()
			if ok != tt.wantHas {
				t.Fatalf("has state = %v, want %v", ok, tt.wantHas)
			}
			if got != tt.wantState {
				t.Fatalf("state = %+v, want %+v", got, tt.wantState)
			}
		})
	}
}
