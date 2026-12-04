package aggregate

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/event"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
)

// Two monthly installments of 500 principal + 100 interest, starting 1 Jan 2026.
// Installment 1 runs 1 Jan to 31 Jan (30 days), installment 2 runs 31 Jan to 2 Mar (30 days).
func twoInstallments() []entity.InstallmentSchedule {
	s1Start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s1Due := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)
	s2Start := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	s2Due := time.Date(2026, 3, 2, 23, 59, 59, 0, time.UTC)
	mk := func(id string, n int, start, due time.Time) entity.InstallmentSchedule {
		return entity.InstallmentSchedule{
			ID: id, InstallmentNumber: n, StartDate: &start, DueDate: due, State: valueobject.ScheduleStatePending,
			ExpectedPrincipalAmt: "500.0000", ExpectedInterestAmt: "100.0000",
			DuePrincipalAmt: "500.0000", DueInterestAmt: "100.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
			PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000",
		}
	}
	return []entity.InstallmentSchedule{mk("s1", 1, s1Start, s1Due), mk("s2", 2, s2Start, s2Due)}
}

func loan(interestType valueobject.InterestType) *CreditAccount {
	return &CreditAccount{
		ID: "acc-1", CompanyID: "co-1", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureInstallment), InterestType: string(interestType),
		InterestRate: "0.24", DaysInYear: "365", EodBalancePrincipal: "1000.0000", OriginalPrincipal: "1000.0000",
		DuePrincipal: "1000.0000", DueInterest: "200.0000", DueFee: "0.0000", DuePenalty: "0.0000",
		PaidPrincipal: "0.0000", PaidInterest: "0.0000", PaidFee: "0.0000", PaidPenalty: "0.0000",
	}
}

func amountOf(t *testing.T, txns []entity.CreditTransaction, typ valueobject.TransactionType) float64 {
	t.Helper()
	total := 0.0
	for _, x := range txns {
		if x.TransactionType == typ {
			v, _ := strconv.ParseFloat(x.Amount, 64)
			total += v
		}
	}
	return total
}

func near(t *testing.T, name string, gotAny any, want float64) {
	t.Helper()
	var got float64
	switch v := gotAny.(type) {
	case float64:
		got = v
	case decimal.Money:
		got = v.InexactFloat64()
	default:
		t.Fatalf("near: unsupported %T", gotAny)
	}
	if math.Abs(got-want) > 0.00005 {
		t.Errorf("%s: got %.4f, want %.4f", name, got, want)
	}
}

// ---- F-17: interest comes from the schedule; EOD only recognises it in the ledger ----

func TestRecognizeEarnedInterest_DoesNotChangeWhatTheBorrowerOwes(t *testing.T) {
	for _, it := range []valueobject.InterestType{valueobject.InterestTypeDecliningBalance, valueobject.InterestTypeFlat} {
		t.Run(string(it), func(t *testing.T) {
			acc := loan(it)
			schedules := twoInstallments()
			now := time.Date(2026, 1, 16, 1, 0, 0, 0, time.UTC) // day 15 of installment 1

			txns := acc.RecognizeEarnedInterest(schedules, n(0), now, "EOD")

			// Half of installment 1's interest is earned; the bill is untouched.
			near(t, "recognised", amountOf(t, txns, valueobject.TransactionTypeInterestAccrual), 50)
			for _, s := range schedules {
				if s.DueInterestAmt != "100.0000" || s.ExpectedInterestAmt != "100.0000" {
					t.Fatalf("schedule %s interest changed: due %s expected %s", s.ID, s.DueInterestAmt, s.ExpectedInterestAmt)
				}
			}
			if acc.DueInterest != "200.0000" {
				t.Fatalf("account due interest changed to %s", acc.DueInterest)
			}
		})
	}
}

func TestRecognizeEarnedInterest_PostsOnlyTheIncrease(t *testing.T) {
	acc := loan(valueobject.InterestTypeDecliningBalance)
	schedules := twoInstallments()
	now := time.Date(2026, 1, 16, 1, 0, 0, 0, time.UTC)

	if txns := acc.RecognizeEarnedInterest(schedules, n(50), now, "EOD"); len(txns) != 0 {
		t.Fatalf("already recognised: expected nothing, got %+v", txns)
	}
	next := acc.RecognizeEarnedInterest(schedules, n(50), now.AddDate(0, 0, 3), "EOD")
	near(t, "three more days", amountOf(t, next, valueobject.TransactionTypeInterestAccrual), 10)
	// More recognised than earned (an account accrued under the old rule) posts nothing.
	if txns := acc.RecognizeEarnedInterest(schedules, n(500), now, "EOD"); len(txns) != 0 {
		t.Fatalf("over-recognised: expected nothing, got %+v", txns)
	}
}

