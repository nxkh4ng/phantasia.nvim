package main

import (
	"sync"
	"testing"
)

func TestHubStartsEmpty(t *testing.T) {
	t.Parallel()

	h := newHub()
	got, ok, changed := h.subscribe()

	if ok {
		t.Fatal("has state = true, want false")
	}
	if got != (message{}) {
		t.Fatalf("state = %+v, want zero value", got)
	}
	select {
	case <-changed:
		t.Fatal("changed channel closed before any publish")
	default:
	}
}

func TestHubPublishWakesAndUpdates(t *testing.T) {
	t.Parallel()

	h := newHub()
	first := message{Event: "cursor", Buf: 1, Row: 10, Winline: 5}
	second := message{Event: "cursor", Buf: 1, Row: 20, Winline: 8}

	_, ok, wait := h.subscribe()
	if ok {
		t.Fatal("has state before publish = true, want false")
	}

	h.publish(first)
	select {
	case <-wait:
	default:
		t.Fatal("changed channel not closed after publish")
	}

	got, ok, next := h.subscribe()
	if !ok || got != first {
		t.Fatalf("state = %+v, has = %v; want %+v, true", got, ok, first)
	}
	select {
	case <-next:
		t.Fatal("next changed channel closed before next publish")
	default:
	}

	h.publish(second)
	select {
	case <-next:
	default:
		t.Fatal("next changed channel not closed after second publish")
	}

	got, ok, _ = h.subscribe()
	if !ok || got != second {
		t.Fatalf("state = %+v, has = %v; want %+v, true", got, ok, second)
	}
}

func TestHubPublishKeepsLatestWithoutReader(t *testing.T) {
	t.Parallel()

	h := newHub()
	const n = 1000

	for i := range n {
		h.publish(message{Event: "cursor", Row: i})
	}

	got, ok, _ := h.subscribe()
	if !ok || got.Row != n-1 {
		t.Fatalf("state = %+v, has = %v; want row %d, true", got, ok, n-1)
	}
}

func TestHubConcurrentAccess(t *testing.T) {
	t.Parallel()

	h := newHub()
	var wg sync.WaitGroup

	for i := range 8 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := range 100 {
				row := worker*100 + j
				h.publish(message{Event: "cursor", Row: row})

				_, _, changed := h.subscribe()
				select {
				case <-changed:
				default:
				}
			}
		}(i)
	}

	wg.Wait()

	got, ok, _ := h.subscribe()
	if !ok || got.Row < 0 || got.Row >= 800 {
		t.Fatalf("state = %+v, has = %v; want a published row", got, ok)
	}
}

func TestHubPublishMergesByEvent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		messages []message
		want     message
	}{
		{
			name: "text keeps cursor fields",
			messages: []message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 1, Content: "<p>a\nb</p>\n"},
			},
			want: message{Event: "content", Buf: 1, Row: 10, Winline: 5, Content: "<p>a\nb</p>\n"},
		},
		{
			name: "cursor keeps html",
			messages: []message{
				{Event: "content", Buf: 1, Content: "<p>a\nb</p>\n"},
				{Event: "cursor", Buf: 1, Row: 4, Winline: 3},
			},
			want: message{Event: "cursor", Buf: 1, Row: 4, Winline: 3, Content: "<p>a\nb</p>\n"},
		},
		{
			name: "later text replaces earlier html",
			messages: []message{
				{Event: "content", Buf: 1, Content: "<p>first</p>\n"},
				{Event: "content", Buf: 1, Content: "<p>second</p>\n"},
			},
			want: message{Event: "content", Buf: 1, Content: "<p>second</p>\n"},
		},
		{
			name: "empty text clears previous html",
			messages: []message{
				{Event: "content", Buf: 1, Content: "<p>first</p>\n"},
				{Event: "content", Buf: 1, Content: ""},
			},
			want: message{Event: "content", Buf: 1},
		},
		{
			name: "content from another buffer resets cursor",
			messages: []message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 2, Content: "<p>b</p>\n"},
			},
			want: message{Event: "content", Buf: 2, Content: "<p>b</p>\n"},
		},
		{
			name: "cursor from another buffer resets content",
			messages: []message{
				{Event: "content", Buf: 1, Content: "<p>a</p>\n"},
				{Event: "cursor", Buf: 2, Row: 4, Winline: 3},
			},
			want: message{Event: "cursor", Buf: 2, Row: 4, Winline: 3},
		},
		{
			name: "unknown event is ignored",
			messages: []message{
				{Event: "cursor", Buf: 1, Row: 5, Winline: 2},
				{Event: "other", Buf: 2, Row: 9},
			},
			want: message{Event: "cursor", Buf: 1, Row: 5, Winline: 2},
		},
		{
			name: "content sets path",
			messages: []message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
			},
			want: message{Event: "content", Buf: 1, Row: 10, Winline: 5, Path: "/a.md", Content: "<p>a</p>\n"},
		},
		{
			name: "cursor keeps path",
			messages: []message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "cursor", Buf: 1, Row: 4, Winline: 3},
			},
			want: message{Event: "cursor", Buf: 1, Row: 4, Winline: 3, Path: "/a.md", Content: "<p>a</p>\n"},
		},
		{
			name: "later content updates path",
			messages: []message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 1, Path: "/b.md", Content: "<p>b</p>\n"},
			},
			want: message{Event: "content", Buf: 1, Path: "/b.md", Content: "<p>b</p>\n"},
		},
		{
			name: "empty path clears previous path",
			messages: []message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 1, Path: "", Content: "<p>b</p>\n"},
			},
			want: message{Event: "content", Buf: 1, Path: "", Content: "<p>b</p>\n"},
		},
		{
			name: "content from another buffer replaces path",
			messages: []message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 2, Path: "/b.md", Content: "<p>b</p>\n"},
			},
			want: message{Event: "content", Buf: 2, Path: "/b.md", Content: "<p>b</p>\n"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := newHub()
			for _, msg := range tt.messages {
				h.publish(msg)
			}

			got, ok, _ := h.subscribe()
			if !ok {
				t.Fatal("hasLatest = false, want true")
			}
			if got != tt.want {
				t.Fatalf("state = %+v, want %+v", got, tt.want)
			}
		})
	}
}
