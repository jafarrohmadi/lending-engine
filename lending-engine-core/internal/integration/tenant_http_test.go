//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

// tenantAData holds the records of company A that company B probes.
type tenantAData struct {
	product, account, payment, drawdown, collectionCase string
}

func seedTenantA(t *testing.T, db *sqlx.DB) tenantAData {
	t.Helper()
	product := seedCompanyAndProduct(t, db, "co-a")
	seedCompanyAndProduct(t, db, "co-b")
	ctx := asCompany("co-a")

	acc := newAccount("co-a", product)
	require.NoError(t, repository.NewAccountRepository(db).Create(ctx, acc))
	p := aggregate.BuildPayment("co-a", acc.ID, "100.0000", "IDR", "seed-pay", "VA", "BCA", "ref", nil)
	require.NoError(t, repository.NewPaymentRepository(db).Create(ctx, p))
	_, err := db.Exec(`INSERT INTO credit_drawdowns (id, company_id, account_id, amount, status) VALUES ('dd-a', 'co-a', $1, 1000, 'AUTHORIZED')`, acc.ID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO collection_cases (id, company_id, account_id, status, dpd_bucket, assigned_amount, assigned_agent_id) VALUES ('case-a', 'co-a', $1, 'OPEN', 30, '1000.0000', '')`, acc.ID)
	require.NoError(t, err)
	return tenantAData{product: product, account: acc.ID, payment: p.ID, drawdown: "dd-a", collectionCase: "case-a"}
}

// concrete fills a route pattern with company A's ids.
func (a tenantAData) concrete(pattern string) string {
	var id string
	switch {
	case strings.HasPrefix(pattern, "/api/v1/credit-accounts/"):
		id = a.account
	case strings.HasPrefix(pattern, "/api/v1/payments/"):
		id = a.payment
	case strings.HasPrefix(pattern, "/api/v1/products/"):
		id = a.product
	case strings.HasPrefix(pattern, "/api/v1/collections/"):
		id = a.collectionCase
	}
	p := strings.ReplaceAll(pattern, "{drawdown_id}", a.drawdown)
	p = strings.ReplaceAll(p, "{case_id}", id)
	return strings.ReplaceAll(p, "{id}", id)
}

// Valid bodies, so that a refusal comes from the tenant-scoped lookup and not from validation.
var bodies = map[string]string{
	"POST /api/v1/credit-accounts/{id}/payments":                       `{"amount":"100.0000","currency_code":"IDR","payment_method":"VA","payment_channel":"BCA"}`,
	"POST /api/v1/credit-accounts/{id}/early-settle":                   `{"amount":"100.0000","payment_method":"VA","payment_channel":"BCA"}`,
	"POST /api/v1/credit-accounts/{id}/restructure":                    `{"interest_rate":"0.1000","repayment_number_of_installments":6}`,
	"POST /api/v1/credit-accounts/{id}/drawdowns/authorize":            `{"amount":"1000.0000"}`,
	"POST /api/v1/credit-accounts/{id}/drawdowns/{drawdown_id}/settle": `{"amount":"1000.0000"}`,
	"POST /api/v1/collections/{case_id}/actions":                       `{"action_type":"CALL","notes":"probe"}`,
	"POST /api/v1/credit-accounts/{id}/write-off":                      `{}`,
	"POST /api/v1/credit-accounts/{id}/disburse":                       `{}`,
	"PATCH /api/v1/credit-accounts/{id}/freeze":                        `{}`,
	"PATCH /api/v1/credit-accounts/{id}/unfreeze":                      `{}`,
	"POST /api/v1/payments/{id}/reverse":                               `{}`,
}

// snapshot is every row company A owns, as text, so any change made by company B is visible.
func snapshot(t *testing.T, db *sqlx.DB) string {
	t.Helper()
	var parts []string
	for _, q := range []string{
		`SELECT row_to_json(x)::text FROM credit_accounts x WHERE company_id = 'co-a'`,
		`SELECT row_to_json(x)::text FROM payments x WHERE company_id = 'co-a'`,
		`SELECT row_to_json(x)::text FROM credit_drawdowns x WHERE company_id = 'co-a'`,
		`SELECT row_to_json(x)::text FROM collection_cases x WHERE company_id = 'co-a'`,
		`SELECT COUNT(*)::text FROM credit_transactions`,
		`SELECT COUNT(*)::text FROM journal_entries`,
		`SELECT COUNT(*)::text FROM installment_schedules`,
		`SELECT COUNT(*)::text FROM billing_statements`,
		`SELECT COUNT(*)::text FROM funding_allocations`,
		`SELECT COUNT(*)::text FROM collection_actions`,
		`SELECT COUNT(*)::text FROM outbox_events`,
	} {
		var rows []string
		require.NoError(t, db.Select(&rows, q+` ORDER BY 1`), q)
		parts = append(parts, strings.Join(rows, "\n"))
	}
	return strings.Join(parts, "\n--\n")
}

// security-fixes 4.1 and 4.8: company B gets 404 on every route that takes an id of company A,
// and changes nothing. Routes come from the real router, so a new {id} route is covered too.
func TestTenantIsolation_EveryIDRouteIs404AcrossCompanies(t *testing.T) {
	db := newTestDB(t)
	a := seedTenantA(t, db)
	router := newTestRouter(t, db)
	before := snapshot(t, db)

	// ADMIN of company B acting for company B: reaches every route, so only tenant scoping can
	// stop it.
	intruder := newClient(t, router, "ADMIN", "co-b")
	owner := newClient(t, router, "ADMIN", "co-a")

	checked := 0
	err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if !strings.HasPrefix(route, "/api/v1/") || !strings.Contains(route, "{") {
			return nil
		}
		checked++
		path := a.concrete(route)
		body := bodies[method+" "+route]
		if method != http.MethodGet {
			require.Contains(t, bodies, method+" "+route, "add a valid body for %s %s", method, route)
		}
		code, resp := intruder.do(method, path, body)
		require.Equalf(t, http.StatusNotFound, code, "company B on %s %s: %s", method, route, resp)

		// Control: the same id is real for its owner.
		if method == http.MethodGet {
			code, resp = owner.do(method, path, "")
			require.Equalf(t, http.StatusOK, code, "company A on %s %s: %s", method, route, resp)
		}
		return nil
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, checked, 19, "routes with an id (16 core engine, 3 module)")

	// 4.8: a manual transaction on another company's account, by an OPS user of company B.
	ops := newClient(t, router, "OPS", "co-b")
	code, resp := ops.do(http.MethodPost, "/api/v1/transactions",
		`{"account_id":"`+a.account+`","entry_type":"DEBIT","transaction_type":"FEE_CHARGE","amount":"100.0000","currency_code":"IDR"}`)
	require.Equalf(t, http.StatusNotFound, code, "POST /transactions: %s", resp)

	require.Equal(t, before, snapshot(t, db), "company B changed company A's data")
}
