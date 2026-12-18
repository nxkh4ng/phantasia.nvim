package main

import "sync"

type hub struct {
	mu          sync.Mutex
	latestMsg   message
	hasLatest   bool
	nextPublish chan struct{}
}

func newHub() *hub {
	return &hub{nextPublish: make(chan struct{})}
}

func (h *hub) subscribe() (message, bool, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.latestMsg, h.hasLatest, h.nextPublish
}

func (h *hub) publish(msg message) {
	if msg.Event != eventCursor && msg.Event != eventContent {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.hasLatest || h.latestMsg.Buf != msg.Buf {
		h.latestMsg = msg
	} else {
		switch msg.Event {
		case eventCursor:
			h.latestMsg.Event = msg.Event
			h.latestMsg.Row = msg.Row
			h.latestMsg.Winline = msg.Winline
		case eventContent:
			h.latestMsg.Event = msg.Event
			h.latestMsg.Content = msg.Content
			h.latestMsg.Path = msg.Path
		}
	}
	h.hasLatest = true

	close(h.nextPublish)
	h.nextPublish = make(chan struct{})
}
