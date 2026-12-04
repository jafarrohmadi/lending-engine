import React from 'react';
import {
  ArrowRight,
  ArrowUpRight,
  BookOpen,
  Moon,
  Sun,
} from 'lucide-react';
import { BrandMark } from './BrandMark';

interface LandingViewProps {
  onLaunchConsole: () => void;
  darkMode: boolean;
  onToggleDark: () => void;
}

const ARCHITECTURE_SPECS = [
  {
    layer: '01 · Domain & State',
    title: 'Go DDD / CQRS Core',
    spec: 'INSTALLMENT_BASED · BULLET_REPAYMENT · STATEMENT_BASED',
    detail: 'Deterministic state machines, FIFO repayment waterfall, restructure, and early settlement.',
  },
  {
    layer: '02 · Ledger & Precision',
    title: 'PostgreSQL 16 ACID',
    spec: 'DECIMAL(20,4) · Deferred Balance Trigger',
    detail: 'Immutable double-entry journals enforced in Go and at database commit (Σ DR = Σ CR).',
  },
  {
    layer: '03 · Security & Tenancy',
    title: 'JWT Auth + Fail-Closed RBAC',
    spec: '4 Roles · Company Scoping · Idempotency',
    detail: 'HS256 JWT with revocation store, anchored route policies, and PostgreSQL idempotency locks.',
  },
  {
    layer: '04 · Async & Compliance',
    title: 'RabbitMQ EOD + Outbox',
    spec: 'eod.process + DLQ · Cost Cap',
    detail: 'Per-account isolated EOD accrual, configurable interest/penalty cap, and signed webhooks.',
  },
];

