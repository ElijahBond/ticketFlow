package events

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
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
