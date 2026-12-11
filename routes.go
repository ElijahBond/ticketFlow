package main

import (
	"encoding/json"
	"net/http"
	"ticketFlow/internal/booking"
	"ticketFlow/internal/events"
	"ticketFlow/internal/middleware"
	"ticketFlow/internal/payments"
	"ticketFlow/internal/users"
)

func newRouter(userHandler *users.Handler,
	events *events.Handler,
	booking *booking.Handler,
	payments *payments.Handler,
	auth *middleware.AuthMiddleware,
	demoAccounts []users.DemoAccount) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", userHandler.LoginHandler())
	mux.HandleFunc("POST /register", userHandler.RegisterHandler())
	mux.Handle("GET /me", auth.Auth(http.HandlerFunc(currentSession)))
	mux.HandleFunc("GET /demo-accounts", users.DemoAccountsHandler(demoAccounts))

	mux.HandleFunc("GET /events", events.ListEvents())
	mux.HandleFunc("GET /events/{id}/seats", events.ListSeatsByEvent())
	mux.Handle("POST /events", auth.Auth(events.CreateEvent()))

	mux.Handle("POST /bookings", auth.Auth(booking.CreateBooking()))
	mux.Handle("POST /bookings/{id}/payment-attempts", auth.Auth(payments.CreatePaymentAttempt()))
	mux.Handle("GET /bookings/{id}/payment-status", auth.Auth(payments.GetBookingPaymentStatus()))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return mux
}

func currentSession(w http.ResponseWriter, r *http.Request) {
	id, role, ok := middleware.GetFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(struct {
		ID   int    `json:"id"`
		Role string `json:"role"`
	}{ID: id, Role: role})
}
