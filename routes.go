package main

import (
	"net/http"
	"ticketFlow/internal/events"
	"ticketFlow/internal/users"
)

func newRouter(users *users.Handler, events *events.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", users.LoginHandler())
	mux.HandleFunc("POST /register", users.RegisterHandler())

	mux.HandleFunc("GET /events", events.ListEvents())
	mux.HandleFunc("GET /events/{id}/seats", events.ListSeatsByEvent())

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return mux
}
