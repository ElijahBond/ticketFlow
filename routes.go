package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type registerRequest struct {
	Display_name string `json:"display_name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Role         string `json:"role"`
}

func newRouter(pool *pgxpool.Pool) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only post method allowed", http.StatusMethodNotAllowed)
			return
		}

		var req registerRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil || req.Email == "" || req.Password == "" {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		var passHash string
		err = pool.QueryRow(r.Context(), "SELECT password_hash FROM users WHERE email = $1", req.Email).Scan(&passHash)

		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		match, err := argon2id.ComparePasswordAndHash(req.Password, passHash)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if !match {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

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

		hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)

		if err != nil {
			http.Error(w, "Bad password", http.StatusInternalServerError)
			return
		}

		_, err = pool.Exec(r.Context(), "INSERT INTO users (display_name, email, password_hash, role) VALUES ($1,$2,$3,$4)", req.Display_name, req.Email, hash, req.Role)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_email_key" {
			http.Error(w, "Email already registered", http.StatusConflict)
			return
		}

		if err != nil {
			http.Error(w, "Inserting error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)

	})

	return mux
}
