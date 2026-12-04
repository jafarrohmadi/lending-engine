package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/pkg/tenant"
	"github.com/crediq/core/pkg/util/decimal"
)

func (r *journalRepositoryImpl) GLBalances(ctx context.Context, accountID string) (map[string]decimal.Money, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Code    string `db:"gl_account_code"`
		Balance string `db:"balance"`
	}
	query := `SELECT l.gl_account_code,
			SUM(CASE WHEN l.entry_type = 'DEBIT' THEN l.amount ELSE -l.amount END)::text AS balance
		FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
		WHERE e.account_id = $1 AND ($2::text = '' OR e.company_id = $2)
		GROUP BY l.gl_account_code`
	if err := sqlx.SelectContext(ctx, r.ext, &rows, query, accountID, scope); err != nil {
		return nil, fmt.Errorf("failed to sum journal lines: %w", err)
	}
	balances := make(map[string]decimal.Money, len(rows))
	for _, row := range rows {
		b, err := decimal.Parse(row.Balance)
		if err != nil {
			return nil, fmt.Errorf("journal balance %q for %s: %w", row.Balance, row.Code, err)
		}
		balances[row.Code] = b
	}
	return balances, nil
}

type JournalRepository interface {
	Create(ctx context.Context, entry *entity.JournalEntry) error
	List(ctx context.Context, companyID string, accountID string) ([]entity.JournalEntry, error)
	// GLBalances returns, per GL account code, debits minus credits of every journal line posted
	// for one credit account, scoped to the caller's company. Used to reconcile the ledger with the
	// account's totals.
	GLBalances(ctx context.Context, accountID string) (map[string]decimal.Money, error)
}

type journalRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewJournalRepository(ext sqlx.ExtContext) JournalRepository {
	return &journalRepositoryImpl{ext: ext}
}

func (r *journalRepositoryImpl) Create(ctx context.Context, entry *entity.JournalEntry) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	queryEntry := `INSERT INTO journal_entries (
		id, company_id, account_id, transaction_id, entry_date, description, created_at
	) VALUES (
		:id, :company_id, :account_id, :transaction_id, :entry_date, :description, :created_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, queryEntry, entry)
	if err != nil {
		return fmt.Errorf("failed to insert journal entry: %w", err)
	}

	for _, line := range entry.Lines {
		queryLine := `INSERT INTO journal_lines (
			id, entry_id, gl_account_code, entry_type, amount, created_at
		) VALUES (
			:id, :entry_id, :gl_account_code, :entry_type, :amount, :created_at
		)`
		_, err := sqlx.NamedExecContext(ctx, r.ext, queryLine, &line)
		if err != nil {
			return fmt.Errorf("failed to insert journal line: %w", err)
		}
	}

	return nil
}

func (r *journalRepositoryImpl) List(ctx context.Context, companyID string, accountID string) ([]entity.JournalEntry, error) {
	var query string
	var args []interface{}

	if accountID != "" {
		query = `SELECT * FROM journal_entries WHERE company_id = $1 AND account_id = $2 ORDER BY entry_date DESC, created_at DESC`
		args = []interface{}{companyID, accountID}
	} else {
		query = `SELECT * FROM journal_entries WHERE company_id = $1 ORDER BY entry_date DESC, created_at DESC`
		args = []interface{}{companyID}
	}

	var entries []entity.JournalEntry
	if err := sqlx.SelectContext(ctx, r.ext, &entries, query, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if len(entries) == 0 {
		return entries, nil
	}

	// Fetch lines for all retrieved entries
	for i := range entries {
		var lines []entity.JournalLine
		lineQuery := `SELECT * FROM journal_lines WHERE entry_id = $1 ORDER BY entry_type DESC` // Debits first, then credits or similar
		if err := sqlx.SelectContext(ctx, r.ext, &lines, lineQuery, entries[i].ID); err != nil {
			return nil, fmt.Errorf("failed to get lines for entry %s: %w", entries[i].ID, err)
		}
		entries[i].Lines = lines
	}

	return entries, nil
}
