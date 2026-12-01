package main

import (
	"net/http"
	"ticketFlow/internal/events"
	"ticketFlow/internal/users"
)

func newRouter(users *users.Handler, events *events.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/login", users.LoginHandler())
	mux.HandleFunc("/register", users.RegisterHandler())

	mux.HandleFunc("/events", events.ListEvents())

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return mux
}
