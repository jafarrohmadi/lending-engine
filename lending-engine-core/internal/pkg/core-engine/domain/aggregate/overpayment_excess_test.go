package aggregate

import (
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
)

// With PRINCIPAL_REDUCTION, an overpayment larger than the principal still owed used to be clamped:
// the balance went to 0 and the excess disappeared from the account, while the journal credited the
// whole amount to the portfolio (found by TestLifecycle_InstallmentAndBullet). The excess is now
// held as an advance, owed to the borrower, with its own transaction.
func TestApplyOverpayment_PrincipalReductionKeepsTheExcessAsAdvance(t *testing.T) {
	acc := &CreditAccount{
		ID: "a", CompanyID: "c", CurrencyCode: "IDR", EnableJournalEntries: true,
		RepaymentStructure:  string(valueobject.RepaymentStructureInstallment),
		OverpaymentHandling: string(valueobject.OverpaymentPrincipalReduction),
		EodBalancePrincipal: "30000.0000", AdvancePaymentBalance: "0.0000",
		GLCashAccountCode: "1000", GLPrincipalPortfolioCode: "1010", GLAdvancePaymentCode: "2100",
	}
	txns, err := acc.ApplyOverpayment(decimal.MustParse("50000"), "Repayment")
	if err != nil {
		t.Fatal(err)
	}
	if acc.EodBalancePrincipal != "0.0000" || acc.AdvancePaymentBalance != "20000.0000" {
		t.Fatalf("balance %s, advance %s; want 0 and 20000", acc.EodBalancePrincipal, acc.AdvancePaymentBalance)
	}
	if len(txns) != 2 ||
		txns[0].TransactionType != valueobject.TransactionTypeOverpayment || txns[0].Amount != "30000.0000" ||
		txns[1].TransactionType != valueobject.TransactionTypeOverpaymentAdvance || txns[1].Amount != "20000.0000" {
		t.Fatalf("transactions %+v; want OVERPAYMENT 30000 and OVERPAYMENT_ADVANCE 20000", txns)
	}
	if e := BuildJournalEntryIfNeeded(acc, &txns[0]); e == nil || e.Lines[1].GLAccountCode != "1010" {
		t.Fatalf("principal part must credit the portfolio, got %+v", e)
	}
	if e := BuildJournalEntryIfNeeded(acc, &txns[1]); e == nil || e.Lines[0].GLAccountCode != "1000" || e.Lines[1].GLAccountCode != "2100" {
		t.Fatalf("excess must be Dr cash / Cr advance, got %+v", e)
	}

	// Reversing both restores the account.
	acc.unwindOverpayments(txns)
	if acc.EodBalancePrincipal != "30000.0000" || acc.AdvancePaymentBalance != "0.0000" {
		t.Fatalf("after unwind balance %s, advance %s; want 30000 and 0", acc.EodBalancePrincipal, acc.AdvancePaymentBalance)
	}
}
