package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type ListPaymentsUsecase interface {
	Execute(ctx context.Context, accountID string) ([]view.PaymentView, error)
}

type listPaymentsUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewListPaymentsUsecase(txManager repository.TransactionManager) ListPaymentsUsecase {
	return &listPaymentsUsecaseImpl{
		txManager: txManager,
	}
}

func (u *listPaymentsUsecaseImpl) Execute(ctx context.Context, accountID string) ([]view.PaymentView, error) {
	_, err := u.txManager.ReadOnlyUOW().AccountRepo().GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	payments, err := u.txManager.ReadOnlyUOW().PaymentRepo().ListByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}

	res := make([]view.PaymentView, 0, len(payments))
	for _, p := range payments {
		var metadata map[string]interface{}
		if len(p.Metadata) > 0 {
			_ = json.Unmarshal(p.Metadata, &metadata)
		}
		res = append(res, view.PaymentView{
			ID:                p.ID,
			Status:            string(p.Status),
			Amount:            p.Amount,
			CurrencyCode:      p.CurrencyCode,
			IdempotencyKey:    p.IdempotencyKey,
			PaymentMethod:     p.PaymentMethod,
			PaymentChannel:    p.PaymentChannel,
			ExternalReference: p.ExternalReference,
			Metadata:          metadata,
			CreatedAt:         p.CreatedAt,
		})
	}

	return res, nil
}
