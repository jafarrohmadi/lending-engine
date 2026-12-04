package usecase

import (
	"context"
	"fmt"
	"github.com/crediq/core/pkg/util/decimal"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

// RecognizedInterest is the interest income already booked for an account: the sum of its
// INTEREST_ACCRUAL transactions.
func RecognizedInterest(txns []entity.CreditTransaction) decimal.Money {
	return amountsByType(txns)[valueobject.TransactionTypeInterestAccrual]
}

// amountsByType sums transaction amounts per transaction type.
func amountsByType(txns []entity.CreditTransaction) map[valueobject.TransactionType]decimal.Money {
	out := map[valueobject.TransactionType]decimal.Money{}
	for _, t := range txns {
		prev, ok := out[t.TransactionType]
		if !ok {
			prev = decimal.Zero()
		}
		out[t.TransactionType] = prev.Add(decimal.ParseOrZero(t.Amount))
	}
	return out
}

// sumOf returns the total of one transaction type (0 when absent).
func sumOf(totals map[valueobject.TransactionType]decimal.Money, t valueobject.TransactionType) decimal.Money {
	if v, ok := totals[t]; ok {
		return v
	}
	return decimal.Zero()
}

// saveWriteOff stores the transactions of a write-off with their journal entries, and the
// schedules or statements it cleared.
func saveWriteOff(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, txns []entity.CreditTransaction, schedules []entity.InstallmentSchedule, statements []entity.BillingStatement) error {
	for i := range txns {
		t := &txns[i]
		if err := uow.TransactionRepo().Create(ctx, t); err != nil {
			return fmt.Errorf("failed to save write off transaction: %w", err)
		}
		if err := PostJournalEntryIfNeeded(ctx, uow, account, t); err != nil {
			return fmt.Errorf("failed to post journal entry: %w", err)
		}
	}
	for i := range schedules {
		if err := uow.ScheduleRepo().Update(ctx, &schedules[i]); err != nil {
			return fmt.Errorf("failed to update schedule: %w", err)
		}
	}
	for i := range statements {
		if err := uow.StatementRepo().Update(ctx, &statements[i]); err != nil {
			return fmt.Errorf("failed to update statement: %w", err)
		}
	}
	return nil
}
