package web

import "sync"

const (
	EventCursor  = "cursor"
	EventContent = "content"
	EventTheme   = "theme"
)

type Theme struct {
	Background  string            `json:"background"`
	FG          string            `json:"fg"`
	BG          string            `json:"bg"`
	SelectionFG string            `json:"selection_fg"`
	SelectionBG string            `json:"selection_bg"`
	Groups      map[string]string `json:"groups"`
}

type Message struct {
	Event   string `json:"event"`
	Buf     int    `json:"buf"`
	Row     int    `json:"row"`
	Winline int    `json:"winline"`
	Content string `json:"content"`
	Path    string `json:"path,omitempty"`
	Theme   *Theme `json:"theme,omitempty"`
}

type Hub struct {
	mu          sync.Mutex
	latestMsg   Message
	hasLatest   bool
	nextPublish chan struct{}
}

func NewHub() *Hub {
	return &Hub{nextPublish: make(chan struct{})}
}

func (h *Hub) Subscribe() (Message, bool, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.latestMsg, h.hasLatest, h.nextPublish
}

func (h *Hub) Publish(msg Message) {
	if msg.Event != EventCursor && msg.Event != EventContent && msg.Event != EventTheme {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if msg.Event == EventTheme {
		h.latestMsg.Event = EventTheme
		h.latestMsg.Theme = msg.Theme
	} else if !h.hasLatest || h.latestMsg.Buf != msg.Buf {
		msg.Theme = h.latestMsg.Theme
		h.latestMsg = msg
	} else {
		switch msg.Event {
		case EventCursor:
			h.latestMsg.Event = msg.Event
			h.latestMsg.Row = msg.Row
			h.latestMsg.Winline = msg.Winline
		case EventContent:
			h.latestMsg.Event = msg.Event
			h.latestMsg.Content = msg.Content
			h.latestMsg.Path = msg.Path
		}
	}
	h.hasLatest = true

	close(h.nextPublish)
	h.nextPublish = make(chan struct{})
}
