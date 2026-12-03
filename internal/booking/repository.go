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
	WHERE seat_id = $1 AND expires_at <= CURRENT_TIMESTAMP AND status = 'active';`

	sqlCreate := `INSERT INTO bookings (seat_id, buyer_id,status, expires_at)
	VALUES ($1, $2, 'active', CURRENT_TIMESTAMP + INTERVAL '10 minutes')
	RETURNING id, expires_at;`

	var b Booking

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Booking{}, fmt.Errorf("begin transaction error: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, sqlUpdate, seatID)
	if err != nil {
		return Booking{}, fmt.Errorf("exec transaction error: %w", err)
	}

	b.BuyerID = buyerID
	b.SeatID = seatID
	b.Status = "active"

	err = tx.QueryRow(ctx, sqlCreate, seatID, buyerID).Scan(&b.ID, &b.ExpiresAt)
	var pgErr *pgconn.PgError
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
