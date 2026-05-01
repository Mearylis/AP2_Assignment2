package repository

import (
	"payment_service/internal/domain"
	"sync"
)

type inMemoryPaymentRepo struct {
	mu       sync.RWMutex
	payments []*domain.Payment
}

func NewPaymentRepository() domain.PaymentRepository {
	return &inMemoryPaymentRepo{
		payments: make([]*domain.Payment, 0),
	}
}

func (r *inMemoryPaymentRepo) Save(payment *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.payments = append(r.payments, payment)
	return nil
}

func (r *inMemoryPaymentRepo) FindByAmountRange(min, max int64) ([]*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.Payment
	for _, p := range r.payments {
		if (min == 0 || p.Amount >= min) && (max == 0 || p.Amount <= max) {
			result = append(result, p)
		}
	}
	return result, nil
}
