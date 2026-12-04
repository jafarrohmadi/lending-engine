// Package golden holds snapshot tests of the money calculations: schedules, the repayment
// waterfall, accruals and the OJK cap. They are the regression net for the decimal migration:
// every numeric difference shows up as a diff against testdata/*.golden.json and is reviewed.
//
// Regenerate after a reviewed change with: go test ./internal/pkg/core-engine/golden/ -update
package golden

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// start is a fixed disbursement date: 31 Jan exercises the end-of-month anchoring.
var start = time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC)

func check(t *testing.T, name string, got any) {
	t.Helper()
	data, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	path := filepath.Join("testdata", name+".golden.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden file %s (run with -update): %v", path, err)
	}
	if string(want) != string(data) {
		t.Errorf("%s differs from the golden file.\n--- want\n%s\n--- got\n%s", path, want, data)
	}
}

type scheduleRow struct {
	N         int    `json:"n"`
	Due       string `json:"due"`
	Principal string `json:"principal"`
	Interest  string `json:"interest"`
}

type scheduleSnap struct {
	Rows []scheduleRow `json:"rows"`
}

func snapSchedules(s []entity.InstallmentSchedule) scheduleSnap {
	var out scheduleSnap
	for _, x := range s {
		out.Rows = append(out.Rows, scheduleRow{x.InstallmentNumber, x.DueDate.Format("2006-01-02"), x.ExpectedPrincipalAmt, x.ExpectedInterestAmt})
	}
	return out
}

func TestGolden_Schedules(t *testing.T) {
	cases := []struct {
		name         string
		principal    float64
		rate         float64
		interestType string
		n            int
		unit         string
		days         string
	}{
		{"flat_10m_12pct_12m", 10_000_000, 0.12, "FLAT", 12, "MONTHS", "360"},
		{"declining_10m_12pct_12m", 10_000_000, 0.12, "DECLINING_BALANCE", 12, "MONTHS", "360"},
		{"declining_3m_24pct_3m", 3_000_000, 0.24, "DECLINING_BALANCE", 3, "MONTHS", "365"},
		{"flat_1000_7pct_7m_uneven", 1000, 0.07, "FLAT", 7, "MONTHS", "365"},
		{"declining_1000_7pct_7m_uneven", 1000, 0.07, "DECLINING_BALANCE", 7, "MONTHS", "365"},
		{"declining_500m_5_5pct_240m", 500_000_000, 0.055, "DECLINING_BALANCE", 240, "MONTHS", "365"},
		{"flat_weekly_1m_10pct_6w", 1_000_000, 0.10, "FLAT", 6, "WEEKS", "365"},
		{"bullet_daily_500k_3pct", 500_000, 0.03, "FLAT", 1, "DAYS", "365"},
		{"zero_rate_100k_4m", 100_000, 0, "DECLINING_BALANCE", 4, "MONTHS", "365"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := service.GenerateSchedules(service.ScheduleParams{
				CompanyID: "co", AccountID: "acc", Principal: decimal.FromFloat(tc.principal), InterestRate: decimal.FromFloat(tc.rate),
				InterestType: tc.interestType, Installments: tc.n, PeriodUnit: tc.unit, DaysInYear: tc.days, StartDate: start,
			})
			check(t, "schedule_"+tc.name, snapSchedules(s))
		})
	}
}

// ---- Waterfall ----

type amounts struct {
	DuePrincipal, DueInterest, DueFee, DuePenalty     string
	PaidPrincipal, PaidInterest, PaidFee, PaidPenalty string
	State                                             string
}

type txnRow struct {
	Type   string `json:"type"`
	Amount string `json:"amount"`
	OnRow  int    `json:"on_installment,omitempty"`
}

type paymentSnap struct {
	Remaining           string    `json:"remaining"`
	Transactions        []txnRow  `json:"transactions"`
	Schedules           []amounts `json:"schedules"`
	AccountState        string    `json:"account_state"`
	EodBalancePrincipal string    `json:"eod_balance_principal"`
	AdvancePayment      string    `json:"advance_payment_balance"`
}

