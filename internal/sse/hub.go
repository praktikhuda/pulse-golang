package sse

import (
	"sync"
)

type EventMessage struct {
	Event string
	Data  any
}

type SSEHub struct {
	mu        sync.RWMutex
	listeners map[string][]chan EventMessage
	history   map[string][]EventMessage
}

var Hub = &SSEHub{
	listeners: make(map[string][]chan EventMessage),
	history:   make(map[string][]EventMessage),
}

// Register mendaftarkan channel client untuk mendengarkan event dari uploadID tertentu
func (h *SSEHub) Register(uploadID string) (chan EventMessage, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan EventMessage, 10)
	h.listeners[uploadID] = append(h.listeners[uploadID], ch)

	// Replay history jika ada event yang sudah terkirim sebelum client connect
	if pastEvents, ok := h.history[uploadID]; ok {
		for _, msg := range pastEvents {
			ch <- msg
		}
	}

	cleanup := func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		channels := h.listeners[uploadID]
		for i, c := range channels {
			if c == ch {
				h.listeners[uploadID] = append(channels[:i], channels[i+1:]...)
				close(ch)
				break
			}
		}

		if len(h.listeners[uploadID]) == 0 {
			delete(h.listeners, uploadID)
		}
	}

	return ch, cleanup
}

// Broadcast mengirimkan event ke seluruh client yang terhubung pada uploadID tersebut
func (h *SSEHub) Broadcast(uploadID string, eventName string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()

	msg := EventMessage{
		Event: eventName,
		Data:  data,
	}

	// Simpan ke history (maksimal 5 event terakhir)
	h.history[uploadID] = append(h.history[uploadID], msg)
	if len(h.history[uploadID]) > 5 {
		h.history[uploadID] = h.history[uploadID][len(h.history[uploadID])-5:]
	}

	if channels, ok := h.listeners[uploadID]; ok {
		for _, ch := range channels {
			select {
			case ch <- msg:
			default:
			}
		}
	}
}

// ClearHistory membersihkan history saat proses sudah selesai sempurna
func (h *SSEHub) ClearHistory(uploadID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.history, uploadID)
}