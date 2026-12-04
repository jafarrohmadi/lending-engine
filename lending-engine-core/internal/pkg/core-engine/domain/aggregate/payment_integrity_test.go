package aggregate

import (
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func installmentAccountForPayment() *CreditAccount {
	return &CreditAccount{
		ID:                       "acc-1",
		CompanyID:                "comp-1",
		State:                    valueobject.AccountStateActive,
		RepaymentStructure:       string(valueobject.RepaymentStructureInstallment),
		RepaymentAllocationOrder: "PENALTY,FEE,INTEREST,PRINCIPAL",
		OverpaymentHandling:      string(valueobject.OverpaymentAdvancePayment),
		CurrencyCode:             "IDR",
		EodBalancePrincipal:      "1000.0000",
		DuePrincipal:             "1000.0000",
		DueInterest:              "100.0000",
		DuePenalty:               "0.0000",
		DueFee:                   "0.0000",
		PaidPrincipal:            "0.0000",
		PaidInterest:             "0.0000",
		PaidPenalty:              "0.0000",
		PaidFee:                  "0.0000",
		AdvancePaymentBalance:    "0.0000",
	}
}

func twoSchedules() []entity.InstallmentSchedule {
	mk := func(id string, n int) entity.InstallmentSchedule {
		return entity.InstallmentSchedule{
			ID: id, InstallmentNumber: n, State: valueobject.ScheduleStatePending, DueDate: time.Now().AddDate(0, 1, 0),
			DuePrincipalAmt: "500.0000", DueInterestAmt: "50.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
			PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000",
		}
	}
	return []entity.InstallmentSchedule{mk("s1", 1), mk("s2", 2)}
}

// F-02: every allocation transaction must reference the schedule it was applied to,
// otherwise a later reversal cannot find what to unwind.
func TestProcessInstallmentPayment_LinksTransactionsToSchedules(t *testing.T) {
	acc := installmentAccountForPayment()
	schedules := twoSchedules()

	_, txns := acc.ProcessInstallmentPayment(schedules, n(700), "u", "pay")
	if len(txns) == 0 {
		t.Fatal("expected allocation transactions")
	}
	for _, txn := range txns {
		if txn.ScheduleID == nil || (*txn.ScheduleID != "s1" && *txn.ScheduleID != "s2") {
			t.Fatalf("transaction %s has no schedule link: %+v", txn.TransactionType, txn.ScheduleID)
		}
	}
}

// F-01: principal repayment must reduce the principal balance immediately. The EOD no
// longer derives it from transactions, so nothing else will.
func TestProcessInstallmentPayment_ReducesPrincipalBalance(t *testing.T) {
	acc := installmentAccountForPayment()
	// 700 pays interest 50 + principal 500 on s1, interest 50 + principal 100 on s2.
	if _, _ = acc.ProcessInstallmentPayment(twoSchedules(), n(700), "u", "pay"); acc.EodBalancePrincipal != "400.0000" {
		t.Fatalf("expected principal balance 400.0000, got %s", acc.EodBalancePrincipal)
	}
}

// F-02: process then reverse must return account and schedules to the starting point.
func TestInstallmentPayment_ReverseRestoresState(t *testing.T) {
	acc := installmentAccountForPayment()
	schedules := twoSchedules()

	_, txns := acc.ProcessInstallmentPayment(schedules, n(700), "u", "pay")
	acc.ReverseInstallmentPayment(schedules, txns)

	if acc.EodBalancePrincipal != "1000.0000" {
		t.Errorf("principal balance not restored: %s", acc.EodBalancePrincipal)
	}
	for _, s := range schedules {
		if s.PaidPrincipalAmt != "0.0000" || s.PaidInterestAmt != "0.0000" {
			t.Errorf("schedule %s still shows payments: principal=%s interest=%s", s.ID, s.PaidPrincipalAmt, s.PaidInterestAmt)
		}
		if s.DuePrincipalAmt != "500.0000" || s.DueInterestAmt != "50.0000" {
			t.Errorf("schedule %s due not restored: principal=%s interest=%s", s.ID, s.DuePrincipalAmt, s.DueInterestAmt)
		}
		if s.State != valueobject.ScheduleStatePending {
			t.Errorf("schedule %s state not restored: %s", s.ID, s.State)
		}
	}
	if acc.PaidPrincipal != "0.0000" || acc.PaidInterest != "0.0000" {
		t.Errorf("account paid totals not restored: %s %s", acc.PaidPrincipal, acc.PaidInterest)
	}
}

func statementAccountForPayment() *CreditAccount {
	acc := installmentAccountForPayment()
	acc.RepaymentStructure = string(valueobject.RepaymentStructureStatement)
	acc.EodBalancePrincipal = "800.0000"
	return acc
}

func twoStatements() []entity.BillingStatement {
	mk := func(id string) entity.BillingStatement {
		return entity.BillingStatement{
			ID: id, State: valueobject.StatementStateIssued,
			DuePrincipalAmt: "400.0000", DueInterestAmt: "0.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
			PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000",
			TotalPayments: "0.0000",
		}
	}
	return []entity.BillingStatement{mk("st1"), mk("st2")}
}

// F-02 for statements: one transaction per statement, each linked to it.
func TestProcessStatementPayment_LinksTransactionsToStatements(t *testing.T) {
	acc := statementAccountForPayment()
	_, txns := acc.ProcessStatementPayment(twoStatements(), n(600), "u", "pay")

	seen := map[string]string{}
	for _, txn := range txns {
		if txn.StatementID == nil {
			t.Fatalf("transaction %s has no statement link", txn.TransactionType)
		}
		seen[*txn.StatementID] += txn.Amount + ";"
	}
	if len(seen) != 2 {
		t.Fatalf("expected transactions for both statements, got %v", seen)
	}
}

// F-07: the aggregate must not credit the overpayment itself. RecordPaymentUsecase calls
// ProcessOverpayment, and doing both counted it twice.
func TestProcessStatementPayment_DoesNotCreditOverpaymentItself(t *testing.T) {
	acc := statementAccountForPayment()
	remaining, txns := acc.ProcessStatementPayment(twoStatements(), n(1000), "u", "pay")

	if !remaining.Equal(n(200)) {
		t.Fatalf("expected remaining 200, got %v", remaining)
	}
	if acc.AdvancePaymentBalance != "0.0000" {
		t.Fatalf("ProcessStatementPayment must leave the advance balance alone, got %s", acc.AdvancePaymentBalance)
	}
	for _, txn := range txns {
		if txn.TransactionType == valueobject.TransactionTypeOverpayment {
			t.Fatalf("overpayment transaction is created by BuildOverpaymentTransaction, not here")
		}
	}
}

// F-07 + F-02: overpayment is recorded once, with a transaction, so reversal can undo it.
func TestApplyOverpayment_CreditsOnceAndReturnsTransaction(t *testing.T) {
	acc := statementAccountForPayment()
	txns, err := acc.ApplyOverpayment(n(200), "pay")
	if err != nil {
		t.Fatal(err)
	}
	if len(txns) != 1 {
		t.Fatalf("expected one overpayment txn, got %+v", txns)
	}
	txn := &txns[0]
	if txn.TransactionType != valueobject.TransactionTypeOverpayment || txn.Amount != "200.0000" {
		t.Fatalf("unexpected overpayment txn: %+v", txn)
	}
	if acc.AdvancePaymentBalance != "200.0000" {
		t.Fatalf("expected advance balance 200.0000, got %s", acc.AdvancePaymentBalance)
	}

	// Reversal removes it again.
	acc.ReverseStatementPayment(nil, []entity.CreditTransaction{*txn})
	if acc.AdvancePaymentBalance != "0.0000" {
		t.Fatalf("expected advance balance 0.0000 after reversal, got %s", acc.AdvancePaymentBalance)
	}
}

func TestApplyOverpayment_NothingToApply(t *testing.T) {
	acc := installmentAccountForPayment()
	txns, err := acc.ApplyOverpayment(n(0), "pay")
	if err != nil || len(txns) != 0 {
		t.Fatalf("expected no txn and no error, got %+v %v", txns, err)
	}
}
