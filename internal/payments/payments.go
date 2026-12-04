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

var ErrBookingNotFound error = errors.New("booking not found")
var ErrAnotherUser error = errors.New("another user try booking")
var ErrPaymentNotFound error = errors.New("payment not found")
var ErrAlreadyCheckingPayment error = errors.New("already checking payment")

var ErrPayedAttempt error = errors.New("already payed attempt")
var ErrExpiredAttempt error = errors.New("expired attempt")

var ErrInvalidRole error = errors.New("invalid role")
var ErrInvalidUserID error = errors.New("invalid userID")
var ErrInvalidPaymentInfo error = errors.New("invalid payment info")
