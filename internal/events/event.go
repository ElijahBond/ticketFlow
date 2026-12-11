package events

import (
	"errors"
	"time"
)

type Event struct {
	ID           int       `json:"id"`
	CreatorID    int       `json:"creator_id"`
	Name         string    `json:"name"`
	StartsAt     time.Time `json:"starts_at"`
	SeatPriceCop int       `json:"seat_price_cop"`
}

type EventData struct {
	Name         string    `json:"name"`
	StartsAt     time.Time `json:"starts_at"`
	SeatPriceCop int       `json:"seat_price_cop"`
	SeatsAmount  int       `json:"seats_amount"`
}

type Seat struct {
	ID      int    `json:"id"`
	EventID int    `json:"event_id"`
	Number  int    `json:"number"`
	Status  string `json:"status"`
}

var errEventNotFound error = errors.New("event not found")
var errCountSeats error = errors.New("count seats must be from 1 to 1000")
var errBadEventInfo error = errors.New("incorreсt event info")
var errInvalidRole error = errors.New("invalid role for creating event")
