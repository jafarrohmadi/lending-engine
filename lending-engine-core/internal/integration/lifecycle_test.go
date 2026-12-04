//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/util/decimal"
)

// GL codes of the lifecycle products.
const (
	glCash, glPortfolio, glIntRecv, glIntIncome = "1000", "1010", "1020", "4000"
	glPenIncome, glFeeIncome, glBadDebt, glAdv  = "4020", "4010", "5000", "2100"
)

type lifecycle struct {
	t       *testing.T
	db      *sqlx.DB
	c       *client
	eod     usecase.CalculateEODUsecase
	ctx     context.Context
	account string
}

// data calls the API and returns the response's "data" object, requiring status want.
func (c *client) data(method, path, body string, want int) map[string]any {
	t := c.t
	t.Helper()
	code, body := c.do(method, path, body)
	require.Equalf(t, want, code, "response: %s", body)
	var out struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &out), body)
	return out.Data
}

func newLifecycle(t *testing.T, structure, overpayment string, installments int) *lifecycle {
	db := newTestDB(t)
	_, err := db.Exec(`INSERT INTO companies (id, name) VALUES ('co-life', 'Lifecycle Co')`)
	require.NoError(t, err)
	var eod usecase.CalculateEODUsecase
	router := newTestRouter(t, db, &eod)
	c := newClient(t, router, "ADMIN", "co-life")

	code, body := c.do(http.MethodPost, "/api/v1/funding", `{"name":"Pool","type":"BALANCE_SHEET","currency_code":"IDR","total_facility_limit":"1000000000"}`)
	require.Equalf(t, http.StatusCreated, code, "funding: %s", body)

	product := fmt.Sprintf(`{"name":"Life %s %s","repayment_structure":%q,"currency_code":"IDR",
		"min_loan_amount":"100000","max_loan_amount":"100000000","min_tenor":1,"max_tenor":12,
		"interest_rate":"0.1200","interest_type":"DECLINING_BALANCE","repayment_number_of_installments":%d,
		"repayment_period_unit":"MONTHS","penalty_rate":"0.0010","repayment_allocation_order":"PENALTY,FEE,INTEREST,PRINCIPAL",
		"overpayment_handling":%q,"default_dpd_threshold":90,"days_in_year":"365","enable_journal_entries":true,
		"enable_interest_penalty_cap":true,"interest_penalty_cap_percentage":"1.0",
		"gl_cash_account_code":%q,"gl_principal_portfolio_code":%q,"gl_interest_receivable_code":%q,
		"gl_interest_income_code":%q,"gl_penalty_income_code":%q,"gl_fee_income_code":%q,
		"gl_bad_debt_expense_code":%q,"gl_advance_payment_code":%q}`,
		structure, overpayment, structure, installments, overpayment,
		glCash, glPortfolio, glIntRecv, glIntIncome, glPenIncome, glFeeIncome, glBadDebt, glAdv)
	p := c.data(http.MethodPost, "/api/v1/products", product, http.StatusCreated)

	acc := c.data(http.MethodPost, "/api/v1/credit-accounts",
		fmt.Sprintf(`{"credit_product_id":%q,"user_id":"borrower-1","currency_code":"IDR","credit_limit":"3000000.0000"}`, p["id"]), http.StatusCreated)
	return &lifecycle{t: t, db: db, c: c, eod: eod, ctx: asCompany("co-life"), account: acc["id"].(string)}
}

func (l *lifecycle) disburse() {
	l.c.data(http.MethodPost, "/api/v1/credit-accounts/"+l.account+"/disburse", `{}`, http.StatusOK)
}

func (l *lifecycle) pay(amount decimal.Money) {
	body := fmt.Sprintf(`{"amount":%q,"currency_code":"IDR","payment_method":"VA","payment_channel":"BCA"}`, decimal.Format(amount))
	l.c.data(http.MethodPost, "/api/v1/credit-accounts/"+l.account+"/payments", body, http.StatusOK)
}

func (l *lifecycle) lastPaymentID() string {
	payments, err := repository.NewPaymentRepository(l.db).ListByAccountID(l.ctx, l.account)
	require.NoError(l.t, err)
	require.NotEmpty(l.t, payments)
	latest := payments[0]
	for _, p := range payments {
		if p.CreatedAt.After(latest.CreatedAt) {
			latest = p
		}
	}
	return latest.ID
}

