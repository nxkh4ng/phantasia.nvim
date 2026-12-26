package web

import (
	"strings"
	"testing"
)

const benchHTMLBlock = `<p data-line="1">lorem ipsum <em>dolor</em> sit amet</p>` + "\n"

func benchContent(size int) string {
	return strings.Repeat(benchHTMLBlock, max(1, size/len(benchHTMLBlock)))
}

func cursorMessage() Message {
	return Message{Event: EventCursor, Buf: 1, Row: 42, Winline: 17}
}

func contentMessage(content string) Message {
	return Message{
		Event:   EventContent,
		Buf:     1,
		Path:    "/tmp/phantasia-bench.md",
		Content: content,
	}
}

func themeMessage() Message {
	return Message{
		Event: EventTheme,
		Theme: &Theme{
			Background:  "dark",
			FG:          "#c6ba9f",
			BG:          "#111111",
			SelectionFG: "#ffffff",
			SelectionBG: "#333333",
			Groups: map[string]string{
				"h1":   "#e77e80",
				"h2":   "#e5c07b",
				"code": "#98c379",
			},
		},
	}
}

func BenchmarkHubPublish(b *testing.B) {
	content := benchContent(64 << 10)
	tests := []struct {
		name string
		msg  Message
	}{
		{name: "cursor", msg: cursorMessage()},
		{name: "content_64k", msg: contentMessage(content)},
		{name: "theme", msg: themeMessage()},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			h := NewHub()
			b.ReportAllocs()
			for b.Loop() {
				h.Publish(tt.msg)
			}
		})
	}
}

func BenchmarkHubUpdatesNoop(b *testing.B) {
	h := NewHub()
	sub, _, _ := h.Subscribe()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = sub.Updates()
	}
}

func BenchmarkHubUpdatesRoundTrip(b *testing.B) {
	content := benchContent(64 << 10)
	tests := []struct {
		name     string
		messages []Message
	}{
		{name: "cursor", messages: []Message{cursorMessage()}},
		{name: "content_64k", messages: []Message{contentMessage(content)}},
		{
			name: "all_events",
			messages: []Message{
				contentMessage(content),
				cursorMessage(),
				themeMessage(),
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			h := NewHub()
			sub, _, _ := h.Subscribe()
			b.ReportAllocs()
			for b.Loop() {
				for _, msg := range tt.messages {
					h.Publish(msg)
				}
				updates, _ := sub.Updates()
				if len(updates) != len(tt.messages) {
					b.Fatalf("updates = %d, want %d", len(updates), len(tt.messages))
				}
			}
		})
	}
}

func BenchmarkHubSubscribe(b *testing.B) {
	h := NewHub()
	h.Publish(contentMessage(benchContent(64 << 10)))
	h.Publish(cursorMessage())
	h.Publish(themeMessage())
	b.ReportAllocs()
	for b.Loop() {
		if _, _, ok := h.Subscribe(); !ok {
			b.Fatal("missing snapshot")
		}
	}
}

func BenchmarkHubConcurrent(b *testing.B) {
	h := NewHub()
	msg := contentMessage(benchContent(64 << 10))
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		sub, _, _ := h.Subscribe()
		for pb.Next() {
			h.Publish(msg)
			_, _ = sub.Updates()
		}
	})
}
