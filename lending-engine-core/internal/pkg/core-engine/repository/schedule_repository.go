package repository

import (
	"github.com/crediq/core/pkg/tenant"
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *entity.InstallmentSchedule) error
	ListByAccountID(ctx context.Context, accountID string) ([]entity.InstallmentSchedule, error)
	Update(ctx context.Context, schedule *entity.InstallmentSchedule) error
}

type scheduleRepositoryImpl struct {
	ext sqlx.ExtContext
	// DB connection
}

func NewScheduleRepository(ext sqlx.ExtContext) ScheduleRepository {
	return &scheduleRepositoryImpl{ext: ext}
}

func (r *scheduleRepositoryImpl) Create(ctx context.Context, schedule *entity.InstallmentSchedule) error {
	query := `INSERT INTO installment_schedules (
		id, company_id, account_id, installment_number, due_date, original_due_date, start_date, state,
		expected_principal_amount, expected_interest_amount, expected_fee_amount, expected_penalty_amount,
		due_principal_amount, due_interest_amount, due_fee_amount, due_penalty_amount,
		paid_principal_amount, paid_interest_amount, paid_fee_amount, paid_penalty_amount,
		days_past_due, last_penalty_applied_date, last_interest_applied_date, repaid_date, created_at, updated_at
	) VALUES (
		:id, :company_id, :account_id, :installment_number, :due_date, :original_due_date, :start_date, :state,
		:expected_principal_amount, :expected_interest_amount, :expected_fee_amount, :expected_penalty_amount,
		:due_principal_amount, :due_interest_amount, :due_fee_amount, :due_penalty_amount,
		:paid_principal_amount, :paid_interest_amount, :paid_fee_amount, :paid_penalty_amount,
		:days_past_due, :last_penalty_applied_date, :last_interest_applied_date, :repaid_date, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, schedule)
	return err
}

func (r *scheduleRepositoryImpl) Update(ctx context.Context, schedule *entity.InstallmentSchedule) error {
	query := `UPDATE installment_schedules SET
		state = :state,
		due_principal_amount = :due_principal_amount,
		due_interest_amount = :due_interest_amount,
		due_fee_amount = :due_fee_amount,
		due_penalty_amount = :due_penalty_amount,
		paid_principal_amount = :paid_principal_amount,
		paid_interest_amount = :paid_interest_amount,
		paid_fee_amount = :paid_fee_amount,
		paid_penalty_amount = :paid_penalty_amount,
		days_past_due = :days_past_due,
		last_penalty_applied_date = :last_penalty_applied_date,
		last_interest_applied_date = :last_interest_applied_date,
		repaid_date = :repaid_date,
		updated_at = :updated_at
	WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, schedule)
	return err
}

func (r *scheduleRepositoryImpl) ListByAccountID(ctx context.Context, accountID string) ([]entity.InstallmentSchedule, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM installment_schedules WHERE account_id = $1 AND ($2::text = '' OR company_id = $2) ORDER BY installment_number ASC`
	var schedules []entity.InstallmentSchedule
	if err := sqlx.SelectContext(ctx, r.ext, &schedules, query, accountID, scope); err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *scheduleRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.InstallmentSchedule, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM installment_schedules WHERE id = $1 AND ($2::text = '' OR company_id = $2)`
	var schedule entity.InstallmentSchedule
	if err := sqlx.GetContext(ctx, r.ext, &schedule, query, id, scope); err != nil {
		return nil, err
	}
	return &schedule, nil
}
