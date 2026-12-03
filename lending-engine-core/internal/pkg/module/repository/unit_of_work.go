package repository

import (
	"context"
)

// UnitOfWork encapsulates all repositories for the module package and makes them share the same underlying transaction/connection.
type UnitOfWork interface {
	CompanyRepo() CompanyRepository
	ProductRepo() ProductRepository
	CollectionRepo() CollectionRepository
	WebhookRepo() WebhookRepository
	OutboxRepo() OutboxRepository
}

// TransactionManager provides a mechanism to execute functions within a database transaction.
type TransactionManager interface {
	// ExecuteInTx executes the given function within a database transaction.
	// If the function returns an error, the transaction is rolled back.
	// If it succeeds, the transaction is committed.
	ExecuteInTx(ctx context.Context, fn func(uow UnitOfWork) error) error

	// ReadOnlyUOW returns a UnitOfWork that uses the standard non-transactional connection.
	// Useful for read-only queries that don't need transactional safety.
	ReadOnlyUOW() UnitOfWork
}
