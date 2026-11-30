package main

import (
	"encoding/json"
	"net/http"

	"github.com/alexedwards/argon2id"
)

type registerRequest struct {
	Display_name string `json:"display_name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Role         string `json:"role"`
}

func newRouter() *http.ServeMux {
	mux := http.NewServeMux()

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

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST method allowed", http.StatusMethodNotAllowed)
			return
		}

		var req registerRequest
		err := json.NewDecoder(r.Body).Decode(&req)

		if err != nil ||
			req.Display_name == "" ||
			req.Email == "" ||
			req.Password == "" ||
			(req.Role != "buyer" && req.Role != "artist") {
			http.Error(w, "Invalid registration data", http.StatusBadRequest)
			return
		}

		_, err = argon2id.CreateHash(req.Password, argon2id.DefaultParams)

		if err != nil {
			http.Error(w, "Bad password", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	})

	return mux
}
