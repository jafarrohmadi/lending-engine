package entity

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
)

type BillingStatement struct {
	ID                     string                     `db:"id" json:"id"`
	CompanyID              string                     `db:"company_id" json:"company_id"`
	AccountID              string                     `db:"account_id" json:"account_id"`
	StatementDate          time.Time                  `db:"statement_date" json:"statement_date"`
	DueDate                time.Time                  `db:"due_date" json:"due_date"`
	State                  valueobject.StatementState `db:"state" json:"state"`
	PreviousBalance        string                     `db:"previous_balance" json:"previous_balance"`
	TotalTransactions      string                     `db:"total_transactions" json:"total_transactions"`
	TotalPayments          string                     `db:"total_payments" json:"total_payments"`
	TotalFees              string                     `db:"total_fees" json:"total_fees"`
	TotalInterest          string                     `db:"total_interest" json:"total_interest"`
	TotalPenalties         string                     `db:"total_penalties" json:"total_penalties"`
	ClosingBalance         string                     `db:"closing_balance" json:"closing_balance"`
	MinimumPaymentDue      string                     `db:"minimum_payment_due" json:"minimum_payment_due"`
	DuePrincipalAmt        string                     `db:"due_principal_amount" json:"due_principal_amount"`
	DueInterestAmt         string                     `db:"due_interest_amount" json:"due_interest_amount"`
	DueFeeAmt              string                     `db:"due_fee_amount" json:"due_fee_amount"`
	DuePenaltyAmt          string                     `db:"due_penalty_amount" json:"due_penalty_amount"`
	PaidPrincipalAmt       string                     `db:"paid_principal_amount" json:"paid_principal_amount"`
	PaidInterestAmt        string                     `db:"paid_interest_amount" json:"paid_interest_amount"`
	PaidFeeAmt             string                     `db:"paid_fee_amount" json:"paid_fee_amount"`
	PaidPenaltyAmt         string                     `db:"paid_penalty_amount" json:"paid_penalty_amount"`
	DaysPastDue            int                        `db:"days_past_due" json:"days_past_due"`
	LastPenaltyAppliedDate *time.Time                 `db:"last_penalty_applied_date" json:"last_penalty_applied_date,omitempty"`
	CreatedAt              time.Time                  `db:"created_at" json:"created_at"`
	UpdatedAt              time.Time                  `db:"updated_at" json:"updated_at"`
}

func (BillingStatement) TableName() string {
	return "billing_statements"
}

// UnwindAllocation removes allocated payment amounts from this statement
func (stmt *BillingStatement) UnwindAllocation(principal, interest, fee, penalty decimal.Money) {
	for _, c := range []struct {
		paid, due *string
		amt       decimal.Money
	}{
		{&stmt.PaidPenaltyAmt, &stmt.DuePenaltyAmt, penalty},
		{&stmt.PaidFeeAmt, &stmt.DueFeeAmt, fee},
		{&stmt.PaidInterestAmt, &stmt.DueInterestAmt, interest},
		{&stmt.PaidPrincipalAmt, &stmt.DuePrincipalAmt, principal},
	} {
		if c.amt.IsPositive() {
			shift(c.paid, c.amt.Neg())
			shift(c.due, c.amt)
		}
	}

	// Update statement totals
	shift(&stmt.TotalPayments, decimal.Sum(principal, interest, fee, penalty).Neg())

	// Recalculate state
	now := time.Now()
	if dueTotal(stmt.DuePrincipalAmt, stmt.DueInterestAmt, stmt.DueFeeAmt, stmt.DuePenaltyAmt).GreaterThan(paidTolerance) {
		nowUTC := now.UTC()
		dueUTC := stmt.DueDate.UTC()
		currentDay := time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day(), 0, 0, 0, 0, time.UTC)
		dueDay := time.Date(dueUTC.Year(), dueUTC.Month(), dueUTC.Day(), 0, 0, 0, 0, time.UTC)
		if currentDay.After(dueDay) {
			stmt.State = valueobject.StatementStateOverdue
			stmt.DaysPastDue = int(currentDay.Sub(dueDay).Hours() / 24)
		} else {
			stmt.State = valueobject.StatementStateIssued
			stmt.DaysPastDue = 0
		}
	} else {
		stmt.State = valueobject.StatementStatePaid
		stmt.DaysPastDue = 0
	}

	stmt.UpdatedAt = now
}

// CalculateDue checks if the statement is past due and updates the state and DaysPastDue
func (stmt *BillingStatement) CalculateDue(now time.Time) {
	// Paid and Unbilled statements should not transition to Overdue here
	if stmt.State == valueobject.StatementStatePaid || stmt.State == valueobject.StatementStateUnbilled {
		return
	}

	currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dueDay := time.Date(stmt.DueDate.Year(), stmt.DueDate.Month(), stmt.DueDate.Day(), 0, 0, 0, 0, stmt.DueDate.Location())

	var newDPD int
	if currentDay.After(dueDay) {
		duration := currentDay.Sub(dueDay)
		newDPD = int(duration.Hours() / 24)
	} else {
		newDPD = 0
	}

	newState := stmt.State
	if newDPD > 0 {
		if stmt.State == valueobject.StatementStateIssued || stmt.State == valueobject.StatementStatePartiallyPaid {
			newState = valueobject.StatementStateOverdue
		}
	}

	if newDPD != stmt.DaysPastDue || newState != stmt.State {
		stmt.DaysPastDue = newDPD
		stmt.State = newState
		stmt.UpdatedAt = now
	}
}
