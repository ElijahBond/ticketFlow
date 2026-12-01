package events

import "time"

type Event struct {
	ID           int       `json:"id"`
	CreatorID    int       `json:"creator_id"`
	Name         string    `json:"name"`
	StartsAt     time.Time `json:"starts_at"`
	SeatPriceCop int       `json:"seat_price_cop"`
}
