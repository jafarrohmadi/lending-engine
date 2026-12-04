package usecase

import (
	"errors"
	"testing"

	"github.com/crediq/core/pkg/validation"
)

// F-28: the schedule generator only moves due dates by DAYS, WEEKS or MONTHS. With an empty unit
// or YEARS it falls back to monthly due dates while flat interest is computed for N days or N
// years, so the installments and the interest disagree. Such products are refused.
func TestValidateRepaymentPeriodUnit(t *testing.T) {
	tests := []struct {
		name      string
		structure string
		unit      string
		ok        bool
	}{
		{"installment months", "INSTALLMENT_BASED", "MONTHS", true},
		{"installment weeks", "INSTALLMENT_BASED", "WEEKS", true},
		{"bullet days", "BULLET_REPAYMENT", "DAYS", true},
		{"installment empty", "INSTALLMENT_BASED", "", false},
		{"bullet empty", "BULLET_REPAYMENT", "", false},
		{"installment years", "INSTALLMENT_BASED", "YEARS", false},
		{"installment unknown", "INSTALLMENT_BASED", "FORTNIGHT", false},
		{"lower case is not accepted", "INSTALLMENT_BASED", "months", false},
		{"statement may omit the unit", "STATEMENT_BASED", "", true},
		{"statement with months", "STATEMENT_BASED", "MONTHS", true},
		{"statement with years", "STATEMENT_BASED", "YEARS", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRepaymentPeriodUnit(tt.structure, tt.unit)
			if tt.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.ok && !errors.Is(err, validation.ErrInvalid) {
				t.Fatalf("expected ErrInvalid, got %v", err)
			}
		})
	}
}