func TestRecognizeEarnedInterest_StopsInDefaultAndFrozen(t *testing.T) {
	for _, st := range []valueobject.AccountState{valueobject.AccountStateDefault, valueobject.AccountStateFrozen} {
		acc := loan(valueobject.InterestTypeFlat)
		acc.State = st
		if txns := acc.RecognizeEarnedInterest(twoInstallments(), n(0), time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), "EOD"); len(txns) != 0 {
			t.Errorf("%s: expected no recognition, got %+v", st, txns)
		}
	}
}

// ---- F-16: early settlement charges interest earned to date only ----

func TestEarlySettlementQuote_ChargesEarnedInterestOnly(t *testing.T) {
	acc := loan(valueobject.InterestTypeDecliningBalance)
	schedules := twoInstallments()
	now := time.Date(2026, 1, 16, 9, 0, 0, 0, time.UTC) // 15 of 30 days of installment 1

	p, i, f, pen, waiver, total := acc.GenerateEarlySettlementQuote(schedules, now)

	near(t, "principal", p, 1000)
	near(t, "interest", i, 50)
	near(t, "fees", f, 0)
	near(t, "penalties", pen, 0)
	near(t, "waiver", waiver, 150)
	near(t, "total", total, 1050)
}

func TestEarlySettlementQuote_CountsInterestAlreadyPaid(t *testing.T) {
	acc := loan(valueobject.InterestTypeFlat)
	schedules := twoInstallments()
	// Installment 1 fully paid; we are 6 days into installment 2.
	schedules[0].RecordAllocation(n(500), n(100), n(0), n(0))
	schedules[0].State = valueobject.ScheduleStatePaid
	acc.EodBalancePrincipal = "500.0000"
	now := time.Date(2026, 2, 6, 9, 0, 0, 0, time.UTC)

	_, i, _, _, waiver, total := acc.GenerateEarlySettlementQuote(schedules, now)

	near(t, "interest", i, 20)
	near(t, "waiver", waiver, 80)
	near(t, "total", total, 520)
}

func TestExecuteEarlySettlement_MatchesTheQuoteAndKeepsTheLedgerWhole(t *testing.T) {
	acc := loan(valueobject.InterestTypeDecliningBalance)
	schedules := twoInstallments()
	now := time.Date(2026, 1, 16, 9, 0, 0, 0, time.UTC)
	_, _, _, _, _, quote := acc.GenerateEarlySettlementQuote(schedules, now)

	// 40 of the 50 earned were recognised by EOD runs; settlement recognises the rest.
	txns, err := acc.ExecuteEarlySettlement(schedules, now, n(40), "u1")
	if err != nil {
		t.Fatal(err)
	}

	repaid := amountOf(t, txns, valueobject.TransactionTypeRepaymentPrincipal) +
		amountOf(t, txns, valueobject.TransactionTypeRepaymentInterest) +
		amountOf(t, txns, valueobject.TransactionTypeRepaymentFee) +
		amountOf(t, txns, valueobject.TransactionTypeRepaymentPenalty)
	near(t, "repaid equals quote", repaid, quote.InexactFloat64())
	near(t, "interest repaid", amountOf(t, txns, valueobject.TransactionTypeRepaymentInterest), 50)
	near(t, "catch-up recognition", amountOf(t, txns, valueobject.TransactionTypeInterestAccrual), 10)

	if acc.State != valueobject.AccountStateClosed {
		t.Fatalf("state %s", acc.State)
	}
	near(t, "paid interest on account", parse(acc.PaidInterest), 50)
	for _, s := range schedules {
		if s.State != valueobject.ScheduleStatePaid || parse(s.DueInterestAmt) != 0 || parse(s.DuePrincipalAmt) != 0 {
			t.Fatalf("schedule %s not settled: %+v", s.ID, s)
		}
		if s.ExpectedInterestAmt != "100.0000" {
			t.Fatalf("schedule %s lost its projected interest: %s", s.ID, s.ExpectedInterestAmt)
		}
	}
}

// ---- F-22: write-off clears everything that is outstanding ----

func defaultedLoan() (*CreditAccount, []entity.InstallmentSchedule) {
	acc := loan(valueobject.InterestTypeDecliningBalance)
	acc.State = valueobject.AccountStateDefault
	acc.EnableJournalEntries = true
	schedules := twoInstallments()
	schedules[0].State = valueobject.ScheduleStateLate
	schedules[0].DuePenaltyAmt = "30.0000"
	schedules[0].DueFeeAmt = "5.0000"
	// 40 of installment 1's interest was paid.
	schedules[0].RecordAllocation(n(0), n(40), n(0), n(0))
	return acc, schedules
}

