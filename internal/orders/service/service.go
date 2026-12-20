package service

import (
	"context"
	"errors"
	"strings"

	"homework4/internal/orders/model"
)

type repository interface {
	CreateWithOutbox(ctx context.Context, userID, amountKopecks int64, description string) (model.Order, error)
	ListOrders(ctx context.Context, userID int64) ([]model.Order, error)
	Status(ctx context.Context, userID, orderID int64) (model.OrderStatus, error)
	ApplyPaymentResult(ctx context.Context, orderID int64, status string) error
}

type Service struct {
	repo repository
}

func New(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateOrder(ctx context.Context, userID, amountKopecks int64, description *string) (model.Order, error) {
	if amountKopecks <= 0 {
		return model.Order{}, model.ErrInvalidAmount
	}
	if description == nil || strings.ContainsRune(*description, 0) {
		return model.Order{}, model.ErrInvalidDescription
	}
	return s.repo.CreateWithOutbox(ctx, userID, amountKopecks, *description)
}

func (s *Service) ListOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	return s.repo.ListOrders(ctx, userID)
}

func (s *Service) Status(ctx context.Context, userID, orderID int64) (model.OrderStatus, error) {
	return s.repo.Status(ctx, userID, orderID)
}

func (s *Service) ApplyPaymentResult(ctx context.Context, orderID int64, succeeded bool) error {
	if orderID <= 0 {
		return errors.New("payment result requires a positive order ID")
	}
	status := "CANCELLED"
	if succeeded {
		status = "FINISHED"
	}
	return s.repo.ApplyPaymentResult(ctx, orderID, status)
}
