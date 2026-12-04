package aggregate

import (
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// journalAccountsFor returns the GL account to debit and the one to credit for a transaction, and
// false when the transaction type is not posted to the ledger.
func journalAccountsFor(account *CreditAccount, txn *entity.CreditTransaction) (string, string, bool) {
	var debitAccountCode string
	var creditAccountCode string

	switch txn.TransactionType {
	case valueobject.TransactionTypeDisbursement:
		debitAccountCode = account.GLPrincipalPortfolioCode
		creditAccountCode = account.GLCashAccountCode

	case valueobject.TransactionTypeRepaymentPrincipal:
		debitAccountCode = account.GLCashAccountCode
		creditAccountCode = account.GLPrincipalPortfolioCode

	case valueobject.TransactionTypeRepaymentInterest:
		debitAccountCode = account.GLCashAccountCode
		creditAccountCode = account.GLInterestReceivableCode

	case valueobject.TransactionTypeInterestAccrual:
		debitAccountCode = account.GLInterestReceivableCode
		creditAccountCode = account.GLInterestIncomeCode

	case valueobject.TransactionTypeRepaymentPenalty:
		debitAccountCode = account.GLCashAccountCode
		creditAccountCode = account.GLPenaltyIncomeCode

	case valueobject.TransactionTypeRepaymentFee:
		debitAccountCode = account.GLCashAccountCode
		creditAccountCode = account.GLFeeIncomeCode

	case valueobject.TransactionTypeOverpayment:
		// The cash came in. Applied to principal it reduces the portfolio; held as an advance it is
		// owed back to the borrower until used, so it is a liability.
		debitAccountCode = account.GLCashAccountCode
		if account.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
			creditAccountCode = account.GLPrincipalPortfolioCode
		} else {
			creditAccountCode = account.GLAdvancePaymentCode
		}

	case valueobject.TransactionTypeOverpaymentAdvance:
		// The excess of a principal reduction beyond the principal owed: held for the borrower.
		debitAccountCode = account.GLCashAccountCode
		creditAccountCode = account.GLAdvancePaymentCode

	case valueobject.TransactionTypeWriteOff:
		debitAccountCode = account.GLBadDebtExpenseCode
		creditAccountCode = account.GLPrincipalPortfolioCode

	case valueobject.TransactionTypeWriteOffInterest:
		debitAccountCode = account.GLBadDebtExpenseCode
		creditAccountCode = account.GLInterestReceivableCode

	// WRITE_OFF_PENALTY and WRITE_OFF_FEE are not posted: penalty and fee income is recognised
	// only when paid (cash basis), so there is no receivable to reverse.

	case valueobject.TransactionTypeFeeCharge:
		if account.RestructureFeeHandling == string(valueobject.RestructureFeeHandlingCapitalize) {
			if txn.EntryType == valueobject.EntryTypeCredit {
				debitAccountCode = account.GLFeeIncomeCode
				creditAccountCode = account.GLPrincipalPortfolioCode
			} else {
				debitAccountCode = account.GLPrincipalPortfolioCode
				creditAccountCode = account.GLFeeIncomeCode
			}
		} else {
			return "", "", false
		}

	case valueobject.TransactionTypeReversal:
		// Reversal of disbursement or repayment
		if txn.EntryType == valueobject.EntryTypeCredit {
			debitAccountCode = account.GLCashAccountCode
			creditAccountCode = account.GLPrincipalPortfolioCode
		} else {
			debitAccountCode = account.GLPrincipalPortfolioCode
			creditAccountCode = account.GLCashAccountCode
		}

	default:
		return "", "", false
	}

	if debitAccountCode == "" || creditAccountCode == "" {
		return "", "", false
	}
	return debitAccountCode, creditAccountCode, true
}

// BuildJournalEntryIfNeeded evaluates a credit transaction and constructs the matching double-entry entity.JournalEntry if required.
// This is a pure domain function with no I/O or repository dependencies, strictly adhering to clean DDD boundaries.
func BuildJournalEntryIfNeeded(account *CreditAccount, txn *entity.CreditTransaction) *entity.JournalEntry {
	if !account.EnableJournalEntries {
		return nil
	}

	debitAccountCode, creditAccountCode, ok := journalAccountsFor(account, txn)
	if !ok {
		return nil
	}

	entry := entity.BuildJournalEntry(
		account.CompanyID,
		account.ID,
		txn.ID,
		fmt.Sprintf("Journal entry for transaction %s of type %s", txn.ID, txn.TransactionType),
		txn.CreatedAt,
	)

	debitLine := entity.BuildJournalLine(entry.ID, debitAccountCode, string(valueobject.EntryTypeDebit), txn.Amount)
	creditLine := entity.BuildJournalLine(entry.ID, creditAccountCode, string(valueobject.EntryTypeCredit), txn.Amount)
	entry.Lines = []entity.JournalLine{debitLine, creditLine}

	return entry
}

// BuildReversalJournalEntry returns the entry that exactly undoes the posting of an original
// transaction: same GL accounts, debit and credit swapped, same amount. It is linked to the
// reversal transaction. Reversing a payment posts one of these per allocated component, so each
// GL account (cash, principal, interest receivable, penalty and fee income) returns to where it
// was, instead of one cash-versus-principal entry for the whole payment. Returns nil when the
// original was never posted (journals off, or a type that is not posted).
func BuildReversalJournalEntry(account *CreditAccount, original *entity.CreditTransaction, reversalTxnID string, at time.Time) *entity.JournalEntry {
	if !account.EnableJournalEntries {
		return nil
	}
	debitAccountCode, creditAccountCode, ok := journalAccountsFor(account, original)
	if !ok {
		return nil
	}

	entry := entity.BuildJournalEntry(
		account.CompanyID,
		account.ID,
		reversalTxnID,
		fmt.Sprintf("Reversal of transaction %s of type %s", original.ID, original.TransactionType),
		at,
	)
	entry.Lines = []entity.JournalLine{
		entity.BuildJournalLine(entry.ID, creditAccountCode, string(valueobject.EntryTypeDebit), original.Amount),
		entity.BuildJournalLine(entry.ID, debitAccountCode, string(valueobject.EntryTypeCredit), original.Amount),
	}
	return entry
}
