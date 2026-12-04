package usecase

import (
	"errors"
	"testing"

	"github.com/crediq/core/pkg/validation"
)

func TestValidateProductRates(t *testing.T) {
	tests := []struct {
		name              string
		interest, penalty string
		capEnabled        bool
		capPct            string
		ok                bool
	}{
		{"typical", "0.12", "0.001", true, "1.0", true},
		{"unset rates are defaulted later", "", "", false, "", true},
		{"zero interest is allowed", "0", "0", false, "", true},
		{"interest typed as percent", "12", "0.001", false, "", false},
		{"interest negative", "-0.1", "0.001", false, "", false},
		{"interest not a number", "twelve", "0.001", false, "", false},
		{"penalty typed as percent", "0.12", "5", false, "", false},
		{"cap typed as percent (the demo app bug)", "0.12", "0.001", true, "100", false},
		{"cap missing while enabled", "0.12", "0.001", true, "", false},
		{"cap zero while enabled", "0.12", "0.001", true, "0", false},
		{"cap ignored while disabled", "0.12", "0.001", false, "100", true},
		{"cap above 100% but sane", "0.12", "0.001", true, "2.0", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProductRates(tt.interest, tt.penalty, tt.capEnabled, tt.capPct)
			if tt.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.ok && !errors.Is(err, validation.ErrInvalid) {
				t.Fatalf("expected ErrInvalid, got %v", err)
			}
		})
	}
}

// F-42: minimum_payment_percentage is a fraction of the statement balance (0.10 means 10%). The UI
// console sent "10", which would have asked for 1000% of the balance.
func TestValidateMinimumPaymentPercentage(t *testing.T) {
	for v, ok := range map[string]bool{
		"":     true, // statement accounts then use the 10% default
		"0":    true,
		"0.10": true,
		"1":    true,
		"10":   false,
		"-0.1": false,
		"ten":  false,
	} {
		err := validation.Fraction("minimum_payment_percentage", v, 1, true)
		if gotErr := validateMinimumPayment(v); (gotErr == nil) != ok || (err == nil) != ok {
			t.Errorf("%q: got %v, want ok=%v", v, gotErr, ok)
		}
	}
}
