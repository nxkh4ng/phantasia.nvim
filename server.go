package main

import (
	"embed"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed web
var webFS embed.FS

const retryTimeMS = 250

func newHandler(h *hub) http.Handler {
	root, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(root))
	mux.HandleFunc("GET /events", handleEvents(h, retryTimeMS))

	return mux
}

func handleEvents(h *hub, retryTimeMS int) http.HandlerFunc {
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

		for {
			latestMsg, hasLatest, nextPublish := h.subscribe()
			if hasLatest {
				payload, err := json.Marshal(latestMsg)
				if err != nil {
					return
				}
				if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
					return
				}
				flusher.Flush()
			}

			select {
			case <-nextPublish:
			case <-r.Context().Done():
				return
			}
		}
	}
}
