package repository

import (
	"context"
	"errors"
	"fmt"

	"homework4/internal/orders/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	db *pgxpool.Pool
}

func NewPostgres(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (r *Postgres) CreateWithOutbox(ctx context.Context, userID, amountKopecks int64, description string) (model.Order, error) {
	var order model.Order
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO orders (user_id, amount_kopecks, description)
			VALUES ($1, $2, $3)
			RETURNING id, user_id, amount_kopecks, description, status
		`, userID, amountKopecks, description).Scan(
			&order.ID, &order.UserID, &order.AmountKopecks, &order.Description, &order.Status,
		)
		if err != nil {
			return fmt.Errorf("insert order: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outbox (order_id) VALUES ($1)`, order.ID); err != nil {
			return fmt.Errorf("insert payment request into outbox: %w", err)
		}
		return nil
	})
	if err != nil {
		return model.Order{}, fmt.Errorf("create order: %w", err)
	}
	return order, nil
}

func (r *Postgres) ListOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, amount_kopecks, description, status
		FROM orders
		WHERE user_id = $1
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Order])
	if err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, nil
}

func (r *Postgres) Status(ctx context.Context, userID, orderID int64) (model.OrderStatus, error) {
	var status model.OrderStatus
	err := r.db.QueryRow(ctx, `
		SELECT id, status FROM orders WHERE user_id = $1 AND id = $2
	`, userID, orderID).Scan(&status.ID, &status.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.OrderStatus{}, model.ErrOrderNotFound
	}
	if err != nil {
		return model.OrderStatus{}, fmt.Errorf("read order status: %w", err)
	}
	return status, nil
}
