package model

import "errors"

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrInvalidAmount      = errors.New("order amount must be positive")
	ErrInvalidDescription = errors.New("invalid order description")
)

type Order struct {
	ID            int64  `json:"id"`
	UserID        int64  `json:"user_id"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Description   string `json:"description"`
	Status        string `json:"status"`
}

type OrderStatus struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}
