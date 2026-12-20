package repository

import (
	"context"
	"errors"
	"fmt"

	"homework4/internal/payments/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	db *pgxpool.Pool
}

func NewPostgres(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (r *Postgres) CreateAccount(ctx context.Context, userID int64) (model.Account, error) {
	var account model.Account
	err := r.db.QueryRow(ctx, `
		INSERT INTO accounts (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
		RETURNING user_id, balance_kopecks
	`, userID).Scan(&account.UserID, &account.BalanceKopecks)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Account{}, model.ErrAccountExists
	}
	if err != nil {
		return model.Account{}, fmt.Errorf("create account: %w", err)
	}
	return account, nil
}

func (r *Postgres) TopUpAccount(ctx context.Context, userID, amountKopecks int64) (model.Account, error) {
	var account model.Account
	err := r.db.QueryRow(ctx, `
		UPDATE accounts
		SET balance_kopecks = balance_kopecks + $2
		WHERE user_id = $1
		RETURNING user_id, balance_kopecks
	`, userID, amountKopecks).Scan(&account.UserID, &account.BalanceKopecks)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Account{}, model.ErrAccountNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22003" {
			return model.Account{}, model.ErrBalanceOverflow
		}
		return model.Account{}, fmt.Errorf("top up account: %w", err)
	}
	return account, nil
}

func (r *Postgres) Balance(ctx context.Context, userID int64) (model.Account, error) {
	var account model.Account
	err := r.db.QueryRow(ctx, `
		SELECT user_id, balance_kopecks FROM accounts WHERE user_id = $1
	`, userID).Scan(&account.UserID, &account.BalanceKopecks)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Account{}, model.ErrAccountNotFound
	}
	if err != nil {
		return model.Account{}, fmt.Errorf("read account balance: %w", err)
	}
	return account, nil
}
