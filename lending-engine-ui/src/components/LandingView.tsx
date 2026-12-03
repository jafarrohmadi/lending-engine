import React from 'react';
import {
  ArrowRight,
  ArrowUpRight,
  BookOpen,
  Database,
  Layers,
  Moon,
  Server,
  ShieldCheck,
  Sun,
} from 'lucide-react';

interface LandingViewProps {
  onLaunchConsole: () => void;
  darkMode: boolean;
  onToggleDark: () => void;
}

export const LandingView: React.FC<LandingViewProps> = ({
  onLaunchConsole,
  darkMode,
  onToggleDark,
}) => {
  return (
    <div className="min-h-[100dvh] bg-[#F7F8FA] dark:bg-[#090A0F] text-[#0F172A] dark:text-slate-100 flex flex-col">
      {/* Minimal Top Bar */}
      <header className="sticky top-0 z-40 bg-white/95 dark:bg-[#0C0E14]/95 backdrop-blur border-b border-[#E5E7EB] dark:border-[#1E2230]">
        <div className="max-w-5xl mx-auto h-14 px-5 flex items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <div className="w-7 h-7 rounded-md bg-[#111827] dark:bg-white text-white dark:text-[#111827] flex items-center justify-center font-bold text-[11px]">
              LE
            </div>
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
              className="w-8 h-8 rounded-md border border-[#E5E7EB] dark:border-[#242938] bg-white dark:bg-[#11131A] text-slate-500 dark:text-slate-300 flex items-center justify-center"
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
      <main className="flex-1 max-w-5xl w-full mx-auto px-5 py-14 space-y-14">
        {/* Hero */}
        <section className="max-w-2xl space-y-5">
          <div className="inline-flex items-center gap-2 px-2.5 py-1 rounded border border-[#E5E7EB] dark:border-[#242938] bg-white dark:bg-[#11131A] text-[11px] font-mono text-slate-600 dark:text-slate-400">
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
            <span>Go · PostgreSQL · RabbitMQ · OpenAPI v1</span>
          </div>

          <h1 className="text-3xl sm:text-5xl font-semibold tracking-[-0.03em] leading-[1.08]">
            Core lending engine with double-entry ledger.
          </h1>

          <p className="text-sm sm:text-base text-slate-600 dark:text-slate-400">
            One deterministic financial skeleton powering Term Loans, BNPL, and Revolving Virtual Credit Cards.
          </p>

          <div className="flex flex-wrap items-center gap-2.5 pt-1">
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
              className="inline-flex items-center gap-2 px-4 py-2.5 rounded-md bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#242938] hover:border-slate-400 text-sm font-medium text-slate-700 dark:text-slate-200 transition-colors"
            >
              <BookOpen className="w-4 h-4 text-[#2563EB]" />
              <span>API Docs</span>
              <ArrowUpRight className="w-3.5 h-3.5 opacity-60" />
            </a>
          </div>
        </section>

        {/* 2 Live Skeleton Apps */}
        <section id="apps" className="space-y-4">
          <div className="text-[11px] font-mono uppercase tracking-[0.12em] text-slate-500 font-semibold">
            2 Live Apps · 1 Core Skeleton
          </div>
          <div className="grid md:grid-cols-2 gap-4">
            <a
              href="/bnpl/"
              className="group p-5 rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] hover:border-amber-500/60 transition-all flex flex-col justify-between gap-4"
            >
              <div className="space-y-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-[11px] font-mono text-amber-700 dark:text-amber-400 font-semibold">
                    App 1 · /bnpl/
                  </span>
                  <ArrowUpRight className="w-4 h-4 text-slate-400 group-hover:text-amber-600" />
                </div>
                <h2 className="text-base font-semibold">KiraPay BNPL Checkout</h2>
                <p className="text-xs text-slate-600 dark:text-slate-400">
                  PayLater 30-day bullet &amp; 3x/6x installments with live FIFO repayment.
                </p>
              </div>
              <span className="text-xs font-semibold text-amber-700 dark:text-amber-400">
                Launch Storefront →
              </span>
            </a>

            <a
              href="/vcc/"
              className="group p-5 rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] hover:border-blue-500/60 transition-all flex flex-col justify-between gap-4"
            >
              <div className="space-y-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-[11px] font-mono text-[#2563EB] dark:text-blue-400 font-semibold">
                    App 2 · /vcc/
                  </span>
                  <ArrowUpRight className="w-4 h-4 text-slate-400 group-hover:text-blue-500" />
                </div>
                <h2 className="text-base font-semibold">VaultCard Corporate VCC</h2>
                <p className="text-xs text-slate-600 dark:text-slate-400">
                  Revolving virtual cards with 2-phase Authorize &amp; Settle + Freeze controls.
                </p>
              </div>
              <span className="text-xs font-semibold text-[#2563EB] dark:text-blue-400">
                Launch Treasury Portal →
              </span>
            </a>
          </div>
        </section>

        {/* Compact Architecture Strip */}
        <section id="architecture" className="space-y-4">
          <div className="text-[11px] font-mono uppercase tracking-[0.12em] text-slate-500 font-semibold">
            Architecture
          </div>
          <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-3 text-xs">
            {[
              { icon: ShieldCheck, title: 'Auth & RBAC', desc: 'HS256 JWT · 4 roles · Tenant isolation' },
              { icon: Server, title: 'Go DDD / CQRS', desc: 'State machines · FIFO waterfall · EOD' },
              { icon: Database, title: 'PostgreSQL 16', desc: 'DECIMAL(20,4) · Immutable GL (Σ DR = Σ CR)' },
              { icon: Layers, title: 'RabbitMQ + OJK Cap', desc: 'Async EOD queue · 100% cost cap' },
            ].map(({ icon: Icon, title, desc }) => (
              <div
                key={title}
                className="p-4 rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] space-y-1.5"
              >
                <Icon className="w-4 h-4 text-[#2563EB]" />
                <div className="font-semibold">{title}</div>
                <div className="text-slate-500 dark:text-slate-400">{desc}</div>
              </div>
            ))}
          </div>
        </section>
      </main>

      {/* Minimal Footer */}
      <footer className="border-t border-[#E5E7EB] dark:border-[#1E2230] bg-white/70 dark:bg-[#0C0E14]/70">
        <div className="max-w-5xl mx-auto px-5 py-5 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-slate-500">
          <span>LendingEngine · MIT License</span>
          <div className="flex items-center gap-4 font-mono">
            <a href="/docs" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white">
              API Docs (/docs)
            </a>
            <a href="/docs/openapi.yaml" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white">
              OpenAPI YAML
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
