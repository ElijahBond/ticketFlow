package tickets

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r Repository) CreateTicket(ctx context.Context, tx pgx.Tx, bookingID int) (ticketID int, err error) {
	sql := `INSERT INTO tickets (booking_id) VALUES ($1) RETURNING id;`

	err = tx.QueryRow(ctx, sql, bookingID).Scan(&ticketID)
	if err != nil {
		return 0, fmt.Errorf("creating ticket error: %w", err)
	}

	return ticketID, nil
}
