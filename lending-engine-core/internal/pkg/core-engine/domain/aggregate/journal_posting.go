package aggregate

import (
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// BuildJournalEntryIfNeeded evaluates a credit transaction and constructs the matching double-entry entity.JournalEntry if required.
// This is a pure domain function with no I/O or repository dependencies, strictly adhering to clean DDD boundaries.
func BuildJournalEntryIfNeeded(account *CreditAccount, txn *entity.CreditTransaction) *entity.JournalEntry {
	if !account.EnableJournalEntries {
		return nil
	}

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

	case valueobject.TransactionTypeWriteOff:
		debitAccountCode = account.GLBadDebtExpenseCode
		creditAccountCode = account.GLPrincipalPortfolioCode

	case valueobject.TransactionTypeFeeCharge:
		if account.RestructureFeeHandling == string(valueobject.RestructureFeeHandlingCapitalize) {
			debitAccountCode = account.GLPrincipalPortfolioCode
			creditAccountCode = account.GLFeeIncomeCode
		} else {
			return nil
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
		return nil
	}

	if debitAccountCode == "" || creditAccountCode == "" {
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
