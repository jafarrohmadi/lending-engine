package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type sqlxUnitOfWork struct {
	ext sqlx.ExtContext
}

func (u *sqlxUnitOfWork) CompanyRepo() CompanyRepository {
	return NewCompanyRepository(u.ext)
}

func (u *sqlxUnitOfWork) ProductRepo() ProductRepository {
	return NewProductRepository(u.ext)
}

func (u *sqlxUnitOfWork) CollectionRepo() CollectionRepository {
	return NewCollectionRepository(u.ext)
}

func (u *sqlxUnitOfWork) WebhookRepo() WebhookRepository {
	return NewWebhookRepository(u.ext)
}

func (u *sqlxUnitOfWork) OutboxRepo() OutboxRepository {
	return NewOutboxRepository(u.ext)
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
			panic(p)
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
