package aggregate

import (
	"strconv"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func TestGenerateBillingStatement(t *testing.T) {
	t.Run("Non-statement repayment structure returns nil", func(t *testing.T) {
		acc := &CreditAccount{
			RepaymentStructure: "INSTALLMENT_BASED",
			BillingCycleDate:   15,
		}
		stmt := acc.GenerateBillingStatement(time.Now(), nil)
		if stmt != nil {
			t.Errorf("expected nil statement, got %+v", stmt)
		}
	})

	t.Run("Zero billing cycle date returns nil", func(t *testing.T) {
		acc := &CreditAccount{
			RepaymentStructure: "STATEMENT_BASED",
			BillingCycleDate:   0,
		}
		stmt := acc.GenerateBillingStatement(time.Now(), nil)
		if stmt != nil {
			t.Errorf("expected nil statement, got %+v", stmt)
		}
	})

	t.Run("Billing cycle date mismatch returns nil", func(t *testing.T) {
		acc := &CreditAccount{
			RepaymentStructure: "STATEMENT_BASED",
			BillingCycleDate:   15,
		}
		refDate := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
		stmt := acc.GenerateBillingStatement(refDate, nil)
		if stmt != nil {
			t.Errorf("expected nil statement, got %+v", stmt)
		}
	})

	// F-42: the minimum payment uses the percentage snapshotted from the product; an unset or zero
	// value falls back to 10%.
	t.Run("Minimum payment follows the account's percentage", func(t *testing.T) {
		for pct, want := range map[string]string{"0.2500": "37.5000", "0.10": "15.0000", "": "15.0000", "0.0000": "15.0000", "1": "150.0000"} {
			acc := &CreditAccount{ID: "acc-1", CompanyID: "c", RepaymentStructure: "STATEMENT_BASED", BillingCycleDate: 15, StatementDueDays: 10, MinimumPaymentPercentage: pct}
			txns := []entity.CreditTransaction{*entity.BuildCreditTransaction("c", "acc-1", valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "150.0000", "IDR", "Purchase")}
			stmt := acc.GenerateBillingStatement(time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC), txns)
			if stmt == nil || stmt.MinimumPaymentDue != want {
				t.Errorf("percentage %q: minimum due %v, want %s", pct, stmt, want)
			}
		}
	})

	t.Run("Generates billing statement correctly when date matches", func(t *testing.T) {
		acc := &CreditAccount{
			ID:                 "acc-123",
			CompanyID:          "comp-456",
			RepaymentStructure: "STATEMENT_BASED",
			BillingCycleDate:   15,
			StatementDueDays:   10,
		}
		refDate := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)
		unbilledTxns := []entity.CreditTransaction{
			*entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "100.0000", "IDR", "Purchase 1"),
			*entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "50.0000", "IDR", "Purchase 2"),
		}

		stmt := acc.GenerateBillingStatement(refDate, unbilledTxns)
		if stmt == nil {
			t.Fatal("expected non-nil statement")
		}

		if stmt.AccountID != "acc-123" || stmt.CompanyID != "comp-456" {
			t.Errorf("incorrect statement metadata: %+v", stmt)
		}

		expectedPrin, _ := strconv.ParseFloat(stmt.DuePrincipalAmt, 64)
		if expectedPrin != 150.0 {
			t.Errorf("expected due principal 150, got %f", expectedPrin)
		}
	})
}

func TestLateDetectionStatement(t *testing.T) {
	t.Run("No overdue statements does not mark arrears", func(t *testing.T) {
		acc := &CreditAccount{
			State: valueobject.AccountStateActive,
		}
		statements := []entity.BillingStatement{
			{State: valueobject.StatementStateIssued, DaysPastDue: 0, DueDate: time.Now().Add(24 * time.Hour)},
			{State: valueobject.StatementStatePaid, DaysPastDue: 0, DueDate: time.Now().Add(24 * time.Hour)},
		}

		acc.LateDetectionStatement(statements, time.Now())
		if acc.State != valueobject.AccountStateActive {
			t.Errorf("expected state ACTIVE, got %s", acc.State)
		}
	})

	t.Run("Overdue statement changes state to arrears and sets DPD", func(t *testing.T) {
		acc := &CreditAccount{
			State: valueobject.AccountStateActive,
		}
		statements := []entity.BillingStatement{
			{State: valueobject.StatementStateIssued, DaysPastDue: 0, DueDate: time.Now().Add(-5 * 24 * time.Hour)},
			{State: valueobject.StatementStateIssued, DaysPastDue: 0, DueDate: time.Now().Add(-12 * 24 * time.Hour)},
		}

		acc.LateDetectionStatement(statements, time.Now())
		if acc.State != valueobject.AccountStateInArrears {
			t.Errorf("expected state IN_ARREARS, got %s", acc.State)
		}
		if acc.DaysPastDue != 12 {
			t.Errorf("expected DaysPastDue 12, got %d", acc.DaysPastDue)
		}
	})
}

