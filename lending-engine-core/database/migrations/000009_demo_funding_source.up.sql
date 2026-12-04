-- The public demo apps (apps/bnpl-checkout, apps/vcc-corporate) used to sign in as ADMIN, with the
-- password in the page, only so they could create a funding source. They now sign in as OPS, which
-- may not create funding sources, so the demo company gets its liquidity pool here instead.
-- Does nothing if the demo company already has an IDR funding source.
INSERT INTO funding_sources (id, company_id, name, type, currency_code, total_facility_limit, utilized_facility, created_at, updated_at)
SELECT 'demo-funding-idr', '00000000-0000-0000-0000-000000000001', 'Demo liquidity pool', 'BALANCE_SHEET', 'IDR',
       10000000000.0000, 0.0000, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
WHERE EXISTS (SELECT 1 FROM companies WHERE id = '00000000-0000-0000-0000-000000000001')
  AND NOT EXISTS (
      SELECT 1 FROM funding_sources
      WHERE company_id = '00000000-0000-0000-0000-000000000001' AND currency_code = 'IDR'
  );
