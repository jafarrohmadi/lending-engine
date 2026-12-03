package aggregate

import (
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func TestBuildJournalEntryIfNeeded(t *testing.T) {
	account := &CreditAccount{
		ID:                       "acc-123",
		CompanyID:                "comp-456",
		EnableJournalEntries:     true,
		GLPrincipalPortfolioCode: "1010",
		GLCashAccountCode:        "1000",
		GLInterestReceivableCode: "1020",
		GLInterestIncomeCode:     "4000",
		GLBadDebtExpenseCode:     "5000",
		GLPenaltyIncomeCode:      "4020",
		GLFeeIncomeCode:          "4010",
		RestructureFeeHandling:   "CAPITALIZE",
	}

	t.Run("Journal entries disabled", func(t *testing.T) {
		disabledAcc := *account
		disabledAcc.EnableJournalEntries = false

		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "5000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(&disabledAcc, txn)
		if entry != nil {
			t.Errorf("expected nil entry, got %+v", entry)
		}
	})

	t.Run("Disbursement transaction", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "5000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}

		if entry.AccountID != "acc-123" || entry.CompanyID != "comp-456" {
			t.Errorf("incorrect metadata: %+v", entry)
		}
		if len(entry.Lines) != 2 {
			t.Fatalf("expected 2 journal lines, got %d", len(entry.Lines))
		}

		// Debit Principal (1010), Credit Cash (1000)
		debitLine := entry.Lines[0]
		creditLine := entry.Lines[1]

		if debitLine.GLAccountCode != "1010" || debitLine.EntryType != string(valueobject.EntryTypeDebit) || debitLine.Amount != "5000.0000" {
			t.Errorf("incorrect debit line: %+v", debitLine)
		}
		if creditLine.GLAccountCode != "1000" || creditLine.EntryType != string(valueobject.EntryTypeCredit) || creditLine.Amount != "5000.0000" {
			t.Errorf("incorrect credit line: %+v", creditLine)
		}
	})

	t.Run("Repayment Principal", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPrincipal, "1000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Cash (1000), Credit Principal (1010)
		if entry.Lines[0].GLAccountCode != "1000" || entry.Lines[1].GLAccountCode != "1010" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Repayment Interest", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentInterest, "200.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Cash (1000), Credit Interest Receivable (1020)
		if entry.Lines[0].GLAccountCode != "1000" || entry.Lines[1].GLAccountCode != "1020" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Repayment Fee", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentFee, "50.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Cash (1000), Credit Fee Income (4010)
		if entry.Lines[0].GLAccountCode != "1000" || entry.Lines[1].GLAccountCode != "4010" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Repayment Penalty", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPenalty, "30.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Cash (1000), Credit Penalty Income (4020)
		if entry.Lines[0].GLAccountCode != "1000" || entry.Lines[1].GLAccountCode != "4020" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Interest Accrual", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, "150.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Interest Receivable (1020), Credit Interest Income (4000)
		if entry.Lines[0].GLAccountCode != "1020" || entry.Lines[1].GLAccountCode != "4000" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Write-Off transaction", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeWriteOff, "10000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Bad Debt (5000), Credit Principal Portfolio (1010)
		if entry.Lines[0].GLAccountCode != "5000" || entry.Lines[1].GLAccountCode != "1010" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Fee Charge Capitalize", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeFeeCharge, "100.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		// Debit Principal Portfolio (1010), Credit Fee Income (4010)
		if entry.Lines[0].GLAccountCode != "1010" || entry.Lines[1].GLAccountCode != "4010" {
			t.Errorf("incorrect journal entry routing: %+v", entry.Lines)
		}
	})

	t.Run("Fee Charge Separate Billing (returns nil)", func(t *testing.T) {
		nonCapAccount := *account
		nonCapAccount.RestructureFeeHandling = "SEPARATE_BILLING"
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeFeeCharge, "100.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(&nonCapAccount, txn)
		if entry != nil {
			t.Errorf("expected nil entry, got %+v", entry)
		}
	})

	t.Run("Reversal Credit (returns Debit Cash, Credit Principal Portfolio)", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeCredit, valueobject.TransactionTypeReversal, "1000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		if entry.Lines[0].GLAccountCode != "1000" || entry.Lines[1].GLAccountCode != "1010" {
			t.Errorf("incorrect journal entry routing for reversal: %+v", entry.Lines)
		}
	})

	t.Run("Reversal Debit (returns Debit Principal Portfolio, Credit Cash)", func(t *testing.T) {
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeReversal, "5000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(account, txn)
		if entry == nil {
			t.Fatal("expected non-nil entry")
		}
		if entry.Lines[0].GLAccountCode != "1010" || entry.Lines[1].GLAccountCode != "1000" {
			t.Errorf("incorrect journal entry routing for reversal: %+v", entry.Lines)
		}
	})

	t.Run("Empty GL Code returns nil", func(t *testing.T) {
		emptyGLAcc := *account
		emptyGLAcc.GLPrincipalPortfolioCode = ""
		txn := entity.BuildCreditTransaction("comp-456", "acc-123", valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "5000.0000", "IDR", "Test")

		entry := BuildJournalEntryIfNeeded(&emptyGLAcc, txn)
		if entry != nil {
			t.Errorf("expected nil entry, got %+v", entry)
		}
	})
}
