package events

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"ticketFlow/internal/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h Handler) CreateEvent() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var ed EventData
		if err := json.NewDecoder(r.Body).Decode(&ed); err != nil {
			http.Error(w, "Invalid event info", http.StatusBadRequest)
			return
		}

		userID, role, ok := middleware.GetFromContext(r.Context())
		if !ok {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		var event Event
		event.Name = ed.Name
		event.StartsAt = ed.StartsAt
		event.SeatPriceCop = ed.SeatPriceCop

		eventID, err := h.service.CreateEvent(r.Context(), event, ed.SeatsAmount, userID, role)

		if err != nil {
			if errors.Is(err, errInvalidRole) {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}
			if errors.Is(err, errCountSeats) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if errors.Is(err, errBadEventInfo) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(map[string]int{"id": eventID}); err != nil {
			log.Println("encode event ID:", err)
		}
	}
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

		w.Header().Set("Cache-Control", "no-store")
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
