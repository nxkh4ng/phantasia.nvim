package main

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlerServesIndex(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	newHandler(newHub()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", ct)
	}
	if !strings.Contains(rec.Body.String(), "<title>phantasia.nvim</title>") {
		t.Fatalf("body does not contain title:\n%s", rec.Body.String())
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

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			newHandler(newHub()).ServeHTTP(rec, req)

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

func readSSEEvent(t *testing.T, r *bufio.Reader) message {
	t.Helper()

	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read SSE data line: %v", err)
	}
	if !strings.HasPrefix(line, "data: ") {
		t.Fatalf("SSE line = %q, want data: prefix", line)
	}

	raw := strings.TrimSuffix(strings.TrimPrefix(line, "data: "), "\n")

	var m message
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("unmarshal SSE data %q: %v", raw, err)
	}

	blank, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read SSE blank line: %v", err)
	}
	if blank != "\n" {
		t.Fatalf("SSE terminator = %q, want newline", blank)
	}

	return m
}

func TestEventsSendsSnapshotAndUpdates(t *testing.T) {
	t.Parallel()

	h := newHub()
	initial := message{Event: "cursor", Buf: 1, Row: 12, Winline: 9}
	h.publish(initial)

	ts := httptest.NewServer(newHandler(h))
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

	update := message{Event: "cursor", Buf: 1, Row: 20, Winline: 8}
	h.publish(update)

	if got := readSSEEvent(t, reader); got != update {
		t.Fatalf("second event = %+v, want %+v", got, update)
	}
}

func TestEventsStopsOnCancel(t *testing.T) {
	t.Parallel()

	h := newHub()
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		newHandler(h).ServeHTTP(rec, req)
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

	h := newHub()
	h.publish(message{Event: "cursor", Buf: 1, Row: 12, Winline: 9})
	h.publish(message{Event: "content", Buf: 1, Content: "<p>line one\nline two</p>\n"})

	ts := httptest.NewServer(newHandler(h))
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

	want := message{
		Event:   "content",
		Buf:     1,
		Row:     12,
		Winline: 9,
		Content: "<p>line one\nline two</p>\n",
	}
	if got := readSSEEvent(t, reader); got != want {
		t.Fatalf("snapshot = %+v, want %+v", got, want)
	}

	h.publish(message{Event: "cursor", Buf: 1, Row: 20, Winline: 8})

	want = message{
		Event:   "cursor",
		Buf:     1,
		Row:     20,
		Winline: 8,
		Content: "<p>line one\nline two</p>\n",
	}
	if got := readSSEEvent(t, reader); got != want {
		t.Fatalf("cursor update = %+v, want %+v", got, want)
	}

	h.publish(message{Event: "content", Buf: 1, Content: "<p>new\nbody</p>\n"})

	want = message{
		Event:   "content",
		Buf:     1,
		Row:     20,
		Winline: 8,
		Content: "<p>new\nbody</p>\n",
	}
	if got := readSSEEvent(t, reader); got != want {
		t.Fatalf("text update = %+v, want %+v", got, want)
	}
}
