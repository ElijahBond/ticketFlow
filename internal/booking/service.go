package booking

import (
	"context"
	"errors"
	"fmt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s Service) CreateBooking(ctx context.Context, userID, seatID int, role string) (Booking, error) {
	if role != "buyer" {
		return Booking{}, ErrInvalidRole
	}

	if userID <= 0 {
		return Booking{}, ErrInvalidUserID
	}

	if seatID <= 0 {
		return Booking{}, ErrInvalidSeatID
	}

	booking, err := s.repo.CreateBooking(ctx, seatID, userID)
	if err != nil {
		if errors.Is(err, ErrSeatIsNotFree) {
			return Booking{}, ErrSeatIsNotFree
		}

		return Booking{}, fmt.Errorf("creating booking error: %w", err)
	}

	return booking, nil
}
