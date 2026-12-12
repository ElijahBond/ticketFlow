package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexedwards/argon2id"
)

type DemoAccount struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	displayName string
}

func (s Service) PrepareDemoAccounts(ctx context.Context) ([]DemoAccount, error) {
	accounts := []DemoAccount{
		{Email: "a@example.com", Password: "a", Role: "artist", displayName: "Демо-артист"},
		{Email: "b@example.com", Password: "b", Role: "buyer", displayName: "Демо-покупатель"},
	}
	ready := make([]DemoAccount, 0, len(accounts))

	for _, account := range accounts {
		user, err := s.repo.GetUserByEmail(ctx, account.Email)
		if errors.Is(err, errUserNotFound) {
			err = s.Register(ctx, account.displayName, account.Email, account.Password, account.Role)
			if err == nil {
				ready = append(ready, account)
				continue
			}
			if !errors.Is(err, errEmailAlreadyRegistered) {
				return nil, fmt.Errorf("create demo account: %w", err)
			}
			user, err = s.repo.GetUserByEmail(ctx, account.Email)
		}
		if err != nil {
			return nil, fmt.Errorf("read demo account: %w", err)
		}
		if user.Role != account.Role {
			continue
		}

		matches, err := argon2id.ComparePasswordAndHash(account.Password, user.Password_hash)
		if err == nil && matches {
			ready = append(ready, account)
		}
	}

	return ready, nil
}