func (l *lifecycle) reverse(paymentID string) {
	code, body := l.c.do(http.MethodPost, "/api/v1/payments/"+paymentID+"/reverse", `{"reason":"test"}`)
	require.Equalf(l.t, http.StatusOK, code, "reverse: %s", body)
}

func (l *lifecycle) runEOD(at time.Time) {
	require.NoError(l.t, l.eod.ExecuteForAccount(l.ctx, l.account, at))
}

func (l *lifecycle) schedules() []entity.InstallmentSchedule {
	s, err := repository.NewScheduleRepository(l.db).ListByAccountID(l.ctx, l.account)
	require.NoError(l.t, err)
	return s
}

// outstanding is everything still owed on the live schedules.
func (l *lifecycle) outstanding() decimal.Money {
	total := decimal.Zero()
	for _, s := range l.schedules() {
		if s.State == valueobject.ScheduleStateRestructured {
			continue
		}
		for _, pair := range [][2]string{{s.DuePrincipalAmt, s.PaidPrincipalAmt}, {s.DueInterestAmt, s.PaidInterestAmt}, {s.DueFeeAmt, s.PaidFeeAmt}, {s.DuePenaltyAmt, s.PaidPenaltyAmt}} {
			total = total.Add(decimal.NonNegative(decimal.MustParse(pair[0]).Sub(decimal.MustParse(pair[1]))))
		}
	}
	return total
}

// scheduleSnapshot is the amounts of every schedule, for comparing before a payment and after its
// reversal. The state is left out: a reversal sets LATE or PENDING from the wall clock, while these
// tests run EOD on future dates.
func (l *lifecycle) scheduleSnapshot() []string {
	var out []string
	for _, s := range l.schedules() {
		out = append(out, fmt.Sprintf("#%d due %s/%s/%s/%s paid %s/%s/%s/%s", s.InstallmentNumber,
			s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt,
			s.PaidPrincipalAmt, s.PaidInterestAmt, s.PaidFeeAmt, s.PaidPenaltyAmt))
	}
	return out
}

// reconcile checks the ledger against the account, schedules and payments (ledger-and-eod 2.1):
//
//	portfolio (Dr-Cr)          = eod_balance_principal
//	interest receivable        = recognised interest (INTEREST_ACCRUAL) - paid interest - written-off interest
//	interest income (Cr-Dr)    = recognised interest
//	penalty, fee income (Cr-Dr) = paid penalty, paid fee (cash basis)
//	advance liability (Cr-Dr)  = advance_payment_balance
//	cash (Dr-Cr)               = completed payments - disbursed
//	eod_balance_principal      = original principal - paid principal - principal-reducing overpayments
//	account paid totals        = sum of schedule paid amounts
//
// Every mismatch is reported with the step name, so one run lists all the steps that drift.
func (l *lifecycle) reconcile(step string) {
	t := l.t
	t.Helper()
	acc, err := repository.NewAccountRepository(l.db).GetByID(l.ctx, l.account)
	require.NoError(t, err)
	gl, err := repository.NewJournalRepository(l.db).GLBalances(l.ctx, l.account)
	require.NoError(t, err)
	txns, err := repository.NewTransactionRepository(l.db).ListByAccountID(l.ctx, l.account)
	require.NoError(t, err)
	payments, err := repository.NewPaymentRepository(l.db).ListByAccountID(l.ctx, l.account)
	require.NoError(t, err)

	completed := map[string]bool{}
	paid := decimal.Zero()
	for _, p := range payments {
		if p.Status == valueobject.PaymentStatusCompleted {
			completed[p.ID] = true
			paid = paid.Add(decimal.MustParse(p.Amount))
		}
	}
	sum := map[valueobject.TransactionType]decimal.Money{}
	principalReducingOverpay := decimal.Zero()
	for _, x := range txns {
		sum[x.TransactionType] = sum[x.TransactionType].Add(decimal.MustParse(x.Amount))
		if x.TransactionType == valueobject.TransactionTypeOverpayment && x.PaymentID != nil && completed[*x.PaymentID] &&
			acc.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
			principalReducingOverpay = principalReducingOverpay.Add(decimal.MustParse(x.Amount))
		}
	}
	m := decimal.MustParse
	check := func(what string, got, want decimal.Money) {
		if !got.Equal(want) {
			t.Errorf("[%s] %s: ledger/actual %s, expected %s", step, what, decimal.Format(got), decimal.Format(want))
		}
	}
	recognised := sum[valueobject.TransactionTypeInterestAccrual]
	check("portfolio = eod_balance_principal", gl[glPortfolio], m(acc.EodBalancePrincipal))
	check("interest receivable", gl[glIntRecv], recognised.Sub(m(acc.PaidInterest)).Sub(sum[valueobject.TransactionTypeWriteOffInterest]))
	check("interest income", gl[glIntIncome].Neg(), recognised)
	check("penalty income = paid penalty", gl[glPenIncome].Neg(), m(acc.PaidPenalty))
	check("fee income = paid fee", gl[glFeeIncome].Neg(), m(acc.PaidFee))
	check("advance liability = advance_payment_balance", gl[glAdv].Neg(), m(acc.AdvancePaymentBalance))
	check("cash = payments - disbursed", gl[glCash], paid.Sub(sum[valueobject.TransactionTypeDisbursement]))
	check("principal = original - paid - overpayment", m(acc.EodBalancePrincipal), m(acc.OriginalPrincipal).Sub(m(acc.PaidPrincipal)).Sub(principalReducingOverpay))

	if acc.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
		sp, si, sf, spe := decimal.Zero(), decimal.Zero(), decimal.Zero(), decimal.Zero()
		for _, s := range l.schedules() {
			sp, si = sp.Add(m(s.PaidPrincipalAmt)), si.Add(m(s.PaidInterestAmt))
			sf, spe = sf.Add(m(s.PaidFeeAmt)), spe.Add(m(s.PaidPenaltyAmt))
		}
		check("schedules paid principal = account", sp, m(acc.PaidPrincipal))
		check("schedules paid interest = account", si, m(acc.PaidInterest))
		check("schedules paid fee = account", sf, m(acc.PaidFee))
		check("schedules paid penalty = account", spe, m(acc.PaidPenalty))
	}
}