func loanAccount(interestType string, n int, overpayment string) *aggregate.CreditAccount {
	return &aggregate.CreditAccount{
		ID: "acc", CompanyID: "co", State: valueobject.AccountStatePending, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureInstallment), InterestType: interestType,
		InterestRate: "0.24", DaysInYear: "365", CreditLimit: "1200000.0000", RepaymentNumberOfInstallments: n,
		RepaymentPeriodUnit: "MONTHS", RepaymentAllocationOrder: "PENALTY,FEE,INTEREST,PRINCIPAL",
		OverpaymentHandling: overpayment, PenaltyRate: "0.001", DefaultDPDThreshold: 90,
		DueInterest: "0.0000", DuePrincipal: "0.0000", DueFee: "0.0000", DuePenalty: "0.0000",
		PaidInterest: "0.0000", PaidPrincipal: "0.0000", PaidFee: "0.0000", PaidPenalty: "0.0000",
		AdvancePaymentBalance: "0.0000", ReservedAmount: "0.0000",
	}
}

func snapPayment(acc *aggregate.CreditAccount, schedules []entity.InstallmentSchedule, remaining decimal.Money, txns []entity.CreditTransaction) paymentSnap {
	ids := map[string]int{}
	for _, s := range schedules {
		ids[s.ID] = s.InstallmentNumber
	}
	out := paymentSnap{Remaining: decimal.Format(remaining), AccountState: string(acc.State), EodBalancePrincipal: acc.EodBalancePrincipal, AdvancePayment: acc.AdvancePaymentBalance}
	for _, x := range txns {
		row := txnRow{Type: string(x.TransactionType), Amount: x.Amount}
		if x.ScheduleID != nil {
			row.OnRow = ids[*x.ScheduleID]
		}
		out.Transactions = append(out.Transactions, row)
	}
	for _, s := range schedules {
		out.Schedules = append(out.Schedules, amounts{s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt, s.PaidPrincipalAmt, s.PaidInterestAmt, s.PaidFeeAmt, s.PaidPenaltyAmt, string(s.State)})
	}
	return out
}

func TestGolden_Waterfall(t *testing.T) {
	cases := []struct {
		name        string
		interest    string
		overpayment string
		penaltyOn1  string
		payments    []float64
	}{
		{"partial_first_installment", "DECLINING_BALANCE", "ADVANCE_PAYMENT", "", []float64{100_000}},
		{"exact_first_installment", "FLAT", "ADVANCE_PAYMENT", "", []float64{424_000}},
		{"spans_two_installments", "FLAT", "ADVANCE_PAYMENT", "", []float64{600_000}},
		{"penalty_first_then_interest", "FLAT", "ADVANCE_PAYMENT", "1234.5678", []float64{50_000}},
		{"several_payments", "DECLINING_BALANCE", "ADVANCE_PAYMENT", "", []float64{0.0001, 333_333.3333, 0.3333, 99_999.99}},
		{"overpayment_advance", "FLAT", "ADVANCE_PAYMENT", "", []float64{2_000_000}},
		{"overpayment_principal_reduction", "FLAT", "PRINCIPAL_REDUCTION", "", []float64{2_000_000}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			acc := loanAccount(tc.interest, 3, tc.overpayment)
			_, schedules, err := acc.Disburse(start, "u")
			if err != nil {
				t.Fatal(err)
			}
			if tc.penaltyOn1 != "" {
				schedules[0].DuePenaltyAmt = tc.penaltyOn1
			}
			var all []entity.CreditTransaction
			remaining := decimal.Zero()
			for _, p := range tc.payments {
				var txns []entity.CreditTransaction
				remaining, txns = acc.ProcessInstallmentPayment(schedules, decimal.FromFloat(p), "u", "pay")
				all = append(all, txns...)
				if remaining.IsPositive() {
					if err := acc.ProcessOverpayment(remaining); err != nil {
						t.Fatal(err)
					}
				}
			}
			acc.UpdateDueAmounts(schedules)
			acc.CheckForClosure(schedules)
			check(t, "waterfall_"+tc.name, snapPayment(acc, schedules, remaining, all))
		})
	}
}

