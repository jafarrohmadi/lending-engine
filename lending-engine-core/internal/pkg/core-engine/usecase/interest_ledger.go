package usecase

import (
	"context"
	"fmt"
	"strconv"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

// RecognizedInterest is the interest income already booked for an account: the sum of its
// INTEREST_ACCRUAL transactions.
func RecognizedInterest(txns []entity.CreditTransaction) float64 {
	total := 0.0
	for _, t := range txns {
		if t.TransactionType == valueobject.TransactionTypeInterestAccrual {
			v, _ := strconv.ParseFloat(t.Amount, 64)
			total += v
		}
	}
	return total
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