export const LandingView: React.FC<LandingViewProps> = ({
  onLaunchConsole,
  darkMode,
  onToggleDark,
}) => {
  return (
    <div className="min-h-[100dvh] bg-[#F7F8FA] dark:bg-[#090A0F] text-[#0F172A] dark:text-slate-100 flex flex-col">
      {/* Top Bar */}
      <header className="sticky top-0 z-40 bg-white/95 dark:bg-[#0C0E14]/95 backdrop-blur border-b border-[#E5E7EB] dark:border-[#1E2230]">
        <div className="max-w-6xl mx-auto h-14 px-5 flex items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <BrandMark className="w-7 h-7" />
            <span className="font-semibold text-sm tracking-tight">LendingEngine</span>
          </div>

          <nav className="hidden md:flex items-center gap-6 text-xs font-medium text-slate-600 dark:text-slate-400">
            <a href="/bnpl/" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              App 1: BNPL
            </a>
            <a href="/vcc/" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              App 2: VCC
            </a>
            <a href="#architecture" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              Architecture
            </a>
            <a
              href="/docs"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1 text-[#2563EB] dark:text-blue-400 hover:underline"
            >
              <BookOpen className="w-3.5 h-3.5" />
              <span>API Docs</span>
            </a>
          </nav>

          <div className="flex items-center gap-2">
            <button
              onClick={onToggleDark}
              className="w-8 h-8 rounded-md border border-[#E5E7EB] dark:border-[#242938] bg-white dark:bg-[#11131A] text-slate-500 dark:text-slate-300 flex items-center justify-center hover:border-slate-300 dark:hover:border-slate-600 transition-colors"
              aria-label="Toggle theme"
            >
              {darkMode ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
            </button>
            <button
              onClick={onLaunchConsole}
              className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-xs font-semibold transition-colors"
            >
              <span>Open Console</span>
              <ArrowUpRight className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="flex-1 max-w-6xl w-full mx-auto px-5 py-14 sm:py-16 space-y-20">
        {/* Asymmetric Hero (7 / 5 split) */}
        <section className="grid lg:grid-cols-12 gap-10 lg:gap-12 items-start">
          <div className="lg:col-span-7 space-y-6">
            <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-slate-500 dark:text-slate-400">
              Product-Agnostic Lending Core · OpenAPI v1
            </div>

            <h1 className="text-3xl sm:text-5xl font-semibold tracking-[-0.035em] leading-[1.06] text-[#0F172A] dark:text-white">
              One deterministic ledger for every credit product.
            </h1>

            <p className="text-sm sm:text-base text-slate-600 dark:text-slate-400 max-w-xl leading-relaxed">
              Configure term loans, BNPL installments, bullet paylater, or revolving corporate cards from a single Go core—backed by exact decimal arithmetic and immutable double-entry journals.
            </p>

            <div className="flex flex-wrap items-center gap-3 pt-1">
              <button
                onClick={onLaunchConsole}
                className="inline-flex items-center gap-2 px-5 py-2.5 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-sm font-semibold transition-colors"
              >
                <span>Open Operations Console</span>
                <ArrowRight className="w-4 h-4" />
              </button>
              <a
                href="/docs"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-2 px-4 py-2.5 rounded-md bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#242938] hover:border-slate-400 dark:hover:border-slate-600 text-sm font-medium text-slate-700 dark:text-slate-200 transition-colors"
              >
                <span>API Reference</span>
                <ArrowUpRight className="w-3.5 h-3.5 text-slate-400" />
              </a>
            </div>
          </div>

          {/* Right: Real Double-Entry Ledger Artifact */}
          <div className="lg:col-span-5">
            <div className="rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden shadow-sm">
              <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between text-[11px] font-mono">
                <span className="text-slate-500 dark:text-slate-400">JOURNAL_ENTRY · DISBURSEMENT</span>
                <span className="text-emerald-700 dark:text-emerald-400 font-semibold">BALANCED</span>
              </div>
              <div className="p-4 space-y-3 font-mono text-xs">
                <div className="grid grid-cols-12 text-[10px] uppercase tracking-wider text-slate-400 pb-1 border-b border-[#E5E7EB]/70 dark:border-[#1E2230]">
                  <span className="col-span-6">GL Account</span>
                  <span className="col-span-3 text-right">Debit</span>
                  <span className="col-span-3 text-right">Credit</span>
                </div>
                <div className="grid grid-cols-12 items-center tabular-nums">
                  <span className="col-span-6 text-[#0F172A] dark:text-slate-200 truncate">1201-LOAN-PORTFOLIO</span>
                  <span className="col-span-3 text-right font-semibold text-[#0F172A] dark:text-white">4,500,000.00</span>
                  <span className="col-span-3 text-right text-slate-400">—</span>
                </div>
                <div className="grid grid-cols-12 items-center tabular-nums">
                  <span className="col-span-6 text-[#0F172A] dark:text-slate-200 truncate">1001-CASH</span>
                  <span className="col-span-3 text-right text-slate-400">—</span>
                  <span className="col-span-3 text-right font-semibold text-[#0F172A] dark:text-white">4,500,000.00</span>
                </div>
                <div className="pt-2.5 mt-1 border-t border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between text-[11px]">
                  <span className="text-slate-500">DECIMAL(20,4) · Σ DR = Σ CR</span>
                  <span className="text-[#2563EB] dark:text-blue-400 font-semibold">0.0000 drift</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* 2 Live Applications Built on the Same Skeleton */}
        <section id="apps" className="space-y-5">
          <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-2 border-b border-[#E5E7EB] dark:border-[#1E2230] pb-3">
            <div>
              <div className="text-[11px] font-mono uppercase tracking-[0.12em] text-slate-500">
                Skeleton Crew Reference Applications
              </div>
              <h2 className="text-lg font-semibold tracking-tight mt-0.5">
                Two distinct lending products, zero core forks.
              </h2>
            </div>
            <span className="text-xs font-mono text-slate-500">Shared API · Shared GL</span>
          </div>

          <div className="grid md:grid-cols-2 gap-5">
            <a
              href="/bnpl/"
              className="group p-6 rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] hover:border-[#2563EB] dark:hover:border-blue-500 transition-colors flex flex-col justify-between gap-6"
            >
              <div className="space-y-3">
                <div className="flex items-center justify-between text-[11px] font-mono">
                  <span className="text-[#2563EB] dark:text-blue-400 font-semibold">APP 01 · /bnpl/</span>
                  <ArrowUpRight className="w-4 h-4 text-slate-400 group-hover:text-[#2563EB] transition-colors" />
                </div>
                <div>
                  <h3 className="text-base font-semibold tracking-tight">KiraPay BNPL Checkout</h3>
                  <p className="text-xs text-slate-600 dark:text-slate-400 mt-1 leading-relaxed">
                    Consumer point-of-sale checkout supporting 30-day bullet paylater and 3x/6x declining installments with live schedule generation and FIFO waterfall repayment.
                  </p>
                </div>
              </div>
              <div className="pt-3 border-t border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between text-[11px] font-mono">
                <span className="text-slate-500">BULLET_REPAYMENT · INSTALLMENT_BASED</span>
                <span className="font-semibold text-[#0F172A] dark:text-white group-hover:text-[#2563EB]">
                  Open App →
                </span>
              </div>
            </a>

            <a
              href="/vcc/"
              className="group p-6 rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] hover:border-[#2563EB] dark:hover:border-blue-500 transition-colors flex flex-col justify-between gap-6"
            >
              <div className="space-y-3">
                <div className="flex items-center justify-between text-[11px] font-mono">
                  <span className="text-[#2563EB] dark:text-blue-400 font-semibold">APP 02 · /vcc/</span>
                  <ArrowUpRight className="w-4 h-4 text-slate-400 group-hover:text-[#2563EB] transition-colors" />
                </div>
                <div>
                  <h3 className="text-base font-semibold tracking-tight">VaultCard Corporate VCC</h3>
                  <p className="text-xs text-slate-600 dark:text-slate-400 mt-1 leading-relaxed">
                    B2B revolving corporate credit line with two-phase merchant drawdown authorization and settlement, real-time available limit tracking, and card freeze controls.
                  </p>
                </div>
              </div>
              <div className="pt-3 border-t border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between text-[11px] font-mono">
                <span className="text-slate-500">STATEMENT_BASED · DRAWDOWNS</span>
                <span className="font-semibold text-[#0F172A] dark:text-white group-hover:text-[#2563EB]">
                  Open App →
                </span>
              </div>
            </a>
          </div>
        </section>

        {/* Technical Specification Matrix (Replaces generic 4-icon cards) */}
        <section id="architecture" className="space-y-5">
          <div className="border-b border-[#E5E7EB] dark:border-[#1E2230] pb-3">
            <div className="text-[11px] font-mono uppercase tracking-[0.12em] text-slate-500">
              System Architecture
            </div>
            <h2 className="text-lg font-semibold tracking-tight mt-0.5">
              Engine guarantees &amp; runtime boundaries.
            </h2>
          </div>

          <div className="rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] divide-y divide-[#E5E7EB] dark:divide-[#1E2230]">
            {ARCHITECTURE_SPECS.map((row) => (
              <div
                key={row.layer}
                className="p-4 sm:px-6 grid md:grid-cols-12 gap-2 md:gap-4 items-baseline text-xs"
              >
                <div className="md:col-span-3 font-mono text-[11px] text-slate-500">
                  {row.layer}
                </div>
                <div className="md:col-span-3 font-semibold text-[#0F172A] dark:text-white">
                  {row.title}
                </div>
                <div className="md:col-span-6 space-y-1">
                  <div className="font-mono text-[11px] text-[#2563EB] dark:text-blue-400">
                    {row.spec}
                  </div>
                  <p className="text-slate-600 dark:text-slate-400 leading-relaxed">
                    {row.detail}
                  </p>
                </div>
              </div>
            ))}
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="border-t border-[#E5E7EB] dark:border-[#1E2230] bg-white/80 dark:bg-[#0C0E14]/80">
        <div className="max-w-6xl mx-auto px-5 py-5 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-slate-500">
          <span>LendingEngine · MIT License</span>
          <div className="flex items-center gap-5 font-mono">
            <a href="/docs" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white">
              /docs
            </a>
            <a href="/docs/openapi.yaml" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white">
              openapi.yaml
            </a>
            <a href="/bnpl/" className="hover:text-[#0F172A] dark:hover:text-white">
              /bnpl/
            </a>
            <a href="/vcc/" className="hover:text-[#0F172A] dark:hover:text-white">
              /vcc/
            </a>
          </div>
        </div>
      </footer>
    </div>
  );
};
