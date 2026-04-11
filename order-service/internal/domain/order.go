package domain

import "time"

type Order struct {
	ID         string
	CustomerID string
	ItemName   string
	Amount     int64
	Status     string
	CreatedAt  time.Time
}

type OrderStatusUpdate struct {
	OrderID   string
	Status    string
	UpdatedAt time.Time
	Order     Order
}
