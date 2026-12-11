package payments

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"ticketFlow/internal/booking"
	"ticketFlow/internal/tickets"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	paymentsRepo *Repository
	bookingRepo  *booking.Repository
	ticketsRepo  *tickets.Repository
	paymentReady chan<- struct{}
}

func NewService(
	repo *Repository,
	booking *booking.Repository,
	paymentReady chan<- struct{},
) *Service {
	return &Service{paymentsRepo: repo, bookingRepo: booking, ticketsRepo: tickets.NewRepository(), paymentReady: paymentReady}
}

func (s Service) GetBookingPaymentStatus(ctx context.Context, bookingID, userID int, role string) (BookingPaymentStatus, error) {
	if role != "buyer" {
		return BookingPaymentStatus{}, ErrInvalidRole
	}
	if bookingID <= 0 || userID <= 0 {
		return BookingPaymentStatus{}, ErrInvalidPaymentInfo
	}

	return s.paymentsRepo.GetBookingPaymentStatus(ctx, bookingID, userID)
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

	payment, created, err := s.paymentsRepo.CreatePayment(ctx, bookingID, userID, idempotencyKey)
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("create payment error: %w", err)
	}
	if created {
		// A full channel already means the worker has a wake-up waiting.
		select {
		case s.paymentReady <- struct{}{}:
		default:
		}
	}

	return payment, nil
}

func (s Service) ApplyPaymentResult(
	ctx context.Context,
	attemptID int,
	newPaymentStatus string) error {
	tx, err := s.paymentsRepo.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("apply payment result: %w", err)
	}
	defer tx.Rollback(ctx)

	bookingID, err := s.paymentsRepo.GetBookingID(ctx, tx, attemptID)
	if err != nil {
		return err
	}

	bookingStatus, _, err := s.bookingRepo.GetBooking(ctx, tx, bookingID)
	if err != nil {
		return err
	}

	changed, err := s.paymentsRepo.UpdatePaymentStatus(ctx, tx, attemptID, newPaymentStatus)
	if err != nil {
		return err
	}

	if !changed {
		return nil
	}

	if bookingStatus != "active" {
		return errors.New("unexpected booking status")
	}

	if newPaymentStatus == "denied" {
		err := s.bookingRepo.SetExpiredByTime(ctx, tx, bookingID)
		if err != nil {
			return err
		}
		err = tx.Commit(ctx)
		if err != nil {
			return err
		}
		return nil
	}

	if newPaymentStatus != "success" {
		return nil
	}

	_, err = s.bookingRepo.MarkPaid(ctx, tx, bookingID)
	if err != nil {
		return err
	}

	_, err = s.ticketsRepo.CreateTicket(ctx, tx, bookingID)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)

	return err
}
