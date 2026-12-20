package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type paymentResultService interface {
	ApplyPaymentResult(ctx context.Context, orderID int64, succeeded bool) error
}

func PaymentResult(service paymentResultService) func(context.Context, []byte) error {
	return func(ctx context.Context, payload []byte) error {
		var result struct {
			OrderID   int64 `json:"order_id"`
			Succeeded *bool `json:"succeeded"`
		}
		if err := json.Unmarshal(payload, &result); err != nil {
			return fmt.Errorf("decode payment result: %w", err)
		}
		if result.Succeeded == nil {
			return errors.New("payment result requires succeeded")
		}
		return service.ApplyPaymentResult(ctx, result.OrderID, *result.Succeeded)
	}
}
