package web

import "sync"

const (
	EventCursor  = "cursor"
	EventContent = "content"
)

type Message struct {
	Event   string `json:"event"`
	Buf     int    `json:"buf"`
	Row     int    `json:"row"`
	Winline int    `json:"winline"`
	Content string `json:"content"`
	Path    string `json:"path,omitempty"`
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
	if msg.Event != EventCursor && msg.Event != EventContent {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.hasLatest || h.latestMsg.Buf != msg.Buf {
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
