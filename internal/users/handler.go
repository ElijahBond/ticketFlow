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

type registerRequest struct {
	Display_name string `json:"display_name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Role         string `json:"role"`
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h Handler) RegisterHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		err = h.service.Login(r.Context(), req.Email, req.Password)

		if errors.Is(err, errInvalidCredentials) {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
