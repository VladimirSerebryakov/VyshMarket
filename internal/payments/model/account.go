package model

import "errors"

var (
	ErrAccountExists   = errors.New("account already exists")
	ErrAccountNotFound = errors.New("account not found")
	ErrBalanceOverflow = errors.New("balance exceeds bigint range")
	ErrInvalidAmount   = errors.New("top-up amount must be positive")
)

type Account struct {
	UserID         int64 `json:"user_id"`
	BalanceKopecks int64 `json:"balance_kopecks"`
}
