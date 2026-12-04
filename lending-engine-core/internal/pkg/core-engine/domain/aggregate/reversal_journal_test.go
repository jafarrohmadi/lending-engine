package aggregate

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func glAccount() *CreditAccount {
	return &CreditAccount{
		ID: "a", CompanyID: "c", EnableJournalEntries: true,
		GLCashAccountCode: "1100", GLPrincipalPortfolioCode: "1200", GLInterestReceivableCode: "1210",
		GLInterestIncomeCode: "4100", GLPenaltyIncomeCode: "4200", GLFeeIncomeCode: "4300", GLBadDebtExpenseCode: "5100",
	}
}

func repayment(id string, typ valueobject.TransactionType, amount string) entity.CreditTransaction {
	txn := entity.BuildCreditTransaction("c", "a", valueobject.EntryTypeCredit, typ, amount, "IDR", "pay")
	txn.ID = id
	return *txn
}

// netByAccount adds up debits minus credits per GL account across entries.
func netByAccount(entries ...*entity.JournalEntry) map[string]float64 {
	net := map[string]float64{}
	for _, e := range entries {
		if e == nil {
			continue
		}
		for _, l := range e.Lines {
			amt := mustFloat(l.Amount)
			if l.EntryType == string(valueobject.EntryTypeDebit) {
				net[l.GLAccountCode] += amt
			} else {
				net[l.GLAccountCode] -= amt
			}
		}
	}
	return net
}

// The ledger bug: reversing a mixed payment must put every GL account back to where it was.
func TestReversal_PostsComponentMirrorsThatNetToZero(t *testing.T) {
	acc := glAccount()
	originals := []entity.CreditTransaction{
		repayment("t-pen", valueobject.TransactionTypeRepaymentPenalty, "990.0663"),
		repayment("t-int", valueobject.TransactionTypeRepaymentInterest, "39863.0137"),
		repayment("t-pri", valueobject.TransactionTypeRepaymentPrincipal, "959146.9200"),
		repayment("t-fee", valueobject.TransactionTypeRepaymentFee, "10.0000"),
	}

	var all []*entity.JournalEntry
	for i := range originals {
		all = append(all, BuildJournalEntryIfNeeded(acc, &originals[i]))
	}
	posted := netByAccount(all...)
	if posted["1100"] <= 0 {
		t.Fatalf("sanity: cash should have been debited, got %v", posted)
	}

	for i := range originals {
		all = append(all, BuildReversalJournalEntry(acc, &originals[i], "reversal-1", time.Now()))
	}
	for code, net := range netByAccount(all...) {
		if net > 0.00005 || net < -0.00005 {
			t.Errorf("GL account %s does not net to zero after reversal: %v", code, net)
		}
	}
}

func TestReversalEntry_IsBalancedAndLinkedToTheReversalTransaction(t *testing.T) {
	acc := glAccount()
	orig := repayment("t-int", valueobject.TransactionTypeRepaymentInterest, "100.0000")
	entry := BuildReversalJournalEntry(acc, &orig, "reversal-9", time.Now())
	if entry == nil {
		t.Fatal("expected an entry")
	}
	if entry.TransactionID != "reversal-9" {
		t.Fatalf("entry must reference the reversal transaction, got %s", entry.TransactionID)
	}
	if len(entry.Lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(entry.Lines))
	}
	// Interest repayment was DR cash 1100 / CR interest receivable 1210. The mirror is the opposite.
	var debit, credit string
	for _, l := range entry.Lines {
		if l.EntryType == string(valueobject.EntryTypeDebit) {
			debit = l.GLAccountCode
		} else {
			credit = l.GLAccountCode
		}
	}
	if debit != "1210" || credit != "1100" {
		t.Fatalf("expected DR 1210 / CR 1100, got DR %s / CR %s", debit, credit)
	}
}

func TestReversalEntry_NothingToUndo(t *testing.T) {
	acc := glAccount()
	acc.EnableJournalEntries = false
	orig := repayment("t", valueobject.TransactionTypeRepaymentPrincipal, "1.0000")
	if BuildReversalJournalEntry(acc, &orig, "r", time.Now()) != nil {
		t.Fatal("journals are off, so there is nothing to mirror")
	}
	acc.EnableJournalEntries = true
	over := repayment("o", valueobject.TransactionTypeOverpayment, "50.0000")
	if BuildReversalJournalEntry(acc, &over, "r", time.Now()) != nil {
		t.Fatal("an overpayment was never posted, so it has no mirror")
	}
}

func TestCheckPaymentReversible(t *testing.T) {
	sched := "s1"
	linked := repayment("a", valueobject.TransactionTypeRepaymentPrincipal, "1")
	linked.ScheduleID = &sched
	unlinked := repayment("b", valueobject.TransactionTypeRepaymentInterest, "1")
	over := repayment("c", valueobject.TransactionTypeOverpayment, "1")

	if err := CheckPaymentReversible([]entity.CreditTransaction{linked, over}); err != nil {
		t.Fatalf("linked allocations are reversible: %v", err)
	}
	for name, txns := range map[string][]entity.CreditTransaction{
		"no transactions at all (payment predates linking)": nil,
		"a repayment with no schedule or statement":         {linked, unlinked},
	} {
		if err := CheckPaymentReversible(txns); !errors.Is(err, ErrPaymentNotReversible) {
			t.Errorf("%s: expected ErrPaymentNotReversible, got %v", name, err)
		}
	}
}

func mustFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
