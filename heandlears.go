package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"github.com/go-chi/chi/v5"
)

type App struct {
	store *TicketStore
}

func NewApp(store *TicketStore) *App {
	return &App{store: store}
}

func (a *App) HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) CreateTicketHandler(w http.ResponseWriter, r *http.Request) {
    var req TicketCreateRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
        return
    }

    ticket := Ticket{
        Title:       req.Title,
        Description: req.Description,
    }

    if req.UseAI {
        aiResult := analyzeTicket(req.Title, req.Description)
        ticket.Category = aiResult.Category
        ticket.Priority = aiResult.Priority
        ticket.AISummary = aiResult.AISummary
        ticket.AISuggestedReply = aiResult.AISuggestedReply
    }

    created := a.store.Create(ticket)
    writeJSON(w, http.StatusCreated, created)
}

func (a *App) ListTicketsHandler(w http.ResponseWriter, r *http.Request) {
	tickets := a.store.List()
	writeJSON(w, http.StatusOK, tickets)
}

func (a *App) GetTicketHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	ticket, found := a.store.GetByID(id)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ticket not found"})
		return
	}

	writeJSON(w, http.StatusOK, ticket)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}
