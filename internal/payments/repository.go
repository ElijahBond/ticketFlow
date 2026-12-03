package payments

import (
	"context"
	"errors"
	"fmt"
	"ticketFlow/internal/booking"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r Repository) CreatePayment(ctx context.Context, bookingId, userID int, idempotencyKey string) (PaymentAttempt, error) {
	sqlSearchBooking := `SELECT buyer_id, status, expires_at
    FROM bookings WHERE id = $1
    FOR UPDATE;`

	sqlIdempotency := `SELECT id, status,created_at
	FROM payment_attempts
	WHERE  booking_id = $1 AND idempotency_key = $2;`

	sqlInsertPayment := `INSERT INTO payment_attempts (created_at, booking_id, status, idempotency_key)
	VALUES ($1, $2, 'pending', $3)
	RETURNING id, status, created_at;`

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("payment transaction error: %w", err)
	}
	defer tx.Rollback(ctx)

	var b booking.Booking
	err = tx.QueryRow(ctx, sqlSearchBooking, bookingId).Scan(&b.BuyerID, &b.Status, &b.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PaymentAttempt{}, ErrBookingNotFound
		}
		return PaymentAttempt{}, fmt.Errorf("search booking: %w", err)
	}

	if userID != b.BuyerID {
		return PaymentAttempt{}, ErrAnotherUser
	}

	var p PaymentAttempt
	p.BookingID = bookingId
	p.IdempotencyKey = idempotencyKey

	err = tx.QueryRow(ctx, sqlIdempotency, bookingId, idempotencyKey).Scan(&p.ID, &p.Status, &p.CreatedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return PaymentAttempt{}, fmt.Errorf("find payment attempt error: %w", err)
	}

	if err == nil {
		return p, nil
	}

	var timeNow time.Time
	err = tx.QueryRow(ctx, "SELECT clock_timestamp();").Scan(&timeNow)
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("DB error: %w", err)
	}

	if b.Status == "paid" {
		return PaymentAttempt{}, ErrPayedAttempt
	}

	if !b.ExpiresAt.After(timeNow) || b.Status == "expired" {
		return PaymentAttempt{}, ErrExpiredAttempt
	}

	var pgErr *pgconn.PgError
	err = tx.QueryRow(ctx, sqlInsertPayment, timeNow, bookingId, idempotencyKey).Scan(&p.ID, &p.Status, &p.CreatedAt)
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "payment_attempts_pending_attempts" {
			return PaymentAttempt{}, ErrAlreadyCheckingPayment
		}
		return PaymentAttempt{}, fmt.Errorf("inserting payment attempt error: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("commit transaction error: %w", err)

	}

	return p, nil
}
