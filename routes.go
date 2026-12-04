package main

import (
	"net/http"
	"ticketFlow/internal/booking"
	"ticketFlow/internal/events"
	"ticketFlow/internal/middleware"
	"ticketFlow/internal/payments"
	"ticketFlow/internal/users"
)

func newRouter(users *users.Handler,
	events *events.Handler,
	booking *booking.Handler,
	payments *payments.Handler,
	auth *middleware.AuthMiddleware) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", users.LoginHandler())
	mux.HandleFunc("POST /register", users.RegisterHandler())

	mux.HandleFunc("GET /events", events.ListEvents())
	mux.HandleFunc("GET /events/{id}/seats", events.ListSeatsByEvent())
	mux.Handle("POST /events", auth.Auth(events.CreateEvent()))

	mux.Handle("POST /bookings", auth.Auth(booking.CreateBooking()))
	mux.Handle("POST /bookings/{id}/payment-attempts", auth.Auth(payments.CreatePaymentAttempt()))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return mux
}
