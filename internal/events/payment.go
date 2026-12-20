package events

const (
	PaymentRequestedTopic = "payment.requested"
	PaymentResultTopic    = "payment.result"
)

type PaymentRequested struct {
	OrderID       int64 `json:"order_id"`
	UserID        int64 `json:"user_id"`
	AmountKopecks int64 `json:"amount_kopecks"`
}

func (e PaymentRequested) OrderKey() int64 { return e.OrderID }

type PaymentResult struct {
	OrderID   int64 `json:"order_id"`
	Succeeded bool  `json:"succeeded"`
}

func (e PaymentResult) OrderKey() int64 { return e.OrderID }