func (l *lifecycle) state() valueobject.AccountState {
	acc, err := repository.NewAccountRepository(l.db).GetByID(l.ctx, l.account)
	require.NoError(l.t, err)
	return acc.State
}

// ledger-and-eod 2.3 and 4.3: an installment or bullet loan through disbursement, interest
// recognition, a partial payment and its reversal, lateness and penalty, a payment that overpays and
// closes the loan, and that payment's reversal. After every step the ledger reconciles with the
// account, and each reversal restores the schedules exactly.
func TestLifecycle_InstallmentAndBullet(t *testing.T) {
	for _, tc := range []struct {
		name, structure, overpayment string
		installments                 int
	}{
		{"installment, overpayment held as advance", "INSTALLMENT_BASED", "ADVANCE_PAYMENT", 3},
		{"installment, overpayment reduces principal", "INSTALLMENT_BASED", "PRINCIPAL_REDUCTION", 3},
		{"bullet", "BULLET_REPAYMENT", "ADVANCE_PAYMENT", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newLifecycle(t, tc.structure, tc.overpayment, tc.installments)
			start := time.Now()
			l.disburse()
			l.reconcile("disbursed")

			l.runEOD(start.AddDate(0, 0, 10))
			l.reconcile("interest recognised after 10 days")

			beforePartial := l.scheduleSnapshot()
			l.pay(decimal.MustParse("100000"))
			l.reconcile("partial payment")
			l.reverse(l.lastPaymentID())
			l.reconcile("partial payment reversed")
			require.Equal(t, beforePartial, l.scheduleSnapshot(), "partial reversal must restore the schedules")

			l.runEOD(start.AddDate(0, 1, 5))
			l.reconcile("first installment 5 days late")

			beforeFull := l.scheduleSnapshot()
			l.pay(l.outstanding().Add(decimal.MustParse("50000")))
			l.reconcile("paid in full with 50,000 extra")
			require.Equal(t, valueobject.AccountStateClosed, l.state())
			l.reverse(l.lastPaymentID())
			l.reconcile("full payment reversed")
			require.Equal(t, beforeFull, l.scheduleSnapshot(), "full reversal must restore the schedules")
			require.NotEqual(t, valueobject.AccountStateClosed, l.state(), "reversal reopens the account")
		})
	}
}

