package aggregate

import (
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// F-13: a manual ledger entry must be a known, non-balance-moving type with a positive
// amount in the account's currency.
func TestValidateManualTransaction(t *testing.T) {
	acc := &CreditAccount{CurrencyCode: "IDR"}
	debit, credit := valueobject.EntryTypeDebit, valueobject.EntryTypeCredit

	tests := []struct {
		name     string
		entry    valueobject.EntryType
		typ      valueobject.TransactionType
		amount   string
		currency string
		wantErr  error
	}{
		{"fee charge is allowed", debit, valueobject.TransactionTypeFeeCharge, "500.0000", "IDR", nil},
		{"unknown type", credit, "NOT_A_REAL_TYPE", "5.0000", "IDR", ErrManualTransactionNotAllowed},
		{"negative amount", debit, valueobject.TransactionTypeFeeCharge, "-5", "IDR", ErrManualTransactionNotAllowed},
		{"zero amount", debit, valueobject.TransactionTypeFeeCharge, "0", "IDR", ErrManualTransactionNotAllowed},
		{"not a number", debit, valueobject.TransactionTypeFeeCharge, "abc", "IDR", ErrManualTransactionNotAllowed},
		{"bad entry type", "SIDEWAYS", valueobject.TransactionTypeFeeCharge, "5", "IDR", ErrManualTransactionNotAllowed},
		{"repayment must use the payment operation", credit, valueobject.TransactionTypeRepaymentPrincipal, "500000.0000", "IDR", ErrManualTransactionNotAllowed},
		{"disbursement must use the disburse operation", debit, valueobject.TransactionTypeDisbursement, "1.0000", "IDR", ErrManualTransactionNotAllowed},
		{"write-off must use the write-off operation", debit, valueobject.TransactionTypeWriteOff, "1.0000", "IDR", ErrManualTransactionNotAllowed},
		{"wrong currency", debit, valueobject.TransactionTypeFeeCharge, "5", "USD", ErrCurrencyMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := acc.ValidateManualTransaction(tt.entry, tt.typ, tt.amount, tt.currency)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}
