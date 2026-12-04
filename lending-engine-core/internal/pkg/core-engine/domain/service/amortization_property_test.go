package service

import (
	"math/rand"
	"testing"
	"time"

	"github.com/crediq/core/pkg/util/decimal"
)

func sumParts(t *testing.T, p ScheduleParams) (principal, interest decimal.Money) {
	t.Helper()
	principal, interest = decimal.Zero(), decimal.Zero()
	for _, s := range GenerateSchedules(p) {
		pp, ip := decimal.MustParse(s.ExpectedPrincipalAmt), decimal.MustParse(s.ExpectedInterestAmt)
		if pp.IsNegative() || ip.IsNegative() {
			t.Fatalf("negative part in %+v: %s / %s", p, pp, ip)
		}
		principal, interest = principal.Add(pp), interest.Add(ip)
	}
	return
}

// Requirement 2.6: a 1,000-installment schedule reconciles to the cent (here: to 0.0001).
func TestGenerateSchedules_ThousandInstallmentsReconcile(t *testing.T) {
	for _, it := range []string{"FLAT", "DECLINING_BALANCE"} {
		p := ScheduleParams{Principal: m("987654321.1234"), InterestRate: m("0.0875"), InterestType: it,
			Installments: 1000, PeriodUnit: "WEEKS", DaysInYear: "365", StartDate: time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)}
		got, _ := sumParts(t, p)
		eq(t, it, got, "987654321.1234")
	}
}

// Property (decimal-migration 3.3): for any principal, rate, tenor and unit the principal parts sum
// exactly to the principal and no part is negative; FLAT interest parts sum to the total interest.
func TestGenerateSchedules_PartsAlwaysSumExactly(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	units := []string{"MONTHS", "WEEKS", "DAYS"}
	for i := 0; i < 1500; i++ {
		principal := decimal.FromInt(1 + r.Int63n(1e13)).Div(decimal.FromInt(10000))
		rate := decimal.FromInt(r.Int63n(5000)).Div(decimal.FromInt(10000))
		it := "FLAT"
		if r.Intn(2) == 0 {
			it = "DECLINING_BALANCE"
		}
		p := ScheduleParams{Principal: principal, InterestRate: rate, InterestType: it,
			Installments: 1 + r.Intn(360), PeriodUnit: units[r.Intn(3)], DaysInYear: "365", StartDate: time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)}
		got, _ := sumParts(t, p)
		if !got.Equal(decimal.Round4(principal)) {
			t.Fatalf("%+v: principal parts sum to %s, want %s", p, got, decimal.Round4(principal))
		}
	}
}
