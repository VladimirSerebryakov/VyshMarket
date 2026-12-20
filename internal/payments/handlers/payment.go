package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"homework4/internal/events"
)

type paymentRequestService interface {
	ProcessPayment(ctx context.Context, request events.PaymentRequested) error
}

func PaymentRequest(service paymentRequestService) func(context.Context, []byte) error {
	return func(ctx context.Context, payload []byte) error {
		var request events.PaymentRequested
		if err := json.Unmarshal(payload, &request); err != nil {
			return fmt.Errorf("decode payment request: %w", err)
		}
		return service.ProcessPayment(ctx, request)
	}
}
