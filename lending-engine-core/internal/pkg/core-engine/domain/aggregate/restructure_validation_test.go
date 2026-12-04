package aggregate

import (
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

func restructurableAccount() *CreditAccount {
	return &CreditAccount{
		ID: "a", CompanyID: "c", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureInstallment), InterestType: string(valueobject.InterestTypeDecliningBalance),
		EodBalancePrincipal: "1000000.0000", OriginalPrincipal: "1000000.0000", InterestRate: "0.12",
		RepaymentNumberOfInstallments: 3, RepaymentPeriodUnit: "MONTHS", DaysInYear: "365", MaxRestructureCount: 2,
		DueFee: "0.0000",
	}
}

// F-19: terms that would leave the account without a usable schedule are refused up front, and
// the account is left untouched.
func TestRestructure_RejectsBadTerms(t *testing.T) {
	tests := []struct {
		name         string
		rate         string
		installments int
		fee          string
	}{
		{"zero installments", "0.10", 0, ""},
		{"negative installments", "0.10", -3, ""},
		{"empty rate", "", 6, ""},
		{"non numeric rate", "abc", 6, ""},
		{"negative rate", "-0.1", 6, ""},
		{"negative fee", "0.10", 6, "-5"},
		{"non numeric fee", "0.10", 6, "lots"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc := restructurableAccount()
			schedules := []entity.InstallmentSchedule{{ID: "s1", InstallmentNumber: 1, State: valueobject.ScheduleStatePending, DuePrincipalAmt: "500000", ExpectedPrincipalAmt: "500000", ExpectedInterestAmt: "5000"}}

			_, err := acc.Restructure(schedules, time.Now(), tt.rate, tt.installments, tt.fee)

			if !errors.Is(err, ErrInvalidRestructure) {
				t.Fatalf("expected ErrInvalidRestructure, got %v", err)
			}
			if schedules[0].State != valueobject.ScheduleStatePending {
				t.Fatalf("schedule must not be touched, state=%s", schedules[0].State)
			}
			if acc.RestructureCount != 0 || acc.InterestRate != "0.12" || acc.RepaymentNumberOfInstallments != 3 {
				t.Fatalf("account changed: count=%d rate=%s n=%d", acc.RestructureCount, acc.InterestRate, acc.RepaymentNumberOfInstallments)
			}
		})
	}
}

func TestRestructure_ValidTermsStillWork(t *testing.T) {
	acc := restructurableAccount()
	schedules := []entity.InstallmentSchedule{{ID: "s1", InstallmentNumber: 1, State: valueobject.ScheduleStatePending, DuePrincipalAmt: "500000"}}
	newSchedules, err := acc.Restructure(schedules, time.Now(), "0.10", 6, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(newSchedules) != 6 || acc.RestructureCount != 1 || acc.InterestRate != "0.10" {
		t.Fatalf("unexpected result: %d schedules, count=%d rate=%s", len(newSchedules), acc.RestructureCount, acc.InterestRate)
	}
}

func TestValidateRestructureOverrides(t *testing.T) {
	for _, ok := range [][2]string{{"", ""}, {"LAST_INSTALLMENT", "CAPITALIZE"}, {"PRO_RATA", "SEPARATE_BILLING"}, {"PROPORTIONAL", ""}} {
		if err := ValidateRestructureOverrides(ok[0], ok[1]); err != nil {
			t.Errorf("%v should be accepted: %v", ok, err)
		}
	}
	for _, bad := range [][2]string{{"WHATEVER", ""}, {"", "SOMETIMES"}} {
		if err := ValidateRestructureOverrides(bad[0], bad[1]); !errors.Is(err, ErrInvalidRestructure) {
			t.Errorf("%v should be refused, got %v", bad, err)
		}
	}
}
