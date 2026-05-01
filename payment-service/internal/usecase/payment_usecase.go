package usecase

import (
	"context"
	"fmt"
	"payment_service/internal/domain"
	"time"
)

type PaymentUseCase interface {
	ProcessPayment(ctx context.Context, orderID string, amount int64) (*domain.Payment, error)
	ListPayments(ctx context.Context, min, max int64) ([]*domain.Payment, error)
}

type paymentUseCase struct {
	repo domain.PaymentRepository
}

func NewPaymentUseCase(repo domain.PaymentRepository) PaymentUseCase {
	return &paymentUseCase{repo: repo}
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
	_ = u.repo.Save(payment)
	return payment, nil
}

func (u *paymentUseCase) ListPayments(ctx context.Context, min, max int64) ([]*domain.Payment, error) {
	if min != 0 && max != 0 && min > max {
		return nil, fmt.Errorf("invalid amount range")
	}
	return u.repo.FindByAmountRange(min, max)
}
