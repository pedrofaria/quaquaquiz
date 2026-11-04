package session

import (
	"sync"
	"time"

	"quaquaquiz/internal/quiz"
)

// Hub owns the live rooms. One process, one hub: state is memory (R3).
type Hub struct {
	mu    sync.Mutex
	rooms map[int]*Room
	now   func() time.Time
}

// NewHub builds an empty hub.
func NewHub() *Hub {
	return &Hub{rooms: make(map[int]*Room), now: time.Now}
}

// SetClock overrides the clock for tests.
func (h *Hub) SetClock(fn func() time.Time) {
	h.mu.Lock()
	h.now = fn
	h.mu.Unlock()
}

// Get returns the room for a quiz.
func (h *Hub) Get(id int) (*Room, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	room, ok := h.rooms[id]
	return room, ok
}

// GetOrCreate returns the room, creating it from the quiz on first use.
func (h *Hub) GetOrCreate(id int, file, name string, cfg quiz.Config, questions []quiz.Question) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[id]; ok {
		return room
	}
	room := NewRoom(id, file, name, cfg, questions)
	room.SetClock(h.now)
	h.rooms[id] = room
	return room
}

// Remove drops a room (quiz deleted or restarted).
func (h *Hub) Remove(id int) {
	h.mu.Lock()
	room := h.rooms[id]
	delete(h.rooms, id)
	h.mu.Unlock()
	if room != nil {
		room.stopTicker()
	}
}

// Rooms lists the live rooms.
func (h *Hub) Rooms() []*Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]*Room, 0, len(h.rooms))
	for _, room := range h.rooms {
		out = append(out, room)
	}
	return out
}
