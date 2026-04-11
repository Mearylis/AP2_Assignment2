package domain

import "time"

type Payment struct {
	TransactionID string
	OrderID       string
	Amount        int64
	Status        string
	ProcessedAt   time.Time
}
