package simulator

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s Service) ProcessPayment(ctx context.Context, attemptID int64) (newStatus string, err error) {
	// ищем существующий
	status, err := s.repo.GetResult(ctx, attemptID)
	// если есть, возвращаем
	if err == nil {
		return status, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	// вычисляем результат и записываем в БД
	if attemptID%2 == 0 {
		status = "success"
	} else {
		status = "denied"
	}

	newStatus, err = s.repo.SavePayment(ctx, attemptID, status)
	if err != nil {
		return "", err
	}

	return newStatus, nil
}
