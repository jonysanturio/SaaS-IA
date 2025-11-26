package main

import (
	"sync"
	"time"
)

type Ticket struct {
	ID               int       `json:"id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Category         string    `json:"category,omitempty"`
	Priority         string    `json:"priority,omitempty"`
	AISummary        string    `json:"ai_summary,omitempty"`
	AISuggestedReply string    `json:"ai_suggested_reply,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type TicketCreateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	UseAI       bool   `json:"use_ai"` // 👈 ESTE campo es el que faltaba
}

type TicketStore struct {
	mu      sync.RWMutex
	tickets []Ticket
	nextID  int
}

func NewTicketStore() *TicketStore {
	return &TicketStore{
		tickets: make([]Ticket, 0),
		nextID:  1,
	}
}

func (s *TicketStore) Create(ticket Ticket) Ticket {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticket.ID = s.nextID
	s.nextID++
	ticket.CreatedAt = time.Now()

	s.tickets = append(s.tickets, ticket)
	return ticket
}

func (s *TicketStore) List() []Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Ticket, len(s.tickets))
	copy(result, s.tickets)
	return result
}

func (s *TicketStore) GetByID(id int) (Ticket, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, t := range s.tickets {
		if t.ID == id {
			return t, true
		}
	}
	return Ticket{}, false
}
