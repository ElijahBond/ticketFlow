package users

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

var errUserNotFound = errors.New("user not found")
var errEmailAlreadyRegistered = errors.New("email already registered")

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r Repository) Create(ctx context.Context, displayName, email, passwordHash, role string) error {
	_, err := r.pool.Exec(ctx, "INSERT INTO users (display_name, email, password_hash, role) VALUES ($1,$2,$3,$4)", displayName, email, passwordHash, role)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "users_email_key" {
		return errEmailAlreadyRegistered
	}

	return err
}

func (r Repository) PasswordHashByEmail(ctx context.Context, email string) (string, error) {
	var passHash string
	err := r.pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", email).Scan(&passHash)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", errUserNotFound
	}

	if err != nil {
		return "", err
	}

	return passHash, nil
}
