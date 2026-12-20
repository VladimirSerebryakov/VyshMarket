package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

type event interface {
	OrderKey() int64
}

type repository[T event] interface {
	PendingOutbox(ctx context.Context) ([]T, error)
	MarkPublished(ctx context.Context, orderID int64) error
}

type publisher interface {
	Publish(ctx context.Context, topic, key string, payload []byte) error
}

func Run[T event](ctx context.Context, repo repository[T], broker publisher, topic string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for ctx.Err() == nil {
		batchCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := publishBatch(batchCtx, repo, broker, topic)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "publish outbox", "topic", topic, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func publishBatch[T event](ctx context.Context, repo repository[T], broker publisher, topic string) error {
	events, err := repo.PendingOutbox(ctx)
	if err != nil {
		return err
	}
	for _, event := range events {
		payload, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("encode order %d: %w", event.OrderKey(), err)
		}
		key := strconv.FormatInt(event.OrderKey(), 10)
		if err := broker.Publish(ctx, topic, key, payload); err != nil {
			return fmt.Errorf("publish order %s: %w", key, err)
		}
		if err := repo.MarkPublished(ctx, event.OrderKey()); err != nil {
			return err
		}
	}
	return nil
}
