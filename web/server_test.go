package web

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"phantasia.nvim/renderer"
)

func TestHandlerServesIndex(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	NewHandler(h, a).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<title>phantasia.nvim</title>") {
		t.Fatalf("body does not contain title:\n%s", body)
	}
	if !strings.Contains(body, `id="connection"`) {
		t.Fatalf("body does not contain connection badge:\n%s", body)
	}
	for _, old := range []string{`id="status-line"`, `id="cursor"`} {
		if strings.Contains(body, old) {
			t.Fatalf("body still contains debug element %q:\n%s", old, body)
		}
	}
}

func TestHandlerServesModules(t *testing.T) {
	t.Parallel()

	handler := NewHandler(NewHub(), renderer.NewAssets())
	modules := []string{"/js/app.js", "/js/sse.js", "/js/theme.js", "/js/scroll.js"}

	for _, path := range modules {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
				t.Fatalf("Content-Type = %q, want text/javascript", ct)
			}
		})
	}
}

func TestHandlerMethodsAndMissingPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{
			name:   "post not allowed",
			method: http.MethodPost,
			path:   "/",
			want:   http.StatusMethodNotAllowed,
		},
		{
			name:   "missing file",
			method: http.MethodGet,
			path:   "/missing",
			want:   http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewHub()
			a := renderer.NewAssets()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			NewHandler(h, a).ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func readSSERetry(t *testing.T, r *bufio.Reader) {
	t.Helper()
	retrySSE := fmt.Sprintf("retry: %d\n", retryTimeMS)

	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read SSE retry line: %v", err)
	}
	if line != retrySSE {
		t.Fatalf("SSE retry line = %q, want %q", line, retrySSE)
	}

	blank, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read SSE retry blank line: %v", err)
	}
	if blank != "\n" {
		t.Fatalf("SSE retry terminator = %q, want newline", blank)
	}
}

func readSSEPayload(t *testing.T, r *bufio.Reader) string {
	t.Helper()

	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read SSE data line: %v", err)
	}
	if !strings.HasPrefix(line, "data: ") {
		t.Fatalf("SSE line = %q, want data: prefix", line)
	}

	raw := strings.TrimSuffix(strings.TrimPrefix(line, "data: "), "\n")

	blank, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read SSE blank line: %v", err)
	}
	if blank != "\n" {
		t.Fatalf("SSE terminator = %q, want newline", blank)
	}

	return raw
}

func readSSEEvent(t *testing.T, r *bufio.Reader) Message {
	t.Helper()

	raw := readSSEPayload(t, r)

	var m Message
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("unmarshal SSE data %q: %v", raw, err)
	}

	return m
}

func assertJSONKeys(t *testing.T, raw string, want ...string) {
	t.Helper()

	var got map[string]any
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal SSE data %q: %v", raw, err)
	}
	if len(got) != len(want) {
		t.Fatalf("JSON keys = %v, want %v", got, want)
	}
	for _, key := range want {
		if _, ok := got[key]; !ok {
			t.Fatalf("JSON missing key %q in %s", key, raw)
		}
	}
}

