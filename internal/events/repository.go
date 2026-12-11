package events

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r Repository) CreateEvent(ctx context.Context, event Event, count int) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin create event transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	sql := `INSERT INTO events (creator_id, name, starts_at, seat_price_cop) 
			VALUES ($1,$2,$3,$4)
			RETURNING id;`

	var eventID int
	err = tx.QueryRow(ctx, sql, event.CreatorID, event.Name, event.StartsAt, event.SeatPriceCop).Scan(&eventID)
	if err != nil {
		return 0, fmt.Errorf("error creating event: %w", err)
	}

	sql = `INSERT INTO seats (event_id, number)
			SELECT $1, i
			FROM generate_series(1, $2) AS i;`

	_, err = tx.Exec(ctx, sql, eventID, count)

	if err != nil {
		return 0, fmt.Errorf("error creating seats on event: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit create event transaction: %w", err)
	}

	return eventID, nil
}

func (r Repository) GetEvent(ctx context.Context, id int) (Event, error) {
	sql := `
		SELECT id, creator_id, name, starts_at, seat_price_cop  
		FROM events
		WHERE id = $1
	`
	var e Event
	err := r.pool.QueryRow(ctx, sql, id).Scan(&e.ID, &e.CreatorID, &e.Name, &e.StartsAt, &e.SeatPriceCop)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, errEventNotFound
	}

	if err != nil {
		return e, fmt.Errorf("get event error: %w", err)
	}

	return e, nil

}

func (r Repository) ListSeatsByEvent(ctx context.Context, id int) ([]Seat, error) {
	sql := `
		SELECT s.id, s.event_id, s.number,
			CASE
				WHEN b.status = 'paid' THEN 'sold'
				WHEN b.status = 'active' AND (
					b.expires_at > statement_timestamp() OR EXISTS (
						SELECT 1 FROM payment_attempts p
						WHERE p.booking_id = b.id AND p.status = 'pending'
					)
				) THEN 'reserved'
				ELSE 'available'
			END
		FROM seats s
		LEFT JOIN bookings b ON b.seat_id = s.id AND b.status IN ('active', 'paid')
		WHERE s.event_id = $1
		ORDER BY s.number ASC
	`

	rows, err := r.pool.Query(ctx, sql, id)

	if err != nil {
		return nil, fmt.Errorf("seats by event error: %w", err)
	}

	defer rows.Close()

	seats := []Seat{}

	for rows.Next() {
		var s Seat

		err := rows.Scan(&s.ID, &s.EventID, &s.Number, &s.Status)
		if err != nil {
			return nil, err
		}

		seats = append(seats, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return seats, nil
}

func (r Repository) ListEvents(ctx context.Context) ([]Event, error) {
	sql := "SELECT id, creator_id, name, starts_at, seat_price_cop  FROM events"
	rows, err := r.pool.Query(ctx, sql)

	if err != nil {
		return nil, fmt.Errorf("list event error: %w", err)
	}

	defer rows.Close()

	events := []Event{}

	for rows.Next() {
		var e Event

		err := rows.Scan(&e.ID, &e.CreatorID, &e.Name, &e.StartsAt, &e.SeatPriceCop)

		if err != nil {
			return nil, err
		}

		events = append(events, e)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