func TestAccrueInterestStatement(t *testing.T) {
	t.Run("Non declining balance interest type returns empty slice", func(t *testing.T) {
		acc := &CreditAccount{
			InterestType: "FLAT",
		}
		txns := acc.AccrueInterestStatement(nil, time.Now(), "system", "EOD Accrual")
		if len(txns) != 0 {
			t.Errorf("expected empty txns, got %d", len(txns))
		}
	})

	t.Run("Frozen state skips interest accrual", func(t *testing.T) {
		acc := &CreditAccount{
			InterestType: "DECLINING_BALANCE",
			State:        valueobject.AccountStateFrozen,
		}
		txns := acc.AccrueInterestStatement(nil, time.Now(), "system", "EOD Accrual")
		if len(txns) != 0 {
			t.Errorf("expected empty txns, got %d", len(txns))
		}
	})

	t.Run("Accrues interest on unpaid statements principal", func(t *testing.T) {
		acc := &CreditAccount{
			ID:                       "acc-123",
			CompanyID:                "comp-456",
			InterestType:             "DECLINING_BALANCE",
			State:                    valueobject.AccountStateActive,
			InterestRate:             "0.12", // 12% annual
			DaysInYear:               "360",
			CurrencyCode:             "IDR",
			GLInterestReceivableCode: "1020",
			GLInterestIncomeCode:     "4000",
			EnableJournalEntries:     true,
			EodBalancePrincipal:      "10000.0000",
			CreatedAt:                time.Now().Add(-24 * time.Hour),
		}

		statements := []entity.BillingStatement{
			{
				ID:               "stmt-1",
				State:            valueobject.StatementStateIssued,
				DuePrincipalAmt:  "10000.0000",
				PaidPrincipalAmt: "0.0000",
			},
		}

		txns := acc.AccrueInterestStatement(statements, time.Now(), "system", "Interest Accrual")
		if len(txns) != 1 {
			t.Fatalf("expected 1 txn, got %d", len(txns))
		}

		expectedAmount, _ := strconv.ParseFloat(strconv.FormatFloat(10000.0*(0.12/360.0), 'f', 4, 64), 64)
		amtFloat, _ := strconv.ParseFloat(txns[0].Amount, 64)
		if amtFloat != expectedAmount {
			t.Errorf("expected accrual amount %f, got %f", expectedAmount, amtFloat)
		}
	})
}

func TestAccruePenaltyStatement(t *testing.T) {
	t.Run("Frozen state skips penalty accrual", func(t *testing.T) {
		acc := &CreditAccount{
			State: valueobject.AccountStateFrozen,
		}
		txns := acc.AccruePenaltyStatement(nil, time.Now(), "system", "Penalty Accrual")
		if len(txns) != 0 {
			t.Errorf("expected empty txns, got %d", len(txns))
		}
	})

	t.Run("Accrues penalty based on overdue principal", func(t *testing.T) {
		acc := &CreditAccount{
			ID:           "acc-123",
			CompanyID:    "comp-456",
			State:        valueobject.AccountStateInArrears,
			PenaltyRate:  "0.01", // 1% daily
			CurrencyCode: "IDR",
		}

		statements := []entity.BillingStatement{
			{
				ID:               "stmt-1",
				State:            valueobject.StatementStateOverdue,
				DaysPastDue:      5,
				DuePrincipalAmt:  "4000.0000",
				PaidPrincipalAmt: "1000.0000",
			},
		}

		txns := acc.AccruePenaltyStatement(statements, time.Now(), "system", "Penalty Accrual")
		if len(txns) != 1 {
			t.Fatalf("expected 1 txn, got %d", len(txns))
		}

		expectedPenalty := 4000.0 * 0.01 // 40.0
		amtFloat, _ := strconv.ParseFloat(txns[0].Amount, 64)
		if amtFloat != expectedPenalty {
			t.Errorf("expected penalty amount %f, got %f", expectedPenalty, amtFloat)
		}
	})
}

