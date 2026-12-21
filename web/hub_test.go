package web

import (
	"reflect"
	"sync"
	"testing"
)

func TestHubStartsEmpty(t *testing.T) {
	t.Parallel()

	h := NewHub()
	got, ok, changed := h.Subscribe()

	if ok {
		t.Fatal("has state = true, want false")
	}
	if got != (Message{}) {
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

	h := NewHub()
	first := Message{Event: "cursor", Buf: 1, Row: 10, Winline: 5}
	second := Message{Event: "cursor", Buf: 1, Row: 20, Winline: 8}

	_, ok, wait := h.Subscribe()
	if ok {
		t.Fatal("has state before publish = true, want false")
	}

	h.Publish(first)
	select {
	case <-wait:
	default:
		t.Fatal("changed channel not closed after publish")
	}

	got, ok, next := h.Subscribe()
	if !ok || got != first {
		t.Fatalf("state = %+v, has = %v; want %+v, true", got, ok, first)
	}
	select {
	case <-next:
		t.Fatal("next changed channel closed before next publish")
	default:
	}

	h.Publish(second)
	select {
	case <-next:
	default:
		t.Fatal("next changed channel not closed after second publish")
	}

	got, ok, _ = h.Subscribe()
	if !ok || got != second {
		t.Fatalf("state = %+v, has = %v; want %+v, true", got, ok, second)
	}
}

func TestHubPublishThemeWakesAndSetsState(t *testing.T) {
	t.Parallel()

	h := NewHub()
	theme := &Theme{
		Background: "dark",
		FG:         "#c6ba9f",
		BG:         "#1d2225",
		Groups: map[string]string{
			"h1": "#e77e80",
			"h2": "",
		},
	}

	_, ok, wait := h.Subscribe()
	if ok {
		t.Fatal("has state before publish = true, want false")
	}

	h.Publish(Message{Event: EventTheme, Theme: theme})
	select {
	case <-wait:
	default:
		t.Fatal("changed channel not closed after theme publish")
	}

	want := Message{Event: EventTheme, Theme: theme}
	got, ok, next := h.Subscribe()
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("state = %+v, has = %v; want %+v, true", got, ok, want)
	}
	select {
	case <-next:
		t.Fatal("next changed channel closed before next publish")
	default:
	}
}

func TestHubPublishKeepsLatestWithoutReader(t *testing.T) {
	t.Parallel()

	h := NewHub()
	const n = 1000

	for i := range n {
		h.Publish(Message{Event: "cursor", Row: i})
	}

	got, ok, _ := h.Subscribe()
	if !ok || got.Row != n-1 {
		t.Fatalf("state = %+v, has = %v; want row %d, true", got, ok, n-1)
	}
}

func TestHubConcurrentAccess(t *testing.T) {
	t.Parallel()

	h := NewHub()
	var wg sync.WaitGroup

	for i := range 8 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := range 100 {
				row := worker*100 + j
				h.Publish(Message{Event: "cursor", Row: row})

				_, _, changed := h.Subscribe()
				select {
				case <-changed:
				default:
				}
			}
		}(i)
	}

	wg.Wait()

	got, ok, _ := h.Subscribe()
	if !ok || got.Row < 0 || got.Row >= 800 {
		t.Fatalf("state = %+v, has = %v; want a published row", got, ok)
	}
}

func TestHubConcurrentThemePublish(t *testing.T) {
	t.Parallel()

	h := NewHub()
	const workers = 8
	const iterations = 100

	themes := make([]*Theme, workers)
	for i := range workers {
		themes[i] = &Theme{
			Background: "dark",
			FG:         "#c6ba9f",
			BG:         "#1d2225",
			Groups:     map[string]string{"h1": "#e77e80"},
		}
	}

	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := range iterations {
				row := worker*iterations + j
				h.Publish(Message{Event: EventCursor, Buf: 1, Row: row, Winline: 1})
				h.Publish(Message{Event: EventTheme, Theme: themes[worker]})

				msg, _, changed := h.Subscribe()
				if msg.Theme != nil {
					_ = msg.Theme.Background
					_ = msg.Theme.Groups["h1"]
				}
				select {
				case <-changed:
				default:
				}
			}
		}(i)
	}

	wg.Wait()

	got, ok, _ := h.Subscribe()
	if !ok {
		t.Fatal("hasLatest = false, want true")
	}
	if !reflect.DeepEqual(got.Theme, themes[0]) {
		t.Fatalf("state = %+v, want theme %+v", got, themes[0])
	}
	if got.Row < 0 || got.Row >= workers*iterations {
		t.Fatalf("state = %+v, want a published row", got)
	}
}