func TestWriteOff_ClearsAllOutstandingAndBooksWhatTheLedgerHolds(t *testing.T) {
	acc, schedules := defaultedLoan()
	now := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)

	// The ledger recognised 150 of interest; 40 was paid, so 110 is still receivable.
	txns, err := acc.WriteOff(schedules, nil, n(150), now)
	if err != nil {
		t.Fatal(err)
	}

	near(t, "principal", amountOf(t, txns, valueobject.TransactionTypeWriteOff), 1000)
	near(t, "interest receivable", amountOf(t, txns, valueobject.TransactionTypeWriteOffInterest), 110)
	near(t, "penalty", amountOf(t, txns, valueobject.TransactionTypeWriteOffPenalty), 30)
	near(t, "fee", amountOf(t, txns, valueobject.TransactionTypeWriteOffFee), 5)

	if acc.State != valueobject.AccountStateWriteOff {
		t.Fatalf("state %s", acc.State)
	}
	for name, v := range map[string]string{
		"EodBalancePrincipal": acc.EodBalancePrincipal, "DuePrincipal": acc.DuePrincipal,
		"DueInterest": acc.DueInterest, "DuePenalty": acc.DuePenalty, "DueFee": acc.DueFee,
	} {
		if parse(v) != 0 {
			t.Errorf("%s = %s, want 0", name, v)
		}
	}
	for _, s := range schedules {
		if s.State != valueobject.ScheduleStateWrittenOff {
			t.Errorf("schedule %s state %s", s.ID, s.State)
		}
		if parse(s.DuePrincipalAmt)+parse(s.DueInterestAmt)+parse(s.DuePenaltyAmt)+parse(s.DueFeeAmt) != 0 {
			t.Errorf("schedule %s still has dues", s.ID)
		}
	}

	var wo *event.AccountWrittenOff
	for _, e := range acc.DrainEvents() {
		if x, ok := e.(*event.AccountWrittenOff); ok {
			wo = x
		}
	}
	if wo == nil {
		t.Fatal("no AccountWrittenOff event")
	}
	if wo.PrincipalWrittenOff != "1000.0000" || wo.InterestWrittenOff != "110.0000" || wo.PenaltyWrittenOff != "30.0000" || wo.FeeWrittenOff != "5.0000" {
		t.Fatalf("event amounts: %+v", wo)
	}
}

