package usecase

import (
	"context"
	"fmt"
	"payment_service/internal/domain"
	"time"
)

type PaymentUseCase interface {
	ProcessPayment(ctx context.Context, orderID string, amount int64) (*domain.Payment, error)
}

type paymentUseCase struct{}

func NewPaymentUseCase() PaymentUseCase {
	return &paymentUseCase{}
}

func (u *paymentUseCase) ProcessPayment(ctx context.Context, orderID string, amount int64) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("invalid amount")
	}

	payment := &domain.Payment{
		TransactionID: fmt.Sprintf("txn-%s-%d", orderID, time.Now().Unix()),
		OrderID:       orderID,
		Amount:        amount,
		Status:        "SUCCESS",
		ProcessedAt:   time.Now(),
	}
	return payment, nil
}
