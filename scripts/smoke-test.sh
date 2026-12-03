#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:5175}"
COMPANY_ID="${COMPANY_ID:-00000000-0000-0000-0000-000000000001}"
DEMO_PASS="${DEMO_USER_PASS:-lending123}"

echo "==> 1. Health check (${BASE_URL}/health)"
curl -fsS "${BASE_URL}/health" && echo ""

echo "==> 2. Verify unauthenticated request is blocked (expect 401)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" -H "X-Company-Id: ${COMPANY_ID}" "${BASE_URL}/api/v1/products")
if [ "$STATUS" != "401" ]; then
  echo "FAIL: expected 401, got ${STATUS}"
  exit 1
fi
echo "OK: 401 Unauthorized enforced"

echo "==> 3. Login as AUDITOR and verify RBAC blocks write (expect 403)"
DOMAIN="lending.example.com"
AUDITOR_EMAIL="auditor@${DOMAIN}"
AUDITOR_TOKEN=$(curl -fsS -X POST "${BASE_URL}/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"${AUDITOR_EMAIL}\",\"password\":\"${DEMO_PASS}\"}" | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

RBAC_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/api/v1/companies" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${AUDITOR_TOKEN}" \
  -H "X-Company-Id: ${COMPANY_ID}" \
  -H "X-Idempotency-Key: smoke-rbac-1" \
  -d '{"name":"Should Fail Corp"}')
if [ "$RBAC_STATUS" != "403" ]; then
  echo "FAIL: expected 403 for AUDITOR write, got ${RBAC_STATUS}"
  exit 1
fi
echo "OK: 403 Forbidden enforced for AUDITOR"

echo "==> 4. Login as ADMIN"
ADMIN_EMAIL="admin@${DOMAIN}"
ADMIN_TOKEN=$(curl -fsS -X POST "${BASE_URL}/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"${ADMIN_EMAIL}\",\"password\":\"${DEMO_PASS}\"}" | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

echo "==> 5. Verify authenticated GET endpoints via Nginx -> Core -> PostgreSQL"
for path in /api/v1/auth/me /api/v1/products /api/v1/credit-accounts /api/v1/journal-entries /api/v1/collections; do
  code=$(curl -s -o /dev/null -w "%{http_code}" \
    -H "Authorization: Bearer ${ADMIN_TOKEN}" \
    -H "X-Company-Id: ${COMPANY_ID}" \
    "${BASE_URL}${path}")
  if [ "$code" != "200" ]; then
    echo "FAIL: GET ${path} returned ${code}"
    exit 1
  fi
  echo "OK: GET ${path} -> 200"
done

echo "==> ALL E2E SMOKE TESTS PASSED!"
