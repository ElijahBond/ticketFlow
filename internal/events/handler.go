package events

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h Handler) ListSeatsByEvent() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		idInt, err := strconv.Atoi(id)

		if err != nil {
			http.Error(w, "ID must be number", http.StatusBadRequest)
			return
		}

		seats, err := h.service.ListSeatsByEvent(r.Context(), idInt)

		if errors.Is(err, errEventNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}

		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err = json.NewEncoder(w).Encode(seats); err != nil {
			log.Println("Encode error:", err)
			return
		}
	}
}

func (h Handler) ListEvents() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		events, err := h.service.ListEvents(r.Context())

		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err = json.NewEncoder(w).Encode(events); err != nil {
			log.Println("Encode error:", err)
			return
		}
	}
}
