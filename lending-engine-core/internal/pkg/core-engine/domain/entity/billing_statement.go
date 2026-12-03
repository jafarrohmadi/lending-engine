package entity

import (
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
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
func (stmt *BillingStatement) UnwindAllocation(principal, interest, fee, penalty float64) {
	if penalty > 0 {
		paid, _ := strconv.ParseFloat(stmt.PaidPenaltyAmt, 64)
		stmt.PaidPenaltyAmt = strconv.FormatFloat(paid-penalty, 'f', 4, 64)
		due, _ := strconv.ParseFloat(stmt.DuePenaltyAmt, 64)
		stmt.DuePenaltyAmt = strconv.FormatFloat(due+penalty, 'f', 4, 64)
	}
	if fee > 0 {
		paid, _ := strconv.ParseFloat(stmt.PaidFeeAmt, 64)
		stmt.PaidFeeAmt = strconv.FormatFloat(paid-fee, 'f', 4, 64)
		due, _ := strconv.ParseFloat(stmt.DueFeeAmt, 64)
		stmt.DueFeeAmt = strconv.FormatFloat(due+fee, 'f', 4, 64)
	}
	if interest > 0 {
		paid, _ := strconv.ParseFloat(stmt.PaidInterestAmt, 64)
		stmt.PaidInterestAmt = strconv.FormatFloat(paid-interest, 'f', 4, 64)
		due, _ := strconv.ParseFloat(stmt.DueInterestAmt, 64)
		stmt.DueInterestAmt = strconv.FormatFloat(due+interest, 'f', 4, 64)
	}
	if principal > 0 {
		paid, _ := strconv.ParseFloat(stmt.PaidPrincipalAmt, 64)
		stmt.PaidPrincipalAmt = strconv.FormatFloat(paid-principal, 'f', 4, 64)
		due, _ := strconv.ParseFloat(stmt.DuePrincipalAmt, 64)
		stmt.DuePrincipalAmt = strconv.FormatFloat(due+principal, 'f', 4, 64)
	}

	// Update statement totals
	totalPaid, _ := strconv.ParseFloat(stmt.TotalPayments, 64)
	stmt.TotalPayments = strconv.FormatFloat(totalPaid-(principal+interest+fee+penalty), 'f', 4, 64)

	// Recalculate state
	stmtDuePrincipal, _ := strconv.ParseFloat(stmt.DuePrincipalAmt, 64)
	stmtDueInterest, _ := strconv.ParseFloat(stmt.DueInterestAmt, 64)
	stmtDueFee, _ := strconv.ParseFloat(stmt.DueFeeAmt, 64)
	stmtDuePenalty, _ := strconv.ParseFloat(stmt.DuePenaltyAmt, 64)
	totalRemainingDue := stmtDuePrincipal + stmtDueInterest + stmtDueFee + stmtDuePenalty

	if totalRemainingDue > 0 {
		stmt.State = valueobject.StatementStateIssued
	} else {
		stmt.State = valueobject.StatementStatePaid
	}

	stmt.UpdatedAt = time.Now()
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
