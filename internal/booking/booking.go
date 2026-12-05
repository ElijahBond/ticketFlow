package booking

import (
	"errors"
	"time"
)

type Booking struct {
	ID        int       `json:"id"`
	SeatID    int       `json:"seat_id"`
	BuyerID   int       `json:"buyer_id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
}

var ErrSeatIsNotFree error = errors.New("seat is not free")
var ErrInvalidRole error = errors.New("invalid role")
var ErrInvalidUserID error = errors.New("invalid userID")
var ErrInvalidSeatID error = errors.New("invalid seatID")
var ErrSeatNotFound error = errors.New("seat not found")
var ErrBookingNotFound error = errors.New("booking not found")
