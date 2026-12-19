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
	"strings"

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
	mux.Handle("GET /{name}", http.FileServerFS(root))
	mux.HandleFunc("GET /{extension}/{relpath...}", handleAsset(a))
	mux.HandleFunc("GET /events", handleEvents(h, retryTimeMS))

	return mux
}

func handleAsset(a *renderer.Assets) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bufStr, ok := strings.CutPrefix(r.PathValue("extension"), "nvimbuf-")
		if !ok {
			http.NotFound(w, r)
			return
		}
		buf, err := strconv.Atoi(bufStr)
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

		for {
			latestMsg, hasLatest, nextPublish := h.Subscribe()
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
