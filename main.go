package main

import (
	"bufio"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"phantasia.nvim/browser"
	"phantasia.nvim/renderer"
	"phantasia.nvim/web"
)

const (
	listenHost = "127.0.0.1"

	scanInitBuf = 64 << 10 // 64KiB
	scanMaxLine = 64 << 20 // 64MiB
)

func main() {
	logger := slog.New(slog.NewTextHandler(
		os.Stderr,
		&slog.HandlerOptions{Level: slog.LevelInfo},
	))

	port := flag.Int("port", 0, "port to listen on (0 picks a free port)")
	flag.Parse()

	addr := fmt.Sprintf("%s:%d", listenHost, *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("listen failed",
			"addr", addr,
			"error", err,
		)
		os.Exit(1)
	}
	url := "http://" + ln.Addr().String() + "/"
	logger.Debug("listening", "url", url)

	h := web.NewHub()
	a := renderer.NewAssets()
	srv := &http.Server{Handler: web.NewHandler(h, a)}

	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server stopped", "error", err)
		}
	}()

	if err := browser.Open(url); err != nil {
		logger.Warn(
			"open browser failed",
			"url", url,
			"error", err,
		)
	}

	if err := run(os.Stdin, h, a, logger); err != nil {
		logger.Error("phantasia exited", "error", err)
		os.Exit(1)
	}

	if err := srv.Close(); err != nil {
		logger.Error("closing http server", "error", err)
	}
}

func run(r io.Reader, h *web.Hub, a *renderer.Assets, logger *slog.Logger) error {
	sc := bufio.NewScanner(r)
	buf := make([]byte, 0, scanInitBuf)
	sc.Buffer(buf, scanMaxLine)
	md := renderer.NewMarkdown()

	for sc.Scan() {
		var m web.Message

		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			logger.Warn("skipping malformed message", "error", err)
			continue
		}

		if m.Event == web.EventContent {
			rendered, err := md.Render(m.Content, m.Buf)
			if err != nil {
				logger.Warn("rendering markdown failed", "buf", m.Buf, "error", err)
				continue
			}

			dir := ""
			if m.Path != "" {
				dir = filepath.Dir(m.Path)
			}
			a.Set(m.Buf, dir)

			m.Content = rendered
		}

		h.Publish(m)

		logger.Debug(
			"message",
			"event", m.Event,
			"buf", m.Buf,
			"row", m.Row,
			"winline", m.Winline,
			"content_len", len(m.Content),
		)
	}

	return sc.Err()
}
