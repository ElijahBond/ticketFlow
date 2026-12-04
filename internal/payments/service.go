package payments

import (
	"context"
	"fmt"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s Service) CreatePaymentAttempt(ctx context.Context,
	userID,
	bookingID int,
	role,
	idempotencyKey string) (PaymentAttempt, error) {
	if role != "buyer" {
		return PaymentAttempt{}, ErrInvalidRole
	}

	if userID <= 0 {
		return PaymentAttempt{}, ErrInvalidUserID
	}

	if bookingID <= 0 ||
		strings.TrimSpace(idempotencyKey) == "" {
		return PaymentAttempt{}, ErrInvalidPaymentInfo
	}

	payment, err := s.repo.CreatePayment(ctx, bookingID, userID, idempotencyKey)
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("create payment error: %w", err)
	}

	return payment, nil
}