func TestEventsSendsOnlyEventFields(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	theme := &Theme{Background: "dark"}

	h.Publish(Message{Event: "theme", Theme: theme})
	h.Publish(Message{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"})
	h.Publish(Message{Event: "cursor", Buf: 1, Row: 5, Winline: 2})

	ts := httptest.NewServer(NewHandler(h, a))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	readSSERetry(t, reader)

	snapshot := readSSEPayload(t, reader)
	assertJSONKeys(t, snapshot, "event", "buf", "row", "winline", "content", "path", "theme")

	h.Publish(Message{Event: "cursor", Buf: 1, Row: 6, Winline: 3})
	raw := readSSEPayload(t, reader)
	assertJSONKeys(t, raw, "event", "buf", "row", "winline")

	h.Publish(Message{Event: "content", Buf: 1, Content: ""})
	raw = readSSEPayload(t, reader)
	assertJSONKeys(t, raw, "event", "buf", "content")
	if !strings.Contains(raw, `"content":""`) {
		t.Fatalf("empty content delta = %s, want explicit empty content", raw)
	}

	h.Publish(Message{Event: "content", Buf: 1, Path: "/a.md", Content: "<p>a</p>\n"})
	raw = readSSEPayload(t, reader)
	assertJSONKeys(t, raw, "event", "buf", "path", "content")

	h.Publish(Message{Event: "theme", Theme: theme})
	raw = readSSEPayload(t, reader)
	assertJSONKeys(t, raw, "event", "theme")
}

func TestEventsSendsSnapshotAndUpdates(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	initial := Message{Event: "cursor", Buf: 1, Row: 12, Winline: 9}
	h.Publish(initial)

	ts := httptest.NewServer(NewHandler(h, a))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", cc)
	}

	reader := bufio.NewReader(resp.Body)
	readSSERetry(t, reader)

	if got := readSSEEvent(t, reader); got != initial {
		t.Fatalf("first event = %+v, want %+v", got, initial)
	}

	update := Message{Event: "cursor", Buf: 1, Row: 20, Winline: 8}
	h.Publish(update)

	if got := readSSEEvent(t, reader); got != update {
		t.Fatalf("second event = %+v, want %+v", got, update)
	}
}

func TestEventsStopsOnCancel(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		NewHandler(h, a).ServeHTTP(rec, req)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("events handler did not stop after context cancellation")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestEventsSendsMergedSnapshot(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	h.Publish(Message{Event: "cursor", Buf: 1, Row: 12, Winline: 9})
	h.Publish(Message{Event: "content", Buf: 1, Content: "<p>line one\nline two</p>\n"})

	ts := httptest.NewServer(NewHandler(h, a))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	readSSERetry(t, reader)

	want := Message{
		Event:   "content",
		Buf:     1,
		Row:     12,
		Winline: 9,
		Content: "<p>line one\nline two</p>\n",
	}
	if got := readSSEEvent(t, reader); got != want {
		t.Fatalf("snapshot = %+v, want %+v", got, want)
	}

	h.Publish(Message{Event: "cursor", Buf: 1, Row: 20, Winline: 8})

	want = Message{
		Event:   "cursor",
		Buf:     1,
		Row:     20,
		Winline: 8,
	}
	if got := readSSEEvent(t, reader); got != want {
		t.Fatalf("cursor update = %+v, want %+v", got, want)
	}

	h.Publish(Message{Event: "content", Buf: 1, Content: "<p>new\nbody</p>\n"})

	want = Message{
		Event:   "content",
		Buf:     1,
		Content: "<p>new\nbody</p>\n",
	}
	if got := readSSEEvent(t, reader); got != want {
		t.Fatalf("text update = %+v, want %+v", got, want)
	}
}

func TestEventsSendsThemeSnapshot(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	theme := &Theme{
		Background: "dark",
		FG:         "#c6ba9f",
		BG:         "#1d2225",
		Groups: map[string]string{
			"h1": "#e77e80",
			"h2": "",
		},
	}
	h.Publish(Message{Event: "theme", Theme: theme})
	h.Publish(Message{Event: "cursor", Buf: 1, Row: 12, Winline: 9})
	h.Publish(Message{Event: "content", Buf: 1, Content: "<p>line one</p>\n"})

	ts := httptest.NewServer(NewHandler(h, a))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	readSSERetry(t, reader)

	want := Message{
		Event:   "content",
		Buf:     1,
		Row:     12,
		Winline: 9,
		Content: "<p>line one</p>\n",
		Theme:   theme,
	}
	if got := readSSEEvent(t, reader); !reflect.DeepEqual(got, want) {
		t.Fatalf("snapshot = %+v, want %+v", got, want)
	}
}

func TestEventsSendsThemeUpdates(t *testing.T) {
	t.Parallel()

	h := NewHub()
	a := renderer.NewAssets()
	h.Publish(Message{Event: "cursor", Buf: 1, Row: 12, Winline: 9})
	h.Publish(Message{Event: "content", Buf: 1, Content: "<p>old</p>\n"})

	ts := httptest.NewServer(NewHandler(h, a))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	readSSERetry(t, reader)

	raw := readSSEPayload(t, reader)
	if strings.Contains(raw, `"theme"`) {
		t.Fatalf("initial snapshot = %s, want theme omitted", raw)
	}

	theme1 := &Theme{
		Background:  "dark",
		FG:          "#c6ba9f",
		BG:          "#1d2225",
		SelectionFG: "#000000",
		SelectionBG: "#4c3743",
		Groups:      map[string]string{"h1": "#e77e80"},
	}
	h.Publish(Message{Event: "theme", Theme: theme1})

	want := Message{
		Event: "theme",
		Theme: theme1,
	}
	if got := readSSEEvent(t, reader); !reflect.DeepEqual(got, want) {
		t.Fatalf("theme snapshot = %+v, want %+v", got, want)
	}

	theme2 := &Theme{
		Background:  "light",
		FG:          "#000000",
		BG:          "#ffffff",
		SelectionFG: "#ffffff",
		SelectionBG: "#aa0000",
		Groups:      map[string]string{"h1": "#aa0000"},
	}
	h.Publish(Message{Event: "theme", Theme: theme2})

	want = Message{
		Event: "theme",
		Theme: theme2,
	}
	if got := readSSEEvent(t, reader); !reflect.DeepEqual(got, want) {
		t.Fatalf("second theme snapshot = %+v, want %+v", got, want)
	}

	h.Publish(Message{Event: "cursor", Buf: 1, Row: 20, Winline: 8})

	want = Message{
		Event:   "cursor",
		Buf:     1,
		Row:     20,
		Winline: 8,
	}
	if got := readSSEEvent(t, reader); !reflect.DeepEqual(got, want) {
		t.Fatalf("cursor snapshot = %+v, want %+v", got, want)
	}

	h.Publish(Message{Event: "content", Buf: 1, Content: "<p>new</p>\n"})

	want = Message{
		Event:   "content",
		Buf:     1,
		Content: "<p>new</p>\n",
	}
	if got := readSSEEvent(t, reader); !reflect.DeepEqual(got, want) {
		t.Fatalf("content snapshot = %+v, want %+v", got, want)
	}
}

func TestHandlerServesAssets(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile := func(name, content string) {
		t.Helper()

		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(p), err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	writeFile("pic.png", "PNGDATA")
	writeFile(filepath.Join("images", "nested.png"), "NESTED")
	writeFile("ảnh đẹp.png", "UNICODE")

	outside := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(outside, "secret.png"),
		[]byte("SECRET"),
		0o644,
	); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	hasSymlink := os.Symlink(
		filepath.Join(outside, "secret.png"),
		filepath.Join(root, "escape.png"),
	) == nil

	h := NewHub()
	a := renderer.NewAssets()
	a.Set(7, root)
	handler := NewHandler(h, a)

	tests := []struct {
		name        string
		method      string
		path        string
		needSymlink bool
		want        int
		wantBody    string
	}{
		{
			name:     "file served",
			method:   http.MethodGet,
			path:     "/nvim-buf/7/pic.png",
			want:     http.StatusOK,
			wantBody: "PNGDATA",
		},
		{
			name:     "nested file served",
			method:   http.MethodGet,
			path:     "/nvim-buf/7/images/nested.png",
			want:     http.StatusOK,
			wantBody: "NESTED",
		},
		{
			name:     "percent encoded unicode file served",
			method:   http.MethodGet,
			path:     "/nvim-buf/7/" + url.PathEscape("ảnh đẹp.png"),
			want:     http.StatusOK,
			wantBody: "UNICODE",
		},
		{
			name:   "unknown buffer",
			method: http.MethodGet,
			path:   "/nvim-buf/8/pic.png",
			want:   http.StatusNotFound,
		},
		{
			name:   "invalid buffer",
			method: http.MethodGet,
			path:   "/nvim-buf/x/pic.png",
			want:   http.StatusNotFound,
		},
		{
			name:   "missing file",
			method: http.MethodGet,
			path:   "/nvim-buf/7/missing.png",
			want:   http.StatusNotFound,
		},
		{
			name:   "directory not served",
			method: http.MethodGet,
			path:   "/nvim-buf/7/images",
			want:   http.StatusNotFound,
		},
		{
			name:   "empty relpath",
			method: http.MethodGet,
			path:   "/nvim-buf/7/",
			want:   http.StatusNotFound,
		},
		{
			name:   "encoded parent traversal",
			method: http.MethodGet,
			path:   "/nvim-buf/7/%2e%2e/secret.png",
			want:   http.StatusNotFound,
		},
		{
			name:   "literal parent traversal redirects away",
			method: http.MethodGet,
			path:   "/nvim-buf/7/../secret.png",
			want:   http.StatusTemporaryRedirect,
		},
		{
			name:        "symlink escaping root",
			method:      http.MethodGet,
			path:        "/nvim-buf/7/escape.png",
			needSymlink: true,
			want:        http.StatusNotFound,
		},
		{
			name:   "post not allowed",
			method: http.MethodPost,
			path:   "/nvim-buf/7/pic.png",
			want:   http.StatusMethodNotAllowed,
		},
		{
			name:   "head returns no body",
			method: http.MethodHead,
			path:   "/nvim-buf/7/pic.png",
			want:   http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.needSymlink && !hasSymlink {
				t.Skip("symlinks not supported")
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
			if tt.method == http.MethodHead && rec.Body.Len() != 0 {
				t.Fatalf("HEAD body = %q, want empty", rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "SECRET") {
				t.Fatalf("body leaked file outside root: %q", rec.Body.String())
			}
		})
	}
}
