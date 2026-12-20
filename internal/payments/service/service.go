package service

import (
	"context"
	"errors"

	"homework4/internal/events"
	"homework4/internal/payments/model"
)

type repository interface {
	CreateAccount(ctx context.Context, userID int64) (model.Account, error)
	TopUpAccount(ctx context.Context, userID, amountKopecks int64) (model.Account, error)
	Balance(ctx context.Context, userID int64) (model.Account, error)
	ProcessPayment(ctx context.Context, request events.PaymentRequested) error
}

type Service struct {
	repo repository
}

func New(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateAccount(ctx context.Context, userID int64) (model.Account, error) {
	return s.repo.CreateAccount(ctx, userID)
}

func (s *Service) TopUpAccount(ctx context.Context, userID, amountKopecks int64) (model.Account, error) {
	if amountKopecks <= 0 {
		return model.Account{}, model.ErrInvalidAmount
	}
	return s.repo.TopUpAccount(ctx, userID, amountKopecks)
}

func (s *Service) Balance(ctx context.Context, userID int64) (model.Account, error) {
	return s.repo.Balance(ctx, userID)
}

func (s *Service) ProcessPayment(ctx context.Context, request events.PaymentRequested) error {
	if request.OrderID <= 0 || request.UserID <= 0 || request.AmountKopecks <= 0 {
		return errors.New("payment request requires positive order ID, user ID and amount")
	}
	return s.repo.ProcessPayment(ctx, request)
}
