# App 1: KiraPay BNPL Checkout (`apps/bnpl-checkout`)

A standalone **Consumer E-Commerce Buy Now, Pay Later (BNPL)** checkout storefront built on top of the **`lending-engine-core`** financial skeleton.

Live URL: **https://crediq.id/bnpl/**

## How It Uses the `lending-engine-core` Skeleton

| Storefront Action | Core Engine Endpoint | Financial Effect |
| :--- | :--- | :--- |
| Connect Merchant Session | `POST /api/v1/auth/login` | Issues HS256 JWT + tenant `company_id` |
| Ensure Liquidity & BNPL Product | `POST /api/v1/products` (the IDR liquidity pool is seeded by migration 000009) | Registers IDR facility + `BULLET` / `INSTALLMENT` product with OJK 100% cap |
| Checkout with PayLater | `POST /api/v1/credit-accounts` + `POST /api/v1/credit-accounts/{id}/disburse` | Originates credit account, generates amortization schedule, posts balanced GL journal |
| Inspect Live Schedule | `GET /api/v1/credit-accounts/{id}/schedule` | Reads exact `DECIMAL(20,4)` installment rows from PostgreSQL |
| Pay Installment | `POST /api/v1/credit-accounts/{id}/payments` | Executes FIFO payment waterfall (`PENALTY -> FEE -> INTEREST -> PRINCIPAL`) |

## Run Standalone

```bash
cd apps/bnpl-checkout
python3 -m http.server 5181
# Open http://localhost:5181 and point API Base URL to http://localhost:5175 (or https://crediq.id)
```


The page signs in as the demo **OPS** user (`ops@crediq.id`). It no longer uses ADMIN, whose token works for every company on the deployment. No password is written in the page: enter the OPS password of the deployment (`DEMO_USER_PASS`) in the sign-in fields. It is kept only in memory and cleared after sign-in.
