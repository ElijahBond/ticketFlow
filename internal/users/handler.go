package users

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func DemoAccountsHandler(accounts []DemoAccount) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(accounts)
	}
}

func (h Handler) RegisterHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		err = h.service.Register(r.Context(), req.Display_name, req.Email, req.Password, req.Role)

		if errors.Is(err, errEmailAlreadyRegistered) {
			http.Error(w, "Email already registered", http.StatusConflict)
			return
		}

		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

func (h Handler) LoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req registerRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil || req.Email == "" || req.Password == "" {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		sessionID, err := h.service.Login(r.Context(), req.Email, req.Password)

		if errors.Is(err, errInvalidCredentials) {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		cookie := &http.Cookie{
			Name:     "ticketflow_session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400,
		}

		http.SetCookie(w, cookie)
		w.WriteHeader(http.StatusNoContent)
	}
}
