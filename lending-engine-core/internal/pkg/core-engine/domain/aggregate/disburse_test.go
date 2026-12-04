package aggregate

import (
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// F-08: activating a revolving card lends nothing. It must not write a DISBURSEMENT for the
// credit limit (which also drove journal entries and funding allocation).
func TestDisburse_StatementBasedBooksNoDisbursement(t *testing.T) {
	acc := &CreditAccount{
		ID: "a", CompanyID: "c", State: valueobject.AccountStatePending, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureStatement), CreditLimit: "1000000.0000",
	}
	txn, schedules, err := acc.Disburse(time.Now(), "u")
	if err != nil {
		t.Fatal(err)
	}
	if txn != nil {
		t.Fatalf("expected no disbursement transaction for a revolving account, got %+v", txn)
	}
	if len(schedules) != 0 {
		t.Fatalf("expected no schedules, got %d", len(schedules))
	}
	if acc.State != valueobject.AccountStateActive {
		t.Fatalf("expected ACTIVE, got %s", acc.State)
	}
	if acc.EodBalancePrincipal != "0.0000" {
		t.Fatalf("expected zero principal balance, got %s", acc.EodBalancePrincipal)
	}
}

func TestDisburse_InstallmentStillBooksFullAmount(t *testing.T) {
	acc := &CreditAccount{
		ID: "a", CompanyID: "c", State: valueobject.AccountStatePending, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureInstallment), CreditLimit: "3000000.0000",
		InterestRate: "0.12", InterestType: string(valueobject.InterestTypeDecliningBalance),
		RepaymentNumberOfInstallments: 3, RepaymentPeriodUnit: "MONTHS", DaysInYear: "365",
	}
	txn, schedules, err := acc.Disburse(time.Now(), "u")
	if err != nil {
		t.Fatal(err)
	}
	if txn == nil || txn.Amount != "3000000.0000" || txn.TransactionType != valueobject.TransactionTypeDisbursement {
		t.Fatalf("unexpected txn %+v", txn)
	}
	if len(schedules) != 3 {
		t.Fatalf("expected 3 schedules, got %d", len(schedules))
	}
	if acc.EodBalancePrincipal != "3000000.0000" || acc.OriginalPrincipal != "3000000.0000" {
		t.Fatalf("unexpected balances %s / %s", acc.EodBalancePrincipal, acc.OriginalPrincipal)
	}
}

// F-10: interest accrues from the disbursement date, not from when the account row was created.
func TestDisburse_InterestStartsAtDisbursement(t *testing.T) {
	for _, structure := range []valueobject.RepaymentStructure{valueobject.RepaymentStructureInstallment, valueobject.RepaymentStructureStatement} {
		now := time.Now()
		acc := &CreditAccount{
			ID: "a", CompanyID: "c", State: valueobject.AccountStatePending, CurrencyCode: "IDR",
			RepaymentStructure: string(structure), CreditLimit: "1000.0000",
			InterestRate: "0.12", InterestType: string(valueobject.InterestTypeDecliningBalance),
			RepaymentNumberOfInstallments: 1, RepaymentPeriodUnit: "MONTHS", DaysInYear: "365",
			CreatedAt: now.AddDate(0, 0, -10),
		}
		if _, _, err := acc.Disburse(now, "u"); err != nil {
			t.Fatal(err)
		}
		if acc.LastInterestAppliedDate == nil || !acc.LastInterestAppliedDate.Equal(now) {
			t.Fatalf("%s: expected LastInterestAppliedDate = disbursement time, got %v", structure, acc.LastInterestAppliedDate)
		}
	}
}
