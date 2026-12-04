package aggregate

import (
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
)

func expectedInterest(schedules []entity.InstallmentSchedule) decimal.Money {
	total := decimal.Zero()
	for _, s := range schedules {
		total = total.Add(decimal.MustParse(s.ExpectedInterestAmt))
	}
	return total
}

// A FLAT loan at 120% a year over 24 months schedules 2.4x the principal in interest. With the
// OJK cap at 100% of principal the schedule may hold at most the principal in interest.
func capLoan(capEnabled bool) *CreditAccount {
	return &CreditAccount{
		ID: "a", CompanyID: "c", State: valueobject.AccountStatePending, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureInstallment), CreditLimit: "1000000.0000",
		InterestRate: "1.2", InterestType: string(valueobject.InterestTypeFlat),
		RepaymentNumberOfInstallments: 24, RepaymentPeriodUnit: "MONTHS", DaysInYear: "365",
		EnableInterestPenaltyCap: capEnabled, InterestPenaltyCapPercentage: "1.0000",
	}
}

func TestDisburse_ScheduledInterestRespectsOJKCap(t *testing.T) {
	acc := capLoan(true)
	_, schedules, err := acc.Disburse(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), "u")
	if err != nil {
		t.Fatal(err)
	}
	if got := expectedInterest(schedules); !got.Equal(decimal.MustParse("1000000")) {
		t.Fatalf("scheduled interest %s, want exactly the cap 1000000", decimal.Format(got))
	}
	// Earlier installments keep their interest; the trim comes off the end.
	_, uncapped, _ := capLoan(false).Disburse(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), "u")
	if schedules[0].ExpectedInterestAmt != uncapped[0].ExpectedInterestAmt || schedules[0].DueInterestAmt != uncapped[0].ExpectedInterestAmt {
		t.Fatalf("first installment interest %s/%s, want unchanged %s", schedules[0].ExpectedInterestAmt, schedules[0].DueInterestAmt, uncapped[0].ExpectedInterestAmt)
	}
	last := schedules[len(schedules)-1]
	if last.ExpectedInterestAmt != "0.0000" || last.DueInterestAmt != "0.0000" {
		t.Fatalf("last installment interest %s/%s, want 0", last.ExpectedInterestAmt, last.DueInterestAmt)
	}
	principal := decimal.Zero()
	for _, s := range schedules {
		principal = principal.Add(decimal.MustParse(s.ExpectedPrincipalAmt))
		if decimal.MustParse(s.ExpectedInterestAmt).IsNegative() {
			t.Fatalf("negative interest on installment %d", s.InstallmentNumber)
		}
	}
	if !principal.Equal(decimal.MustParse("1000000")) {
		t.Fatalf("principal %s changed", decimal.Format(principal))
	}
}

func TestDisburse_ScheduledInterestUncappedWhenCapOff(t *testing.T) {
	acc := capLoan(false)
	_, schedules, err := acc.Disburse(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), "u")
	if err != nil {
		t.Fatal(err)
	}
	if got := expectedInterest(schedules); !got.GreaterThan(decimal.MustParse("2000000")) {
		t.Fatalf("scheduled interest %s, want the uncapped amount (above 2000000)", decimal.Format(got))
	}
}

// Penalty headroom counts the interest the schedule commits the borrower to, not only what has been
// billed so far: otherwise penalties fill the room that future interest needs, and the total ends
// above the cap.
func TestAccruePenalty_CountsScheduledInterestTowardsCap(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	acc := &CreditAccount{
		ID: "a", CompanyID: "c", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		OriginalPrincipal: "1000.0000", PenaltyRate: "0.0100",
		EnableInterestPenaltyCap: true, InterestPenaltyCapPercentage: "1.0000",
		PaidInterest: "0.0000", DueInterest: "10.0000", PaidPenalty: "0.0000", DuePenalty: "0.0000",
	}
	schedules := []entity.InstallmentSchedule{
		{InstallmentNumber: 1, State: valueobject.ScheduleStateLate, DaysPastDue: 5, DuePrincipalAmt: "500.0000",
			ExpectedInterestAmt: "10.0000", DueInterestAmt: "10.0000", PaidInterestAmt: "0.0000", DuePenaltyAmt: "0.0000"},
		{InstallmentNumber: 2, State: valueobject.ScheduleStatePending, DuePrincipalAmt: "500.0000",
			ExpectedInterestAmt: "988.0000", DueInterestAmt: "988.0000", PaidInterestAmt: "0.0000", DuePenaltyAmt: "0.0000"},
	}
	txns := acc.AccruePenalty(schedules, now, "u", "EOD")
	if len(txns) != 1 || txns[0].Amount != "2.0000" {
		t.Fatalf("penalty %+v, want 2.0000 (cap 1000 - 998 scheduled interest)", txns)
	}
}