func (l *lifecycle) statementSnapshot() []string {
	stmts, err := repository.NewBillingStatementRepository(l.db).ListByAccountID(l.ctx, l.account)
	require.NoError(l.t, err)
	var out []string
	for _, s := range stmts {
		out = append(out, fmt.Sprintf("%s due %s/%s/%s/%s paid %s/%s/%s/%s", s.StatementDate.Format("2006-01-02"),
			s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt,
			s.PaidPrincipalAmt, s.PaidInterestAmt, s.PaidFeeAmt, s.PaidPenaltyAmt))
	}
	return out
}

func (l *lifecycle) statementOutstanding() decimal.Money {
	stmts, err := repository.NewBillingStatementRepository(l.db).ListByAccountID(l.ctx, l.account)
	require.NoError(l.t, err)
	total := decimal.Zero()
	for _, s := range stmts {
		for _, pair := range [][2]string{{s.DuePrincipalAmt, s.PaidPrincipalAmt}, {s.DueInterestAmt, s.PaidInterestAmt}, {s.DueFeeAmt, s.PaidFeeAmt}, {s.DuePenaltyAmt, s.PaidPenaltyAmt}} {
			total = total.Add(decimal.NonNegative(decimal.MustParse(pair[0]).Sub(decimal.MustParse(pair[1]))))
		}
	}
	return total
}

// ledger-and-eod 2.3 for a revolving card: activation, a drawdown authorized and settled, the
// statement run, a partial payment and its reversal, a payment of everything billed plus 50,000 and
// its reversal. The ledger reconciles after every step.
func TestLifecycle_Statement(t *testing.T) {
	db := newTestDB(t)
	_, err := db.Exec(`INSERT INTO companies (id, name) VALUES ('co-life', 'Lifecycle Co')`)
	require.NoError(t, err)
	var eod usecase.CalculateEODUsecase
	c := newClient(t, newTestRouter(t, db, &eod), "ADMIN", "co-life")
	l := &lifecycle{t: t, db: db, c: c, eod: eod, ctx: asCompany("co-life")}

	c.data(http.MethodPost, "/api/v1/funding", `{"name":"Pool","type":"BALANCE_SHEET","currency_code":"IDR","total_facility_limit":"1000000000"}`, http.StatusCreated)
	p := c.data(http.MethodPost, "/api/v1/products", fmt.Sprintf(`{"name":"Card","repayment_structure":"STATEMENT_BASED","currency_code":"IDR",
		"min_loan_amount":"100000","max_loan_amount":"100000000","min_tenor":1,"max_tenor":12,
		"interest_rate":"0.2400","interest_type":"DECLINING_BALANCE","penalty_rate":"0.0010",
		"repayment_allocation_order":"PENALTY,FEE,INTEREST,PRINCIPAL","minimum_payment_percentage":"0.10",
		"overpayment_handling":"ADVANCE_PAYMENT","default_dpd_threshold":90,"statement_due_days":15,"days_in_year":"365",
		"enable_journal_entries":true,"enable_interest_penalty_cap":true,"interest_penalty_cap_percentage":"1.0",
		"gl_cash_account_code":%q,"gl_principal_portfolio_code":%q,"gl_interest_receivable_code":%q,
		"gl_interest_income_code":%q,"gl_penalty_income_code":%q,"gl_fee_income_code":%q,
		"gl_bad_debt_expense_code":%q,"gl_advance_payment_code":%q}`,
		glCash, glPortfolio, glIntRecv, glIntIncome, glPenIncome, glFeeIncome, glBadDebt, glAdv), http.StatusCreated)

	// Bill 10 days from now (days 29 to 31 do not exist in every month, so move to the 1st).
	billing := time.Now().AddDate(0, 0, 10)
	if billing.Day() > 28 {
		billing = time.Date(billing.Year(), billing.Month()+1, 1, 12, 0, 0, 0, billing.Location())
	}
	acc := c.data(http.MethodPost, "/api/v1/credit-accounts", fmt.Sprintf(
		`{"credit_product_id":%q,"user_id":"cardholder","currency_code":"IDR","credit_limit":"20000000.0000","billing_cycle_date":%d}`,
		p["id"], billing.Day()), http.StatusCreated)
	l.account = acc["id"].(string)

	l.disburse()
	l.reconcile("card activated")

	hold := c.data(http.MethodPost, "/api/v1/credit-accounts/"+l.account+"/drawdowns/authorize", `{"amount":"2500000.0000"}`, http.StatusOK)
	l.reconcile("drawdown authorized")
	holdID, _ := hold["drawdown_id"].(string)
	require.NotEmpty(t, holdID, "authorize response: %v", hold)
	c.data(http.MethodPost, "/api/v1/credit-accounts/"+l.account+"/drawdowns/"+holdID+"/settle", `{"amount":"2500000.0000"}`, http.StatusOK)
	l.reconcile("drawdown settled")

	l.runEOD(billing)
	l.reconcile("statement run")
	require.NotEmpty(t, l.statementSnapshot(), "a statement is issued on the billing day")

	before := l.statementSnapshot()
	l.pay(decimal.MustParse("100000"))
	l.reconcile("partial payment")
	l.reverse(l.lastPaymentID())
	l.reconcile("partial payment reversed")
	require.Equal(t, before, l.statementSnapshot(), "reversal restores the statements")

	l.pay(l.statementOutstanding().Add(decimal.MustParse("50000")))
	l.reconcile("statement paid with 50,000 extra")
	l.reverse(l.lastPaymentID())
	l.reconcile("full payment reversed")
	require.Equal(t, before, l.statementSnapshot(), "reversal restores the statements")
}