func TestGolden_StatementWaterfall(t *testing.T) {
	acc := &aggregate.CreditAccount{
		ID: "card", CompanyID: "co", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureStatement), RepaymentAllocationOrder: "PENALTY,FEE,INTEREST,PRINCIPAL",
		OverpaymentHandling: "ADVANCE_PAYMENT", EodBalancePrincipal: "800000.0000", AdvancePaymentBalance: "0.0000",
	}
	mk := func(id string, due time.Time, p, i, f, pen string) entity.BillingStatement {
		return entity.BillingStatement{ID: id, State: valueobject.StatementStateIssued, DueDate: due, StatementDate: due.AddDate(0, 0, -15),
			DuePrincipalAmt: p, DueInterestAmt: i, DueFeeAmt: f, DuePenaltyAmt: pen,
			PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000"}
	}
	statements := []entity.BillingStatement{
		mk("st-2", start.AddDate(0, 1, 0), "300000.0000", "6000.0000", "0.0000", "0.0000"),
		mk("st-1", start, "500000.0000", "10000.0000", "5000.0000", "1500.5000"),
	}
	remaining, txns := acc.ProcessStatementPayment(statements, decimal.MustParse("700000.25"), "u", "pay")
	type stmt struct{ ID, Principal, Interest, Fee, Penalty, PaidPrincipal, PaidInterest, PaidFee, PaidPenalty, State string }
	out := struct {
		Remaining    string
		Transactions []txnRow
		Statements   []stmt
		Balance      string
		Advance      string
	}{Remaining: decimal.Format(remaining), Balance: acc.EodBalancePrincipal, Advance: acc.AdvancePaymentBalance}
	for _, x := range txns {
		out.Transactions = append(out.Transactions, txnRow{Type: string(x.TransactionType), Amount: x.Amount})
	}
	for _, s := range statements {
		out.Statements = append(out.Statements, stmt{s.ID, s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt, s.PaidPrincipalAmt, s.PaidInterestAmt, s.PaidFeeAmt, s.PaidPenaltyAmt, string(s.State)})
	}
	check(t, "statement_waterfall", out)
}

// ---- Accruals and the OJK cap ----

type accrualDay struct {
	Day       string   `json:"day"`
	Penalty   string   `json:"penalty_accrued,omitempty"`
	Interest  string   `json:"interest_recognised,omitempty"`
	DueTotals []string `json:"due_principal_interest_penalty"`
	State     string   `json:"state"`
}

func TestGolden_PenaltyAndCap(t *testing.T) {
	for _, capOn := range []bool{false, true} {
		name := "penalty_no_cap"
		if capOn {
			name = "penalty_with_cap"
		}
		t.Run(name, func(t *testing.T) {
			acc := loanAccount("FLAT", 3, "ADVANCE_PAYMENT")
			acc.PenaltyRate = "0.05"
			acc.ArrearsTolerancePeriod = 3
			acc.EnableInterestPenaltyCap = capOn
			acc.InterestPenaltyCapPercentage = "0.4"
			_, schedules, err := acc.Disburse(start, "u")
			if err != nil {
				t.Fatal(err)
			}
			recognised := decimal.Zero()
			var days []accrualDay
			for d := 0; d <= 90; d += 5 {
				now := start.AddDate(0, 1, d) // from the first due date on
				acc.LateDetection(schedules, now)
				it := acc.RecognizeEarnedInterest(schedules, recognised, now, "eod")
				pt := acc.AccruePenalty(schedules, now, "u", "eod")
				acc.UpdateDueAmounts(schedules)
				acc.CheckForDefault(now)
				row := accrualDay{Day: now.Format("2006-01-02"), DueTotals: []string{acc.DuePrincipal, acc.DueInterest, acc.DuePenalty}, State: string(acc.State)}
				for _, x := range it {
					row.Interest = x.Amount
					recognised = recognised.Add(decimal.MustParse(x.Amount))
				}
				for _, x := range pt {
					row.Penalty = x.Amount
				}
				days = append(days, row)
			}
			check(t, name, days)
		})
	}
}

