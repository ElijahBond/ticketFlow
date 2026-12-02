package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexedwards/argon2id"
)

type Service struct {
	repo *Repository
}

var errInvalidCredentials = errors.New("invalid email or password")

func NewService(r *Repository) *Service {
	return &Service{repo: r}
}

func (s Service) Register(ctx context.Context, name, email, password, role string) error {
	if role != "buyer" && role != "artist" {
		return errors.New("invalid role")
	}

	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)

	if err != nil {
		return fmt.Errorf("error creating hash: %w", err)
	}

	err = s.repo.Create(ctx, name, email, hash, role)

	if err != nil {
		return fmt.Errorf("register: %w", err)
	}

	return nil
}

func (s Service) Login(ctx context.Context, email, password string) (id int, role string, err error) {
	user, err := s.repo.GetUserByEmail(ctx, email)

	if errors.Is(err, errUserNotFound) {
		return 0, "", errInvalidCredentials
	}

	if err != nil {
		return 0, "", fmt.Errorf("internal error: %w", err)
	}

	match, err := argon2id.ComparePasswordAndHash(password, user.Password_hash)

	if err != nil {
		return 0, "", fmt.Errorf("error comparing hash: %w", err)
	}

	if !match {
		return 0, "", errInvalidCredentials
	}

	return user.ID, user.Role, nil
}