func TestHubPublishMergesByEvent(t *testing.T) {
	t.Parallel()

	darkTheme := &Theme{
		Background: "dark",
		FG:         "#c6ba9f",
		BG:         "#1d2225",
		Groups: map[string]string{
			"h1": "#e77e80",
			"h2": "",
		},
	}
	lightTheme := &Theme{
		Background: "light",
		FG:         "#000000",
		BG:         "#ffffff",
		Groups:     map[string]string{"h1": "#aa0000"},
	}

	tests := []struct {
		name     string
		messages []Message
		want     Message
	}{
		{
			name: "text keeps cursor fields",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 1, Content: "<p>a\nb</p>\n"},
			},
			want: Message{Event: "content", Buf: 1, Row: 10, Winline: 5, Content: "<p>a\nb</p>\n"},
		},
		{
			name: "cursor keeps html",
			messages: []Message{
				{Event: "content", Buf: 1, Content: "<p>a\nb</p>\n"},
				{Event: "cursor", Buf: 1, Row: 4, Winline: 3},
			},
			want: Message{Event: "cursor", Buf: 1, Row: 4, Winline: 3, Content: "<p>a\nb</p>\n"},
		},
		{
			name: "later text replaces earlier html",
			messages: []Message{
				{Event: "content", Buf: 1, Content: "<p>first</p>\n"},
				{Event: "content", Buf: 1, Content: "<p>second</p>\n"},
			},
			want: Message{Event: "content", Buf: 1, Content: "<p>second</p>\n"},
		},
		{
			name: "empty text clears previous html",
			messages: []Message{
				{Event: "content", Buf: 1, Content: "<p>first</p>\n"},
				{Event: "content", Buf: 1, Content: ""},
			},
			want: Message{Event: "content", Buf: 1},
		},
		{
			name: "content from another buffer resets cursor",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 2, Content: "<p>b</p>\n"},
			},
			want: Message{Event: "content", Buf: 2, Content: "<p>b</p>\n"},
		},
		{
			name: "cursor from another buffer resets content",
			messages: []Message{
				{Event: "content", Buf: 1, Content: "<p>a</p>\n"},
				{Event: "cursor", Buf: 2, Row: 4, Winline: 3},
			},
			want: Message{Event: "cursor", Buf: 2, Row: 4, Winline: 3},
		},
		{
			name: "unknown event is ignored",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 5, Winline: 2},
				{Event: "other", Buf: 2, Row: 9},
			},
			want: Message{Event: "cursor", Buf: 1, Row: 5, Winline: 2},
		},
		{
			name: "content sets path",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
			},
			want: Message{
				Event:   "content",
				Buf:     1,
				Row:     10,
				Winline: 5,
				Path:    "/a.md",
				Content: "<p>a</p>\n",
			},
		},
		{
			name: "cursor keeps path",
			messages: []Message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "cursor", Buf: 1, Row: 4, Winline: 3},
			},
			want: Message{
				Event:   "cursor",
				Buf:     1,
				Row:     4,
				Winline: 3,
				Path:    "/a.md",
				Content: "<p>a</p>\n",
			},
		},
		{
			name: "later content updates path",
			messages: []Message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 1, Path: "/b.md", Content: "<p>b</p>\n"},
			},
			want: Message{Event: "content", Buf: 1, Path: "/b.md", Content: "<p>b</p>\n"},
		},
		{
			name: "empty path clears previous path",
			messages: []Message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 1, Path: "", Content: "<p>b</p>\n"},
			},
			want: Message{Event: "content", Buf: 1, Path: "", Content: "<p>b</p>\n"},
		},
		{
			name: "content from another buffer replaces path",
			messages: []Message{
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 2, Path: "/b.md", Content: "<p>b</p>\n"},
			},
			want: Message{Event: "content", Buf: 2, Path: "/b.md", Content: "<p>b</p>\n"},
		},
		{
			name: "theme first sets only theme",
			messages: []Message{
				{Event: "theme", Theme: darkTheme},
			},
			want: Message{Event: "theme", Theme: darkTheme},
		},
		{
			name: "theme after content keeps fields",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "theme", Theme: darkTheme},
			},
			want: Message{
				Event:   "theme",
				Buf:     1,
				Row:     10,
				Winline: 5,
				Path:    "/a.md",
				Content: "<p>a</p>\n",
				Theme:   darkTheme,
			},
		},
		{
			name: "cursor after theme keeps theme",
			messages: []Message{
				{Event: "theme", Theme: darkTheme},
				{Event: "cursor", Buf: 1, Row: 4, Winline: 3},
			},
			want: Message{Event: "cursor", Buf: 1, Row: 4, Winline: 3, Theme: darkTheme},
		},
		{
			name: "content after theme keeps theme",
			messages: []Message{
				{Event: "theme", Theme: darkTheme},
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
			},
			want: Message{
				Event:   "content",
				Buf:     1,
				Path:    "/a.md",
				Content: "<p>a</p>\n",
				Theme:   darkTheme,
			},
		},
		{
			name: "same buffer updates after theme keep theme",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "theme", Theme: darkTheme},
				{Event: "cursor", Buf: 1, Row: 20, Winline: 8},
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
			},
			want: Message{
				Event:   "content",
				Buf:     1,
				Row:     20,
				Winline: 8,
				Path:    "/a.md",
				Content: "<p>a</p>\n",
				Theme:   darkTheme,
			},
		},
		{
			name: "buffer switch after theme preserves theme",
			messages: []Message{
				{Event: "theme", Theme: darkTheme},
				{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"},
				{Event: "content", Buf: 2, Path: "/b.md", Content: "<p>b</p>\n"},
			},
			want: Message{
				Event:   "content",
				Buf:     2,
				Path:    "/b.md",
				Content: "<p>b</p>\n",
				Theme:   darkTheme,
			},
		},
		{
			name: "second theme replaces first",
			messages: []Message{
				{Event: "cursor", Buf: 1, Row: 10, Winline: 5},
				{Event: "theme", Theme: darkTheme},
				{Event: "theme", Theme: lightTheme},
			},
			want: Message{
				Event:   "theme",
				Buf:     1,
				Row:     10,
				Winline: 5,
				Theme:   lightTheme,
			},
		},
		{
			name: "unknown event leaves theme untouched",
			messages: []Message{
				{Event: "theme", Theme: darkTheme},
				{Event: "other", Buf: 2, Row: 9, Theme: lightTheme},
			},
			want: Message{Event: "theme", Theme: darkTheme},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewHub()
			for _, msg := range tt.messages {
				h.Publish(msg)
			}

			got, ok, _ := h.Subscribe()
			if !ok {
				t.Fatal("hasLatest = false, want true")
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("state = %+v, want %+v", got, tt.want)
			}
		})
	}
}
