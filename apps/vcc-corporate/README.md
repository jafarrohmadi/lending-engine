# App 2: VaultCard Corporate VCC Portal (`apps/vcc-corporate`)

A standalone **B2B Corporate Virtual Credit Card & Treasury Spend Portal** built on the exact same **`lending-engine-core`** financial skeleton as `apps/bnpl-checkout`, proving skeleton versatility across completely different credit models.

Live URL: **https://crediq.id/vcc/**

## How It Uses the `lending-engine-core` Skeleton

| Treasury Action | Core Engine Endpoint | Financial Effect |
| :--- | :--- | :--- |
| Connect Treasury Session | `POST /api/v1/auth/login` | Issues HS256 JWT + tenant `company_id` |
| Provision Revolving VCC Product | `POST /api/v1/products` (the IDR liquidity pool is seeded by migration 000009) | Creates `STATEMENT_BASED` revolving product with billing cut-off & due day |
| Issue Virtual Corporate Card | `POST /api/v1/credit-accounts` + `POST /api/v1/credit-accounts/{id}/disburse` | Opens revolving credit line (`ACTIVE`) with real-time available limit |
| Authorize Merchant Swipe | `POST /api/v1/credit-accounts/{id}/drawdowns/authorize` | Two-phase hold reserving corporate card limit (`AUTHORIZED`) |
| Settle Merchant Capture | `POST /api/v1/credit-accounts/{id}/drawdowns/{drawdown_id}/settle` | Finalizes capture (`SETTLED`) & posts balanced double-entry GL journal |
| Card Controls (Freeze/Unfreeze) | `PATCH /api/v1/credit-accounts/{id}/freeze` & `/unfreeze` | Enforces instant state-machine lock on the credit line |
| Inspect Shared GL Ledger | `GET /api/v1/journal-entries` | Reads atomic `Σ Debits === Σ Credits` entries shared with App 1 (`bnpl-checkout`) |

## Run Standalone

```bash
cd apps/vcc-corporate
python3 -m http.server 5182
# Open http://localhost:5182 and point API Base URL to http://localhost:5175 (or https://crediq.id)
```


The page signs in as the demo **OPS** user (`ops@crediq.id`). It no longer uses ADMIN, whose token works for every company on the deployment. No password is written in the page: enter the OPS password of the deployment (`DEMO_USER_PASS`) in the sign-in fields. It is kept only in memory and cleared after sign-in.
