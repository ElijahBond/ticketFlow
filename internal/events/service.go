package events

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

var errCountSeats error = errors.New("count seats must be from 1 to 1000")
var errBadEventInfo error = errors.New("incorreсt event info")

func (s Service) CreateEvent(ctx context.Context, event Event, count int) (int, error) {
	if count <= 0 || count > 1000 {
		return 0, errCountSeats
	}

	if strings.TrimSpace(event.Name) == "" ||
		event.StartsAt.Before(time.Now()) ||
		event.SeatPriceCop < 100 ||
		event.SeatPriceCop%100 != 0 {
		return 0, errBadEventInfo
	}

	eventID, err := s.repo.CreateEvent(ctx, event, count)

	if err != nil {
		return 0, err
	}

	return eventID, nil
}

func (s Service) ListSeatsByEvent(ctx context.Context, id int) ([]Seat, error) {
	_, err := s.repo.GetEvent(ctx, id)

	if err != nil {
		return nil, err
	}

	seats, err := s.repo.ListSeatsByEvent(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("error seats by event: %w", err)
	}

	return seats, nil
}

func (s Service) ListEvents(ctx context.Context) ([]Event, error) {
	events, err := s.repo.ListEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("error list events: %w", err)
	}

	return events, nil
}