func TestGolden_StatementAccrual(t *testing.T) {
	acc := &aggregate.CreditAccount{
		ID: "card", CompanyID: "co", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureStatement), InterestType: "DECLINING_BALANCE",
		InterestRate: "0.30", PenaltyRate: "0.002", DaysInYear: "365", EodBalancePrincipal: "1000000.0000",
		OriginalPrincipal: "1000000.0000", ArrearsTolerancePeriod: 0, DefaultDPDThreshold: 90,
		DueInterest: "0.0000", DuePenalty: "0.0000", PaidInterest: "0.0000", PaidPenalty: "0.0000",
		EnableInterestPenaltyCap: true, InterestPenaltyCapPercentage: "1.0",
	}
	last := start
	acc.LastInterestAppliedDate = &last
	statements := []entity.BillingStatement{{
		ID: "st-1", State: valueobject.StatementStateIssued, StatementDate: start, DueDate: start.AddDate(0, 0, 15),
		DuePrincipalAmt: "1000000.0000", DueInterestAmt: "0.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
		TotalInterest: "0.0000", PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000",
	}}
	var days []accrualDay
	for d := 1; d <= 40; d += 3 {
		now := start.AddDate(0, 0, d)
		acc.LateDetectionStatement(statements, now)
		it := acc.AccrueInterestStatement(statements, now, "u", "eod")
		pt := acc.AccruePenaltyStatement(statements, now, "u", "eod")
		acc.UpdateDueAmountsStatement(statements)
		row := accrualDay{Day: now.Format("2006-01-02"), DueTotals: []string{statements[0].DuePrincipalAmt, statements[0].DueInterestAmt, statements[0].DuePenaltyAmt}, State: string(acc.State)}
		for _, x := range it {
			row.Interest = x.Amount
		}
		for _, x := range pt {
			row.Penalty = x.Amount
		}
		days = append(days, row)
	}
	check(t, "statement_accrual", days)
}

func TestGolden_EarlySettlementAndWriteOff(t *testing.T) {
	acc := loanAccount("DECLINING_BALANCE", 6, "ADVANCE_PAYMENT")
	_, schedules, err := acc.Disburse(start, "u")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = acc.ProcessInstallmentPayment(schedules, decimal.FromInt(150_000), "u", "pay")
	acc.UpdateDueAmounts(schedules)
	now := start.AddDate(0, 1, 12)
	p, i, f, pen, w, tot := acc.GenerateEarlySettlementQuote(schedules, now)
	quote := map[string]string{"principal": decimal.Format(p), "interest": decimal.Format(i), "fees": decimal.Format(f), "penalties": decimal.Format(pen), "waiver": decimal.Format(w), "total": decimal.Format(tot)}

	wo := loanAccount("FLAT", 6, "ADVANCE_PAYMENT")
	_, woSchedules, _ := wo.Disburse(start, "u")
	_, _ = wo.ProcessInstallmentPayment(woSchedules, decimal.FromInt(90_000), "u", "pay")
	woSchedules[0].DuePenaltyAmt = "4321.1234"
	wo.State = valueobject.AccountStateDefault
	txns, err := wo.WriteOff(woSchedules, nil, decimal.MustParse("75000.5"), start.AddDate(0, 9, 0))
	if err != nil {
		t.Fatal(err)
	}
	var woRows []txnRow
	for _, x := range txns {
		woRows = append(woRows, txnRow{Type: string(x.TransactionType), Amount: x.Amount})
	}
	check(t, "early_settlement_and_write_off", map[string]any{"quote": quote, "write_off": woRows})
}

func TestGolden_FundingAllocation(t *testing.T) {
	cases := map[string]struct {
		total  float64
		limits []float64
	}{
		"even_three":   {1_000_000, []float64{1_000_000, 1_000_000, 1_000_000}},
		"uneven":       {1_000_000, []float64{700_000, 200_000, 500_000}},
		"thirds_cents": {100, []float64{1, 1, 1}},
		"exceeds":      {5_000, []float64{1_000, 2_000}},
	}
	out := map[string][]string{}
	for name, tc := range cases {
		limits := make([]decimal.Money, len(tc.limits))
		for i, l := range tc.limits {
			limits[i] = decimal.FromFloat(l)
		}
		for _, v := range service.DistributeAmount(decimal.FromFloat(tc.total), limits) {
			out[name] = append(out[name], decimal.Format(v))
		}
	}
	check(t, "funding_allocation", out)
}
