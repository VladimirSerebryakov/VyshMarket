package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"homework4/internal/events"
	"homework4/internal/httpapi"
	"homework4/internal/kafka"
	"homework4/internal/orders/handlers"
	"homework4/internal/orders/repository"
	"homework4/internal/orders/service"
	"homework4/internal/outbox"
	"homework4/internal/postgres"

	"golang.org/x/sync/errgroup"
)

func main() {
	if err := run(); err != nil {
		slog.Error("orders service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx)
	if err != nil {
		return err
	}
	defer db.Close()

	broker, err := kafka.NewClient(os.Getenv("KAFKA_BROKERS"), "orders-payment-results", events.PaymentResultTopic)
	if err != nil {
		return err
	}
	defer broker.Close()

	repo := repository.NewPostgres(db)
	orders := service.New(repo)
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		broker.Consume(ctx, handlers.PaymentResult(orders))
		return nil
	})
	group.Go(func() error {
		outbox.Run(ctx, repo, broker, events.PaymentRequestedTopic)
		return nil
	})
	group.Go(func() error { return httpapi.Serve(ctx, handlers.New(orders)) })
	return group.Wait()
}
