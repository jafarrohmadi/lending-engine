package usecase

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type CalculateEODUsecase interface {
	Execute(ctx context.Context, now time.Time) error
	ExecuteForAccount(ctx context.Context, accountID string, now time.Time) error
}

type calculateEODUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewCalculateEODUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) CalculateEODUsecase {
	return &calculateEODUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *calculateEODUsecaseImpl) Execute(ctx context.Context, now time.Time) error {
	uow := u.txManager.ReadOnlyUOW()
	accounts, err := uow.AccountRepo().ListActiveAccounts(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active accounts: %w", err)
	}

	for _, acc := range accounts {
		if err := u.ExecuteForAccount(ctx, acc.ID, now); err != nil {
			return fmt.Errorf("failed to execute EOD for account %s: %w", acc.ID, err)
		}
	}

	return nil
}

func (u *calculateEODUsecaseImpl) ExecuteForAccount(ctx context.Context, accountID string, now time.Time) error {
	return u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to get account %s for update: %w", accountID, err)
		}
		if account == nil {
			return fmt.Errorf("account %s not found", accountID)
		}

		author := "SYSTEM"
		if userID, ok := ctx.Value("user_id").(string); ok && userID != "" {
			author = userID
		}

		txns, err := uow.TransactionRepo().ListByAccountID(ctx, account.ID)
		if err != nil {
			return fmt.Errorf("failed to list transactions for account %s: %w", account.ID, err)
		}

		latestTxnDate := time.Time{}
		if account.EodBalancePrincipalLastProcessedTransaction != nil {
			latestTxnDate = *account.EodBalancePrincipalLastProcessedTransaction
		}

		newLatestTxnDate := latestTxnDate
		netPrincipalDelta := 0.0

		for _, txn := range txns {
			if account.EodBalancePrincipalLastProcessedTransaction != nil && !txn.CreatedAt.After(*account.EodBalancePrincipalLastProcessedTransaction) {
				continue
			}

			if txn.CreatedAt.After(newLatestTxnDate) {
				newLatestTxnDate = txn.CreatedAt
			}

			amt, _ := strconv.ParseFloat(txn.Amount, 64)
			if txn.TransactionType == valueobject.TransactionTypeDisbursement {
				netPrincipalDelta += amt
			} else if txn.TransactionType == valueobject.TransactionTypeRepaymentPrincipal {
				netPrincipalDelta -= amt
			}
		}

		watermarkDate := now
		if account.EodBalancePrincipalLastProcessedTransaction != nil {
			watermarkDate = *account.EodBalancePrincipalLastProcessedTransaction
		}
		if !newLatestTxnDate.IsZero() && newLatestTxnDate.After(watermarkDate) {
			watermarkDate = newLatestTxnDate
		}

		account.UpdateEodBalance(netPrincipalDelta, watermarkDate)

		if account.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
			statements, err := uow.StatementRepo().ListByAccountID(ctx, account.ID)
			if err != nil {
				return fmt.Errorf("failed to get statements for account %s: %w", account.ID, err)
			}

			// Compute unbilled transactions: those created after the last statement date.
			var lastStmtDate time.Time
			for _, s := range statements {
				if s.StatementDate.After(lastStmtDate) {
					lastStmtDate = s.StatementDate
				}
			}
			var unbilledTxns []entity.CreditTransaction
			for _, txn := range txns {
				if lastStmtDate.IsZero() || txn.CreatedAt.After(lastStmtDate) {
					unbilledTxns = append(unbilledTxns, txn)
				}
			}
			newStmt := account.GenerateBillingStatement(now, unbilledTxns)
			if newStmt != nil {
				if err := uow.StatementRepo().Create(ctx, newStmt); err != nil {
					return fmt.Errorf("failed to save new statement: %w", err)
				}
				statements = append(statements, *newStmt)

				payload := fmt.Sprintf(`{"statement_id":"%s","account_id":"%s","statement_date":"%s","due_date":"%s"}`,
					newStmt.ID, account.ID, newStmt.StatementDate.Format(time.RFC3339), newStmt.DueDate.Format(time.RFC3339))
				event := repository.BuildOutboxEvent(
					account.CompanyID,
					repository.OutboxAggregateAccount,
					account.ID,
					repository.OutboxEventStatementIssued,
					payload,
				)
				if err := uow.OutboxRepo().Create(ctx, event); err != nil {
					return fmt.Errorf("failed to save outbox event STATEMENT_ISSUED: %w", err)
				}
			}

			account.LateDetectionStatement(statements, now)
			interestTxns := account.AccrueInterestStatement(statements, now, author, "EOD Interest Accrual")
			penaltyTxns := account.AccruePenaltyStatement(statements, now, author, "EOD Penalty Accrual")
			account.UpdateDueAmountsStatement(statements)

			for _, stmt := range statements {
				s := stmt
				if err := uow.StatementRepo().Update(ctx, &s); err != nil {
					return fmt.Errorf("failed to update statement: %w", err)
				}
			}

			allTxns := append(interestTxns, penaltyTxns...)
			for _, txn := range allTxns {
				t := txn
				if err := uow.TransactionRepo().Create(ctx, &t); err != nil {
					return fmt.Errorf("failed to save accrual txn: %w", err)
				}
				if err := PostJournalEntryIfNeeded(ctx, uow, account, &t); err != nil {
					return fmt.Errorf("failed to post journal entry: %w", err)
				}
			}

		} else {
			schedules, err := uow.ScheduleRepo().ListByAccountID(ctx, account.ID)
			if err != nil {
				return fmt.Errorf("failed to get schedules for account %s: %w", account.ID, err)
			}

			account.LateDetection(schedules, now)
			interestTxns := account.AccrueInterest(schedules, now, author, "EOD Interest Accrual")
			penaltyTxns := account.AccruePenalty(schedules, now, author, "EOD Penalty Accrual")
			account.UpdateDueAmounts(schedules)

			for _, s := range schedules {
				sched := s
				if err := uow.ScheduleRepo().Update(ctx, &sched); err != nil {
					return fmt.Errorf("failed to save schedule: %w", err)
				}
			}

			allTxns := append(interestTxns, penaltyTxns...)
			for _, txn := range allTxns {
				t := txn
				if err := uow.TransactionRepo().Create(ctx, &t); err != nil {
					return fmt.Errorf("failed to save accrual txn: %w", err)
				}
				if err := PostJournalEntryIfNeeded(ctx, uow, account, &t); err != nil {
					return fmt.Errorf("failed to post journal entry: %w", err)
				}
			}
		}

		account.CheckForDefault(now)

		if account.CheckForWriteOff(now) {
			writeOffTxn := entity.BuildCreditTransaction(
				account.CompanyID,
				account.ID,
				valueobject.EntryTypeDebit,
				valueobject.TransactionTypeWriteOff,
				account.DuePrincipal,
				account.CurrencyCode,
				"Delinquent account write-off",
			)
			if err := uow.TransactionRepo().Create(ctx, writeOffTxn); err != nil {
				return fmt.Errorf("failed to save write off transaction: %w", err)
			}
			if err := PostJournalEntryIfNeeded(ctx, uow, account, writeOffTxn); err != nil {
				return fmt.Errorf("failed to post journal entry: %w", err)
			}
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		return nil
	})
}