func TestUpdateDueAmountsStatement(t *testing.T) {
	t.Run("Correctly accumulates due balances across statements", func(t *testing.T) {
		acc := &CreditAccount{}
		statements := []entity.BillingStatement{
			{
				State:            valueobject.StatementStateIssued,
				DuePrincipalAmt:  "800.0000",
				PaidPrincipalAmt: "200.0000",
				DueInterestAmt:   "90.0000",
				PaidInterestAmt:  "10.0000",
			},
			{
				State:            valueobject.StatementStateUnbilled, // Should be ignored
				DuePrincipalAmt:  "500.0000",
				PaidPrincipalAmt: "0.0000",
			},
		}

		acc.UpdateDueAmountsStatement(statements)
		if acc.DuePrincipal != "800.0000" {
			t.Errorf("expected DuePrincipal 800.0000, got %s", acc.DuePrincipal)
		}
		if acc.DueInterest != "90.0000" {
			t.Errorf("expected DueInterest 90.0000, got %s", acc.DueInterest)
		}
	})
}

func TestProcessStatementPayment(t *testing.T) {
	t.Run("Allocates payment through PIFO order and transitions statement states", func(t *testing.T) {
		acc := &CreditAccount{
			ID:           "acc-123",
			CompanyID:    "comp-456",
			CurrencyCode: "IDR",
		}

		statements := []entity.BillingStatement{
			{
				ID:               "stmt-1",
				State:            valueobject.StatementStateIssued,
				DuePrincipalAmt:  "500.0000",
				PaidPrincipalAmt: "0.0000",
				DueInterestAmt:   "50.0000",
				PaidInterestAmt:  "0.0000",
			},
		}

		// Pay 100.00. Order: Fees -> Penalties -> Interest -> Principal. Here, no fees/penalties, so interest gets paid first.
		remaining, txns := acc.ProcessStatementPayment(statements, n(100.0), "system", "Payment")
		if !remaining.IsZero() {
			t.Errorf("expected remaining 0, got %s", remaining)
		}

		// Expected: 50.0 paid to Interest, 50.0 paid to Principal
		if len(txns) != 2 {
			t.Fatalf("expected 2 payment allocation txns, got %d", len(txns))
		}

		if statements[0].State != valueobject.StatementStatePartiallyPaid {
			t.Errorf("expected partially paid statement, got %s", statements[0].State)
		}

		interestTxn := txns[0]
		if interestTxn.Amount != "50.0000" || interestTxn.TransactionType != valueobject.TransactionTypeRepaymentInterest {
			t.Errorf("incorrect interest repayment txn: %+v", interestTxn)
		}

		principalTxn := txns[1]
		if principalTxn.Amount != "50.0000" || principalTxn.TransactionType != valueobject.TransactionTypeRepaymentPrincipal {
			t.Errorf("incorrect principal repayment txn: %+v", principalTxn)
		}
	})
}

func TestReverseStatementPayment(t *testing.T) {
	t.Run("Correctly reverses payment allocations on statement", func(t *testing.T) {
		acc := &CreditAccount{}
		statements := []entity.BillingStatement{
			{
				ID:               "stmt-1",
				State:            valueobject.StatementStatePartiallyPaid,
				DuePrincipalAmt:  "500.0000",
				PaidPrincipalAmt: "100.0000",
				DueInterestAmt:   "50.0000",
				PaidInterestAmt:  "50.0000",
			},
		}

		reversedTxns := []entity.CreditTransaction{
			{
				StatementID:     stringPtr("stmt-1"),
				Amount:          "50.0000",
				TransactionType: valueobject.TransactionTypeRepaymentInterest,
			},
			{
				StatementID:     stringPtr("stmt-1"),
				Amount:          "100.0000",
				TransactionType: valueobject.TransactionTypeRepaymentPrincipal,
			},
		}

		acc.ReverseStatementPayment(statements, reversedTxns)

		if statements[0].PaidPrincipalAmt != "0.0000" {
			t.Errorf("expected PaidPrincipalAmt to be reset to 0, got %s", statements[0].PaidPrincipalAmt)
		}
		if statements[0].PaidInterestAmt != "0.0000" {
			t.Errorf("expected PaidInterestAmt to be reset to 0, got %s", statements[0].PaidInterestAmt)
		}
	})
}

func stringPtr(s string) *string {
	return &s
}
