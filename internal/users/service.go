package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexedwards/argon2id"
)

type Service struct {
	repo           *Repository
	sessionStorage *SessionStorage
}

func NewService(r *Repository, s *SessionStorage) *Service {
	return &Service{repo: r, sessionStorage: s}
}

func (s Service) ReadSessionFromRedis(ctx context.Context, sessionId string) (userID int, role string, err error) {
	sessionDataPtr, err := s.sessionStorage.ReadSession(ctx, sessionId)
	if err != nil {
		if errors.Is(err, ErrSessionNotExists) {
			return 0, "", ErrSessionNotExists
		}

		return 0, "", fmt.Errorf("error read session from redis: %w", err)
	}

	return sessionDataPtr.UserID, sessionDataPtr.Role, nil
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

func (s Service) Login(ctx context.Context, email, password string) (sessionID string, err error) {
	user, err := s.repo.GetUserByEmail(ctx, email)

	if errors.Is(err, errUserNotFound) {
		return "", errInvalidCredentials
	}

	if err != nil {
		return "", fmt.Errorf("internal error: %w", err)
	}

	match, err := argon2id.ComparePasswordAndHash(password, user.Password_hash)

	if err != nil {
		return "", fmt.Errorf("error comparing hash: %w", err)
	}

	if !match {
		return "", errInvalidCredentials
	}

	sessionID, err = s.sessionStorage.CreateSession(ctx, user.Role, user.ID)

	if err != nil {
		return "", fmt.Errorf("create session error: %w", err)
	}

	return sessionID, nil
}
