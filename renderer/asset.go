package renderer

import (
	"fmt"
	"net/url"
	"path"
	"strings"
	"sync"
)

type Assets struct {
	mu   sync.RWMutex
	dirs map[int]string
}

func NewAssets() *Assets {
	return &Assets{dirs: make(map[int]string)}
}

func (a *Assets) Set(buf int, dir string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if dir == "" {
		delete(a.dirs, buf)
		return
	}
	a.dirs[buf] = dir
}

func (a *Assets) Get(buf int) (string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	dir, ok := a.dirs[buf]
	return dir, ok
}

func rewriteAssetURL(dest string, buf int) (string, bool) {
	if dest == "" || strings.HasPrefix(dest, "#") {
		return "", false
	}

	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return "", false
	}
	if u.Path == "" || strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, `\`) {
		return "", false
	}

	cleaned := path.Clean(u.Path)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}

	segments := strings.Split(cleaned, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}
	finalPath := strings.Join(segments, "/")

	out := fmt.Sprintf("/nvim-buf/%d/%s", buf, finalPath)
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		out += "#" + u.EscapedFragment()
	}

	return out, true
}
