package payments

import (
	"errors"
	"time"
)

type PaymentAttempt struct {
	ID             int       `json:"id"`
	BookingID      int       `json:"booking_id"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	IdempotencyKey string    `json:"idempotency_key"`
}

type BookingPaymentStatus struct {
	BookingID    int                   `json:"booking_id"`
	BookingState string                `json:"booking_status"`
	ExpiresAt    time.Time             `json:"expires_at"`
	EventID      int                   `json:"event_id"`
	EventName    string                `json:"event_name"`
	StartsAt     time.Time             `json:"starts_at"`
	SeatNumber   int                   `json:"seat_number"`
	SeatPriceCop int                   `json:"seat_price_cop"`
	Attempt      *PaymentStatusAttempt `json:"attempt"`
	TicketID     *int                  `json:"ticket_id"`
}

type PaymentStatusAttempt struct {
	ID       int    `json:"id"`
	Status   string `json:"status"`
	Retrying bool   `json:"retrying"`
}

var ErrBookingNotFound error = errors.New("booking not found")
var ErrAnotherUser error = errors.New("another user try booking")
var ErrPaymentNotFound error = errors.New("payment not found")
var ErrAlreadyCheckingPayment error = errors.New("already checking payment")

var ErrPayedAttempt error = errors.New("already payed attempt")
var ErrExpiredAttempt error = errors.New("expired attempt")

var ErrInvalidRole error = errors.New("invalid role")
var ErrInvalidUserID error = errors.New("invalid userID")
var ErrInvalidPaymentInfo error = errors.New("invalid payment info")
