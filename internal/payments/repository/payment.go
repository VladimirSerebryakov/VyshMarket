package repository

import (
	"context"
	"fmt"

	"homework4/internal/events"

	"github.com/jackc/pgx/v5"
)

func (r *Postgres) ProcessPayment(ctx context.Context, request events.PaymentRequested) error {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		inbox, err := tx.Exec(ctx, `
			INSERT INTO inbox (order_id) VALUES ($1) ON CONFLICT (order_id) DO NOTHING
		`, request.OrderID)
		if err != nil {
			return fmt.Errorf("insert payment into inbox: %w", err)
		}
		if inbox.RowsAffected() == 0 {
			return nil
		}

		debit, err := tx.Exec(ctx, `
			UPDATE accounts
			SET balance_kopecks = balance_kopecks - $2
			WHERE user_id = $1 AND balance_kopecks >= $2
		`, request.UserID, request.AmountKopecks)
		if err != nil {
			return fmt.Errorf("debit account: %w", err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO outbox (order_id, succeeded) VALUES ($1, $2)
		`, request.OrderID, debit.RowsAffected() == 1)
		if err != nil {
			return fmt.Errorf("insert payment result into outbox: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("process payment for order %d: %w", request.OrderID, err)
	}
	return nil
}

func (r *Postgres) PendingOutbox(ctx context.Context) ([]events.PaymentResult, error) {
	rows, err := r.db.Query(ctx, `
		SELECT order_id, succeeded FROM outbox
		WHERE published_at IS NULL
		ORDER BY order_id
		LIMIT 32
	`)
	if err != nil {
		return nil, fmt.Errorf("query payment results: %w", err)
	}
	results, err := pgx.CollectRows(rows, pgx.RowToStructByName[events.PaymentResult])
	if err != nil {
		return nil, fmt.Errorf("read payment results: %w", err)
	}
	return results, nil
}

func (r *Postgres) MarkPublished(ctx context.Context, orderID int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE outbox SET published_at = now() WHERE order_id = $1 AND published_at IS NULL
	`, orderID)
	if err != nil {
		return fmt.Errorf("mark payment result for order %d published: %w", orderID, err)
	}
	return nil
}
