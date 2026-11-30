package main

import (
	"encoding/json"
	"net/http"
	"ticketFlow/internal/users"
)

func newRouter(users *users.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/login", users.LoginHandler())
	mux.HandleFunc("/register", users.RegisterHandler())

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Only get method allowed", http.StatusMethodNotAllowed)
			return
		}

		events := []string{}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(events)
	})

	return mux
}
