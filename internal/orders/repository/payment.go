package repository

import (
	"context"
	"fmt"

	"homework4/internal/events"

	"github.com/jackc/pgx/v5"
)

func (r *Postgres) PendingOutbox(ctx context.Context) ([]events.PaymentRequested, error) {
	rows, err := r.db.Query(ctx, `
		SELECT outbox.order_id, orders.user_id, orders.amount_kopecks
		FROM outbox JOIN orders ON orders.id = outbox.order_id
		WHERE outbox.published_at IS NULL
		ORDER BY outbox.order_id
		LIMIT 32
	`)
	if err != nil {
		return nil, fmt.Errorf("query payment requests: %w", err)
	}
	requests, err := pgx.CollectRows(rows, pgx.RowToStructByName[events.PaymentRequested])
	if err != nil {
		return nil, fmt.Errorf("read payment requests: %w", err)
	}
	return requests, nil
}

func (r *Postgres) MarkPublished(ctx context.Context, orderID int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE outbox SET published_at = now() WHERE order_id = $1 AND published_at IS NULL
	`, orderID)
	if err != nil {
		return fmt.Errorf("mark payment request for order %d published: %w", orderID, err)
	}
	return nil
}

func (r *Postgres) ApplyPaymentResult(ctx context.Context, orderID int64, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE orders SET status = $2 WHERE id = $1 AND status = 'NEW'
	`, orderID, status)
	if err != nil {
		return fmt.Errorf("update payment status for order %d: %w", orderID, err)
	}
	return nil
}
