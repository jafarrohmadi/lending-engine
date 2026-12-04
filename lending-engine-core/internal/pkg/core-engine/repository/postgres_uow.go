package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type sqlxUnitOfWork struct {
	ext sqlx.ExtContext
}

func (u *sqlxUnitOfWork) AccountRepo() AccountRepository {
	return NewAccountRepository(u.ext)
}

func (u *sqlxUnitOfWork) TransactionRepo() TransactionRepository {
	return NewTransactionRepository(u.ext)
}

func (u *sqlxUnitOfWork) ScheduleRepo() ScheduleRepository {
	return NewScheduleRepository(u.ext)
}

func (u *sqlxUnitOfWork) PaymentRepo() PaymentRepository {
	return NewPaymentRepository(u.ext)
}

func (u *sqlxUnitOfWork) StatementRepo() BillingStatementRepository {
	return NewBillingStatementRepository(u.ext)
}

func (u *sqlxUnitOfWork) OutboxRepo() OutboxRepository {
	return NewOutboxRepository(u.ext)
}

func (u *sqlxUnitOfWork) FundingRepo() FundingRepository {
	return NewFundingRepository(u.ext)
}

func (u *sqlxUnitOfWork) FundingSourceRepo() FundingSourceRepository {
	return NewFundingRepository(u.ext)
}

func (u *sqlxUnitOfWork) FundingAllocationRepo() FundingAllocationRepository {
	return NewFundingRepository(u.ext)
}

func (u *sqlxUnitOfWork) JournalRepo() JournalRepository {
	return NewJournalRepository(u.ext)
}

func (u *sqlxUnitOfWork) DrawdownRepo() DrawdownRepository {
	return NewDrawdownRepository(u.ext)
}

func (u *sqlxUnitOfWork) ProductRepo() ProductRepository {
	return NewProductRepository(u.ext)
}

type sqlxTransactionManager struct {
	db *sqlx.DB
}

func NewTransactionManager(db *sqlx.DB) TransactionManager {
	return &sqlxTransactionManager{db: db}
}

func (tm *sqlxTransactionManager) ExecuteInTx(ctx context.Context, fn func(uow UnitOfWork) error) error {
	tx, err := tm.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	uow := &sqlxUnitOfWork{ext: tx}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p) // re-throw panic after rollback
		}
	}()

	if err := fn(uow); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %v, rollback err: %v", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (tm *sqlxTransactionManager) ReadOnlyUOW() UnitOfWork {
	return &sqlxUnitOfWork{ext: tm.db}
}
