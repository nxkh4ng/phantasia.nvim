package web

import (
	"cmp"
	"slices"
	"sync"
)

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

type storedEvent struct {
	message Message
	version uint64
	order   uint64
}

type Hub struct {
	mu        sync.Mutex
	latestMsg Message
	hasLatest bool
	events    map[string]storedEvent
	order     uint64
	changed   chan struct{}
}

type Subscription struct {
	hub  *Hub
	seen map[string]uint64
}

func NewHub() *Hub {
	return &Hub{
		events: map[string]storedEvent{
			EventCursor:  {},
			EventContent: {},
			EventTheme:   {},
		},
		changed: make(chan struct{}),
	}
}

func (h *Hub) Subscribe() (*Subscription, Message, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	sub := &Subscription{
		hub:  h,
		seen: make(map[string]uint64, len(h.events)),
	}
	for event, stored := range h.events {
		sub.seen[event] = stored.version
	}
	return sub, h.latestMsg, h.hasLatest
}

func (s *Subscription) Updates() ([]Message, <-chan struct{}) {
	h := s.hub

	h.mu.Lock()
	defer h.mu.Unlock()

	var events []storedEvent
	for event, stored := range h.events {
		if stored.version > s.seen[event] {
			s.seen[event] = stored.version
			events = append(events, stored)
		}
	}

	slices.SortFunc(events, func(a, b storedEvent) int {
		return cmp.Compare(a.order, b.order)
	})

	updates := make([]Message, len(events))
	for i := range events {
		updates[i] = events[i].message
	}
	return updates, h.changed
}

func (h *Hub) Publish(msg Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	current, ok := h.events[msg.Event]
	if !ok {
		return
	}

	h.mergeLatest(msg)

	h.order++
	h.events[msg.Event] = storedEvent{
		message: msg,
		version: current.version + 1,
		order:   h.order,
	}

	close(h.changed)
	h.changed = make(chan struct{})
}

func (h *Hub) mergeLatest(msg Message) {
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
}
