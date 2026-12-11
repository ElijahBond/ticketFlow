package payments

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

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h Handler) GetBookingPaymentStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		bookingID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || bookingID <= 0 {
			http.Error(w, "invalid booking id", http.StatusBadRequest)
			return
		}

		userID, role, ok := middleware.GetFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		result, err := h.service.GetBookingPaymentStatus(r.Context(), bookingID, userID, role)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidRole):
				http.Error(w, "buyer role required", http.StatusForbidden)
			case errors.Is(err, ErrInvalidPaymentInfo):
				http.Error(w, "invalid booking id", http.StatusBadRequest)
			case errors.Is(err, ErrBookingNotFound):
				http.Error(w, "booking not found", http.StatusNotFound)
			default:
				log.Println(err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			log.Printf("encode booking payment status: %v", err)
		}
	}
}

func (h Handler) CreatePaymentAttempt() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idemKey := r.Header.Get("Idempotency-Key")
		if idemKey == "" {
			http.Error(w, "Header Idempotency-Key necessary", http.StatusBadRequest)
			return
		}

		userID, role, ok := middleware.GetFromContext(r.Context())
		if !ok {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		bookingID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid booking id", http.StatusBadRequest)
			return
		}

		payment_attempt, err := h.service.CreatePaymentAttempt(r.Context(), userID, bookingID, role, idemKey)
		if err != nil {
			if errors.Is(err, ErrInvalidRole) {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}

			if errors.Is(err, ErrInvalidPaymentInfo) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			if errors.Is(err, ErrAnotherUser) {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}

			if errors.Is(err, ErrBookingNotFound) {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}

			if errors.Is(err, ErrPayedAttempt) ||
				errors.Is(err, ErrExpiredAttempt) ||
				errors.Is(err, ErrAlreadyCheckingPayment) {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}

			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err = json.NewEncoder(w).Encode(&payment_attempt); err != nil {
			log.Println("Encode error:", err)
			return
		}

	}
}
