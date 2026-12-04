package aggregate

import (
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/testutil"
)

// Every journal entry the engine writes comes from BuildJournalEntryIfNeeded or
// BuildReversalJournalEntry (security-fixes 3.4). Each posted transaction type, on either side and
// with awkward amounts, must give a balanced entry, and so must its reversal.
func TestJournalBuilders_AlwaysBalanced(t *testing.T) {
	account := &CreditAccount{
		ID:                       "acc-1",
		CompanyID:                "comp-1",
		EnableJournalEntries:     true,
		GLPrincipalPortfolioCode: "1010",
		GLCashAccountCode:        "1000",
		GLInterestReceivableCode: "1020",
		GLInterestIncomeCode:     "4000",
		GLBadDebtExpenseCode:     "5000",
		GLPenaltyIncomeCode:      "4020",
		GLFeeIncomeCode:          "4010",
		GLAdvancePaymentCode:     "2100",
		RestructureFeeHandling:   "CAPITALIZE",
		OverpaymentHandling:      "ADVANCE_PAYMENT",
	}
	// Types the GL mapping posts. PENALTY_ACCRUAL, WRITE_OFF_PENALTY and WRITE_OFF_FEE
	// are not posted (cash basis); they must stay unposted rather than produce a one-sided entry.
	posted := []valueobject.TransactionType{
		valueobject.TransactionTypeDisbursement,
		valueobject.TransactionTypeRepaymentPrincipal,
		valueobject.TransactionTypeRepaymentInterest,
		valueobject.TransactionTypeRepaymentPenalty,
		valueobject.TransactionTypeRepaymentFee,
		valueobject.TransactionTypeInterestAccrual,
		valueobject.TransactionTypeFeeCharge,
		valueobject.TransactionTypeReversal,
		valueobject.TransactionTypeWriteOff,
		valueobject.TransactionTypeWriteOffInterest,
		valueobject.TransactionTypeOverpayment,
		valueobject.TransactionTypeOverpaymentAdvance,
	}
	notPosted := []valueobject.TransactionType{
		valueobject.TransactionTypePenaltyAccrual,
		valueobject.TransactionTypeWriteOffPenalty,
		valueobject.TransactionTypeWriteOffFee,
	}
	amounts := []string{"0.0001", "333333.3333", "5000000.0000", "9999999999999999.9999"}
	sides := []valueobject.EntryType{valueobject.EntryTypeDebit, valueobject.EntryTypeCredit}
	at := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

	for _, tt := range posted {
		for _, side := range sides {
			for _, amount := range amounts {
				txn := entity.BuildCreditTransaction("comp-1", "acc-1", side, tt, amount, "IDR", "test")
				entry := BuildJournalEntryIfNeeded(account, txn)
				if entry == nil {
					t.Fatalf("%s %s: expected a journal entry", tt, side)
				}
				testutil.AssertBalanced(t, entry)
				testutil.AssertBalanced(t, BuildReversalJournalEntry(account, txn, "rev-1", at))
			}
		}
	}
	for _, tt := range notPosted {
		for _, side := range sides {
			txn := entity.BuildCreditTransaction("comp-1", "acc-1", side, tt, "100.0000", "IDR", "test")
			if entry := BuildJournalEntryIfNeeded(account, txn); entry != nil {
				t.Errorf("%s %s: expected no journal entry, got %+v", tt, side, entry)
			}
			if entry := BuildReversalJournalEntry(account, txn, "rev-1", at); entry != nil {
				t.Errorf("%s %s: expected no reversal entry, got %+v", tt, side, entry)
			}
		}
	}
}