// ledgerSnapshot is everything EOD can change for the account: the account row, its schedules and
// statements, and every transaction and journal line.
func (l *lifecycle) ledgerSnapshot() string {
	var parts []string
	for _, q := range []string{
		`SELECT (to_jsonb(x) - 'updated_at' - 'last_update_eod_balance_principal' - 'eod_balance_principal_last_processed_transaction')::text FROM (SELECT * FROM credit_accounts WHERE id = $1) x`, // bookkeeping timestamps left out; EOD moves no balance through the watermark since F-01 (it passes a zero delta)
		`SELECT row_to_json(x)::text FROM (SELECT id, state, due_interest_amount, due_penalty_amount, days_past_due FROM installment_schedules WHERE account_id = $1 ORDER BY installment_number) x`,
		`SELECT row_to_json(x)::text FROM (SELECT id, state, due_interest_amount, due_penalty_amount FROM billing_statements WHERE account_id = $1 ORDER BY statement_date) x`,
		`SELECT transaction_type || ' ' || amount::text FROM credit_transactions WHERE account_id = $1 ORDER BY created_at, id`,
		`SELECT l.gl_account_code || ' ' || l.entry_type || ' ' || l.amount::text FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id WHERE e.account_id = $1 ORDER BY e.created_at, l.id`,
	} {
		var rows []string
		require.NoError(l.t, l.db.Select(&rows, q, l.account), q)
		parts = append(parts, fmt.Sprint(rows))
	}
	return fmt.Sprint(parts)
}

// ledger-and-eod 5.3: EOD is safe to rerun. A second run for the same date, and a run for an earlier
// date after a later one (a replayed or out-of-order queue message), change nothing.
func TestEOD_RerunForTheSameOrAnEarlierDateChangesNothing(t *testing.T) {
	l := newLifecycle(t, "INSTALLMENT_BASED", "ADVANCE_PAYMENT", 3)
	start := time.Now()
	l.disburse()

	day := start.AddDate(0, 1, 10) // first installment 10 days late: interest and penalty accrue
	l.runEOD(day)
	after := l.ledgerSnapshot()
	require.Contains(t, after, "PENALTY_ACCRUAL", "the first run accrues a penalty")
	require.Contains(t, after, "INTEREST_ACCRUAL", "the first run recognises interest")

	l.runEOD(day)
	require.Equal(t, after, l.ledgerSnapshot(), "second run for the same date")
	l.runEOD(day.Add(3 * time.Hour))
	require.Equal(t, after, l.ledgerSnapshot(), "second run later on the same day")
	l.runEOD(day.AddDate(0, 0, -2))
	require.Equal(t, after, l.ledgerSnapshot(), "run for an earlier date after a later one")
	l.reconcile("after reruns")
}
