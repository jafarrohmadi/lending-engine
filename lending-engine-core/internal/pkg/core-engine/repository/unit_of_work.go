package repository

import (
	"context"
)

// UnitOfWork encapsulates all repositories and makes them share the same underlying transaction/connection.
type UnitOfWork interface {
	AccountRepo() AccountRepository
	TransactionRepo() TransactionRepository
	ScheduleRepo() ScheduleRepository
	PaymentRepo() PaymentRepository
	StatementRepo() BillingStatementRepository
	OutboxRepo() OutboxRepository
	// FundingRepo returns the combined FundingRepository for backward compatibility.
	// Prefer FundingSourceRepo() / FundingAllocationRepo() in new code.
	FundingRepo() FundingRepository
	// FundingSourceRepo returns a focused repository for the FundingSource Aggregate Root.
	FundingSourceRepo() FundingSourceRepository
	// FundingAllocationRepo returns a focused repository for FundingAllocation entities.
	FundingAllocationRepo() FundingAllocationRepository
	JournalRepo() JournalRepository
	DrawdownRepo() DrawdownRepository
	ProductRepo() ProductRepository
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
