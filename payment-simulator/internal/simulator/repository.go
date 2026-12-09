package simulator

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

func (r Repository) GetResult(ctx context.Context, attemptID int64) (status string, err error) {
	sql := `SELECT status FROM payments_results WHERE attempt_id = $1;`

	err = r.pool.QueryRow(ctx, sql, attemptID).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("get status payment attempt: %w", err)
		}

		return "", fmt.Errorf("get result: %w", err)
	}

	return status, nil
}

func (r Repository) SavePayment(ctx context.Context, attemptID int64, status string) (newStatus string, err error) {
	sql := `INSERT INTO payments_results (attempt_id, status)
	VALUES ($1, $2)
	ON CONFLICT (attempt_id) DO NOTHING
	RETURNING status;`

	err = r.pool.QueryRow(ctx, sql, attemptID, status).Scan(&newStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		currentStatus, err := r.GetResult(ctx, attemptID)
		if err != nil {
			return "", err
		}

		return currentStatus, nil
	}

	if err != nil {
		return "", fmt.Errorf("save payment: %w", err)
	}

	return newStatus, nil
}
