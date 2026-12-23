package web

import (
	"embed"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"phantasia.nvim/renderer"
)

//go:embed static/*
var webFS embed.FS

const retryTimeMS = 250

func NewHandler(h *Hub, a *renderer.Assets) http.Handler {
	root, err := fs.Sub(webFS, "static")
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(root))
	mux.HandleFunc("GET /nvim-buf/{buf}/{relpath...}", handleAsset(a))
	mux.HandleFunc("GET /events", handleEvents(h, retryTimeMS))

	return mux
}

func handleAsset(a *renderer.Assets) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		buf, err := strconv.Atoi(r.PathValue("buf"))
		if err != nil {
			http.NotFound(w, r)
			return
		}

		dir, ok := a.Get(buf)
		if !ok {
			http.NotFound(w, r)
			return
		}
		relpath := filepath.FromSlash(r.PathValue("relpath"))

		root, err := os.OpenRoot(dir)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer root.Close()

		f, err := root.Open(relpath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil || !fi.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}

		http.ServeContent(w, r, fi.Name(), fi.ModTime(), f)
	}
}

type cursorPayload struct {
	Event   string `json:"event"`
	Buf     int    `json:"buf"`
	Row     int    `json:"row"`
	Winline int    `json:"winline"`
}

type contentPayload struct {
	Event   string `json:"event"`
	Buf     int    `json:"buf"`
	Path    string `json:"path,omitempty"`
	Content string `json:"content"`
}

type themePayload struct {
	Event string `json:"event"`
	Theme *Theme `json:"theme"`
}

func encodeEvent(msg Message) ([]byte, error) {
	switch msg.Event {
	case EventCursor:
		return json.Marshal(cursorPayload{
			Event:   EventCursor,
			Buf:     msg.Buf,
			Row:     msg.Row,
			Winline: msg.Winline,
		})
	case EventContent:
		return json.Marshal(contentPayload{
			Event:   EventContent,
			Buf:     msg.Buf,
			Path:    msg.Path,
			Content: msg.Content,
		})
	case EventTheme:
		return json.Marshal(themePayload{
			Event: EventTheme,
			Theme: msg.Theme,
		})
	}
	return nil, fmt.Errorf("encode event: invalid event %q", msg.Event)
}

func handleEvents(h *Hub, retryTimeMS int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "retry: %d\n\n", retryTimeMS)
		flusher.Flush()

		sub, snapshot, hasSnapshot := h.Subscribe()
		if hasSnapshot {
			payload, err := json.Marshal(snapshot)
			if err != nil {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
				return
			}
			flusher.Flush()
		}

		for {
			updates, changed := sub.Updates()
			for _, msg := range updates {
				payload, err := encodeEvent(msg)
				if err != nil {
					return
				}
				if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
					return
				}
				flusher.Flush()
			}

			select {
			case <-changed:
			case <-r.Context().Done():
				return
			}
		}
	}
}
