package events

type Seat struct {
	ID      int `json:"id"`
	EventID int `json:"event_id"`
	Number  int `json:"number"`
}
