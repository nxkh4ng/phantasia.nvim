package main

import "sync"

type asset struct {
	mu   sync.RWMutex
	dirs map[int]string
}

func newAsset() *asset {
	return &asset{dirs: make(map[int]string)}
}

func (a *asset) set(buf int, dir string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if dir == "" {
		delete(a.dirs, buf)
		return
	}
	a.dirs[buf] = dir
}

func (a *asset) get(buf int) (string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	dir, ok := a.dirs[buf]
	return dir, ok
}
