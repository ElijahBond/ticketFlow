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

func (r Repository) GetUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.pool.QueryRow(ctx, "SELECT id, display_name, email, password_hash, role FROM users WHERE email = $1", email).Scan(&u.ID, &u.Display_name, &u.Email, &u.Password_hash, &u.Role)

	if errors.Is(err, pgx.ErrNoRows) {
		return u, errUserNotFound
	}

	if err != nil {
		return u, err
	}

	return u, nil
}
