package booking

import (
	"context"
	"errors"
	"fmt"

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

func (r Repository) CreateBooking(ctx context.Context, seatID, buyerID int) (Booking, error) {
	sqlUpdate := `UPDATE bookings
	SET status = 'expired'
	WHERE seat_id = $1 AND expires_at <= clock_timestamp() AND status = 'active';`

	sqlCreate := `INSERT INTO bookings (seat_id, buyer_id,status, expires_at)
	VALUES ($1, $2, 'active', clock_timestamp() + INTERVAL '10 minutes')
	RETURNING id, expires_at;`

	sqlGetInfo := `SELECT id, status, expires_at
	FROM bookings
	WHERE status IN ('active', 'paid') AND seat_id = $1
	FOR UPDATE;`

	sqlPending := `SELECT EXISTS (
	SELECT 1 FROM payment_attempts 
	WHERE booking_id = $1 AND status = 'pending'
	);`

	var b Booking
	var pgErr *pgconn.PgError

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Booking{}, fmt.Errorf("begin transaction error: %w", err)
	}
	defer tx.Rollback(ctx)

	// получаю инфо брони
	err = tx.QueryRow(ctx, sqlGetInfo, seatID).Scan(&b.ID, &b.Status, &b.ExpiresAt)
	if !errors.Is(err, pgx.ErrNoRows) && err != nil {
		return Booking{}, fmt.Errorf("find booking error: %w", err)
	}

	if err == nil {
		var statusPending bool
		// получаю bool попытку оплаты со статусом pending
		err = tx.QueryRow(ctx, sqlPending, b.ID).Scan(&statusPending)
		if err != nil {
			return Booking{}, fmt.Errorf("check payment: %w", err)
		}

		if statusPending {
			return Booking{}, ErrSeatIsNotFree
		}

		// UPDATE на статус expired
		_, err = tx.Exec(ctx, sqlUpdate, seatID)
		if err != nil {
			return Booking{}, fmt.Errorf("exec transaction error: %w", err)
		}
	}

	b.BuyerID = buyerID
	b.SeatID = seatID
	b.Status = "active"

	// CREATE новую бронь
	err = tx.QueryRow(ctx, sqlCreate, seatID, buyerID).Scan(&b.ID, &b.ExpiresAt)

	if err != nil {
		if errors.As(err, &pgErr) &&
			pgErr.ConstraintName == "bookings_one_live_per_seat" &&
			pgErr.Code == "23505" {
			return Booking{}, ErrSeatIsNotFree
		}

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23503" &&
			pgErr.ConstraintName == "bookings_seat_id_fkey" {
			return Booking{}, ErrSeatNotFound
		}

		return Booking{}, fmt.Errorf("inserting DB error: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Booking{}, fmt.Errorf("commit transaction error: %w", err)
	}

	return b, nil
}
