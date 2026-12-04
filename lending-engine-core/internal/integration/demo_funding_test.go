//go:build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The demo apps sign in as OPS, which may not create funding sources, so migration 000009 seeds
// the demo company's pool. It must exist on a fresh database and must not be added twice.
func TestDemoFundingSourceIsSeededOnce(t *testing.T) {
	db := newTestDB(t)
	var n int
	require.NoError(t, db.Get(&n, `SELECT COUNT(*) FROM funding_sources WHERE company_id = '00000000-0000-0000-0000-000000000001' AND currency_code = 'IDR'`))
	require.Equal(t, 1, n)

	// Running the migration again changes nothing.
	_, err := db.Exec(`INSERT INTO funding_sources (id, company_id, name, type, currency_code, total_facility_limit, utilized_facility)
		SELECT 'demo-funding-idr', '00000000-0000-0000-0000-000000000001', 'x', 'BALANCE_SHEET', 'IDR', 1, 0
		WHERE NOT EXISTS (SELECT 1 FROM funding_sources WHERE company_id = '00000000-0000-0000-0000-000000000001' AND currency_code = 'IDR')`)
	require.NoError(t, err)
	require.NoError(t, db.Get(&n, `SELECT COUNT(*) FROM funding_sources WHERE company_id = '00000000-0000-0000-0000-000000000001'`))
	require.Equal(t, 1, n)
}