func TestWriteOff_JournalsPrincipalAndInterestOnly(t *testing.T) {
	acc, schedules := defaultedLoan()
	acc.GLBadDebtExpenseCode, acc.GLPrincipalPortfolioCode, acc.GLInterestReceivableCode = "5001", "1201", "1202"
	acc.GLPenaltyIncomeCode, acc.GLFeeIncomeCode, acc.GLCashAccountCode = "4002", "4003", "1001"

	txns, err := acc.WriteOff(schedules, nil, n(150), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range txns {
		x := x
		entry := BuildJournalEntryIfNeeded(acc, &x)
		switch x.TransactionType {
		case valueobject.TransactionTypeWriteOff:
			assertLines(t, entry, "5001", "1201")
		case valueobject.TransactionTypeWriteOffInterest:
			assertLines(t, entry, "5001", "1202")
		case valueobject.TransactionTypeWriteOffPenalty, valueobject.TransactionTypeWriteOffFee:
			// Penalty and fee income is recognised on payment (cash basis), so nothing was booked.
			if entry != nil {
				t.Errorf("%s must not be journaled, got %+v", x.TransactionType, entry)
			}
		}
	}
}

func TestWriteOff_NothingRecognisedMeansNoInterestWriteOff(t *testing.T) {
	acc, schedules := defaultedLoan()
	txns, err := acc.WriteOff(schedules, nil, n(40), time.Now()) // recognised equals paid
	if err != nil {
		t.Fatal(err)
	}
	if amountOf(t, txns, valueobject.TransactionTypeWriteOffInterest) != 0 {
		t.Fatalf("unexpected interest write-off: %+v", txns)
	}
}

func TestWriteOff_RefusedOutsideDefault(t *testing.T) {
	acc, schedules := defaultedLoan()
	acc.State = valueobject.AccountStateActive
	if _, err := acc.WriteOff(schedules, nil, n(0), time.Now()); err == nil {
		t.Fatal("expected an error")
	}
	if acc.EodBalancePrincipal != "1000.0000" {
		t.Fatal("balances changed on a refused write-off")
	}
}

func TestCheckForWriteOff_UsesTheSameRules(t *testing.T) {
	acc, schedules := defaultedLoan()
	acc.DefaultDPDThreshold, acc.DaysInArrears = 90, 270

	txns, ok := acc.CheckForWriteOff(schedules, nil, n(150), time.Now())
	if !ok {
		t.Fatal("expected automatic write-off")
	}
	near(t, "principal", amountOf(t, txns, valueobject.TransactionTypeWriteOff), 1000)
	near(t, "penalty", amountOf(t, txns, valueobject.TransactionTypeWriteOffPenalty), 30)
	if parse(acc.EodBalancePrincipal) != 0 {
		t.Fatal("balance not zeroed")
	}
}

func TestWriteOff_StatementAccount(t *testing.T) {
	acc := &CreditAccount{
		ID: "card-1", CompanyID: "co-1", State: valueobject.AccountStateDefault, CurrencyCode: "IDR",
		RepaymentStructure:  string(valueobject.RepaymentStructureStatement),
		EodBalancePrincipal: "800.0000", DueInterest: "25.0000", DuePenalty: "10.0000", DueFee: "0.0000",
		PaidInterest: "15.0000",
	}
	statements := []entity.BillingStatement{{
		ID: "st-1", State: valueobject.StatementStateOverdue,
		DuePrincipalAmt: "800.0000", DueInterestAmt: "25.0000", DuePenaltyAmt: "10.0000", DueFeeAmt: "0.0000",
	}}

	txns, err := acc.WriteOff(nil, statements, n(40), time.Now()) // 40 recognised, 15 paid
	if err != nil {
		t.Fatal(err)
	}
	near(t, "principal", amountOf(t, txns, valueobject.TransactionTypeWriteOff), 800)
	near(t, "interest", amountOf(t, txns, valueobject.TransactionTypeWriteOffInterest), 25)
	near(t, "penalty", amountOf(t, txns, valueobject.TransactionTypeWriteOffPenalty), 10)
	if statements[0].State != valueobject.StatementStateWrittenOff || parse(statements[0].DuePrincipalAmt) != 0 {
		t.Fatalf("statement not cleared: %+v", statements[0])
	}
}

func parse(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }

func assertLines(t *testing.T, entry *entity.JournalEntry, debit, credit string) {
	t.Helper()
	if entry == nil || len(entry.Lines) != 2 {
		t.Fatalf("expected a two-line entry, got %+v", entry)
	}
	for _, l := range entry.Lines {
		want := credit
		if l.EntryType == string(valueobject.EntryTypeDebit) {
			want = debit
		}
		if l.GLAccountCode != want {
			t.Errorf("%s line on %s, want %s", l.EntryType, l.GLAccountCode, want)
		}
	}
}

// Property (requirement 2.4): penalty accrual never takes interest + penalty above the OJK cap.
// Scheduled interest is fixed at disbursement and is not capped here (see findings), so the bound
// is max(cap, scheduled interest).
func TestAccruePenalty_NeverExceedsTheCap(t *testing.T) {
	for _, capPct := range []string{"0.05", "0.1", "0.25", "1.0"} {
		for _, rate := range []string{"0.001", "0.01", "0.05"} {
			acc := loan(valueobject.InterestTypeFlat)
			acc.EnableInterestPenaltyCap, acc.InterestPenaltyCapPercentage, acc.PenaltyRate = true, capPct, rate
			schedules := twoInstallments()
			acc.UpdateDueAmounts(schedules)
			capAmount := decimal.MustParse(acc.OriginalPrincipal).Mul(decimal.MustParse(capPct))
			bound := decimal.Max(capAmount, decimal.MustParse(acc.DueInterest))
			for d := 0; d < 400; d++ {
				now := time.Date(2026, 2, 1, 6, 0, 0, 0, time.UTC).AddDate(0, 0, d)
				acc.LateDetection(schedules, now)
				acc.AccruePenalty(schedules, now, "u", "eod")
				acc.UpdateDueAmounts(schedules)
				total := decimal.Sum(decimal.MustParse(acc.DueInterest), decimal.MustParse(acc.DuePenalty), decimal.MustParse(acc.PaidInterest), decimal.MustParse(acc.PaidPenalty))
				if total.GreaterThan(bound) {
					t.Fatalf("cap %s rate %s day %d: interest+penalty %s exceeds %s", capPct, rate, d, total, bound)
				}
			}
		}
	}
}
