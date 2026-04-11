package usecase

import (
	"context"
	"fmt"
	"order_service/internal/domain"
	pb "github.com/Mearylis/gen-repo/payment"
	"time"
)

type PaymentClient interface {
	ProcessPayment(ctx context.Context, orderID string, amount int64) (*pb.PaymentResponse, error)
}

type OrderUseCase interface {
	CreateOrder(ctx context.Context, customerID, itemName string, amount int64) (*domain.Order, error)
	GetUpdatesChannel() chan domain.OrderStatusUpdate
}

type orderUseCase struct {
	paymentClient PaymentClient
	updatesChan   chan domain.OrderStatusUpdate
}

func NewOrderUseCase(paymentClient PaymentClient) OrderUseCase {
	return &orderUseCase{
		paymentClient: paymentClient,
		updatesChan:   make(chan domain.OrderStatusUpdate, 100),
	}
}

func (u *orderUseCase) GetUpdatesChannel() chan domain.OrderStatusUpdate {
	return u.updatesChan
}

func (u *orderUseCase) CreateOrder(ctx context.Context, customerID, itemName string, amount int64) (*domain.Order, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("invalid amount")
	}

	order := &domain.Order{
		ID:         fmt.Sprintf("ord-%d", time.Now().Unix()),
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     "PENDING",
		CreatedAt:  time.Now(),
	}

	u.publishUpdate(order)

	// Call Payment Service
	resp, err := u.paymentClient.ProcessPayment(ctx, order.ID, order.Amount)
	if err != nil {
		order.Status = "FAILED"
		u.publishUpdate(order)
		return order, err
	}

	if resp.Status == "SUCCESS" {
		order.Status = "PAID"
	} else {
		order.Status = "FAILED"
	}
	
	u.publishUpdate(order)

	// Simulate streaming real-time status progressions
	go func(o domain.Order) {
		time.Sleep(2 * time.Second)
		if o.Status == "PAID" {
			o.Status = "SHIPPED"
			u.publishUpdate(&o)

			time.Sleep(2 * time.Second)
			o.Status = "DELIVERED"
			u.publishUpdate(&o)
		}
	}(*order)

	return order, nil
}

func (u *orderUseCase) publishUpdate(order *domain.Order) {
	update := domain.OrderStatusUpdate{
		OrderID:   order.ID,
		Status:    order.Status,
		UpdatedAt: time.Now(),
		Order:     *order,
	}
	
	select {
	case u.updatesChan <- update:
	default:
		fmt.Printf("Warning: channel full, dropped update\\n")
	}
}
