package usecase

import (
	"context"
	"fmt"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/pkg/contextdecorator"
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

	cd := contextdecorator.NewContextDecorator()
	var failures []EODAccountFailure
	for _, acc := range accounts {
		// Each account is processed inside its own company, so a system-wide run (scheduler)
		// never reads or writes across companies within one account's transaction.
		accountCtx := cd.SetCompanyIDCtx(ctx, acc.CompanyID)
		// One account failing must not stop the others: each has its own transaction, so the
		// ones that succeeded stay committed, and the failures are reported together.
		if err := u.ExecuteForAccount(accountCtx, acc.ID, now); err != nil {
			failures = append(failures, EODAccountFailure{AccountID: acc.ID, Err: err})
		}
	}
	if len(failures) > 0 {
		return &EODBatchError{Total: len(accounts), Failures: failures}
	}

	return nil
}

// EODAccountFailure is one account that could not be processed.
type EODAccountFailure struct {
	AccountID string
	Err       error
}

// EODBatchError is returned by Execute when at least one account failed. The accounts that did
// not fail were processed and committed.
type EODBatchError struct {
	Total    int
	Failures []EODAccountFailure
}

func (e *EODBatchError) Succeeded() int { return e.Total - len(e.Failures) }

func (e *EODBatchError) Error() string {
	return fmt.Sprintf("EOD failed for %d of %d accounts (first: account %s: %v)", len(e.Failures), e.Total, e.Failures[0].AccountID, e.Failures[0].Err)
}

func (e *EODBatchError) Unwrap() []error {
	errs := make([]error, len(e.Failures))
	for i, f := range e.Failures {
		errs[i] = fmt.Errorf("account %s: %w", f.AccountID, f.Err)
	}
	return errs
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

		// The principal balance is kept up to date at the moment each balance-changing event
		// happens (disbursement, drawdown settlement, repayment, reversal, overpayment). EOD
		// used to add the same movements again from the transaction log, which doubled every
		// disbursement and statement repayment. It now only stamps the processing time.
		account.UpdateEodBalance(0, now)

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
			var newStmt *entity.BillingStatement
			if !aggregate.HasStatementOnDay(statements, now) {
				newStmt = account.GenerateBillingStatement(now, unbilledTxns)
			}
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
