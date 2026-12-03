# Lending Engine UI (`lending-engine-ui`)

A standalone, interactive Lending Operations & Ledger Studio designed for the **`lending-engine-core`** OpenAPI v1 REST engine.

## Features

- **Landing + Interactive Console**: Clean editorial SaaS aesthetic with light & dark mode, airy sidebar navigation, and tabular financial typography.
- **Time-Travel EOD Simulator**: Advance the business date (`+1d`, `+7d`, `+30d`) to trigger End-of-Day batch calculations, overdue transitions, penalty accruals, and **OJK 100% total-cost cap** enforcement.
- **Credit Lifecycle Workbench**: Originate Term Loans, BNPL Bullets, and Revolving Virtual Credit Cards (`STATEMENT_BASED`); disburse loans, freeze/unfreeze accounts, authorize & settle VCC drawdowns, early-settle, or write-off.
- **Interactive Payment Waterfall & Reversals**: Preview live FIFO allocation (`Penalty → Fee → Interest → Principal`) before posting repayments, and reverse payments with automatic counter-journals.
- **Immutable Double-Entry Ledger**: Inspect balanced General Ledger journal entries (`Σ Debits === Σ Credits`) generated for every lifecycle event.
- **Dual Mode (Sandbox & Live `lending-engine-core` API)**: Works out of the box in **Interactive Sandbox Mode** with zero backend setup, or switch to **Live API Mode** in the API Inspector Drawer (`Base URL` + `X-Company-Id` + automatic `X-Idempotency-Key` headers).

## Quick Start

```bash
npm install
npm run dev
```

Open `http://localhost:5175`.

## Production Build

```bash
npm run build
npm run preview
```
