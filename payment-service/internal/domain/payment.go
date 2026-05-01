package domain

import "time"

type Payment struct {
	TransactionID string
	OrderID       string
	Amount        int64
	Status        string
	ProcessedAt   time.Time
}

type PaymentRepository interface {
	Save(payment *Payment) error
	FindByAmountRange(min, max int64) ([]*Payment, error)
}
