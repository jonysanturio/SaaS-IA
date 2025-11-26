package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
) 

func main() {
	store := NewTicketStore()
	app := NewApp(store)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", app.HealthHandler)
	r.Post("/tickets", app.CreateTicketHandler)
	r.Get("/tickets", app.ListTicketsHandler)
	r.Get("/tickets/{id}", app.GetTicketHandler)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"message": "Support Tickets AI API",
			"health":  "/health",
			"tickets": "/tickets",
		})
	})
	

	log.Println("Support Tickets corriendo en http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}


