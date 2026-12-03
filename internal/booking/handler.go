package booking

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"ticketFlow/internal/middleware"
	"time"
)

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{s: s}
}

type idExpResponse struct {
	ID        int       `json:"id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Request struct {
	SeatID int `json:"seat_id"`
}

func (h Handler) CreateBooking() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var response Request

		err := json.NewDecoder(r.Body).Decode(&response)
		if err != nil {
			log.Println(err.Error())
			http.Error(w, "Invalid seat id", http.StatusBadRequest)
			return
		}

		userID, role, ok := middleware.GetFromContext(r.Context())
		if !ok {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		b, err := h.s.CreateBooking(r.Context(), userID, response.SeatID, role)
		if err != nil {
			if errors.Is(err, ErrInvalidRole) {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}

			if errors.Is(err, ErrInvalidSeatID) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			if errors.Is(err, ErrSeatNotFound) {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}

			if errors.Is(err, ErrSeatIsNotFree) {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}

			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)

		resp := idExpResponse{ID: b.ID, ExpiresAt: b.ExpiresAt}
		if err = json.NewEncoder(w).Encode(&resp); err != nil {
			log.Println(err.Error())
		}
	}
}
