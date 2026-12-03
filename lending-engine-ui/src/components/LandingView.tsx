import React from 'react';
import {
  ArrowRight,
  ArrowUpRight,
  BookOpen,
  Check,
  Clock,
  Layers,
  Moon,
  ShieldCheck,
  Sun,
  Terminal,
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
    <div className="relative min-h-[100dvh] bg-[#FAFAFB] dark:bg-[#08090D] text-[#0F172A] dark:text-slate-100 overflow-x-hidden">
      {/* Subtle architectural top light */}
      <div
        aria-hidden="true"
        className="pointer-events-none fixed inset-x-0 top-0 h-[520px] bg-[radial-gradient(ellipse_70%_50%_at_50%_-10%,rgba(37,99,235,0.08),transparent_70%)] dark:bg-[radial-gradient(ellipse_70%_50%_at_50%_-10%,rgba(37,99,235,0.16),transparent_70%)]"
      />

      {/* Detached Floating Island Navbar */}
      <div className="sticky top-4 z-40 px-4">
        <header className="max-w-5xl mx-auto h-13 px-3 sm:px-4 py-2 rounded-full bg-white/85 dark:bg-[#11131A]/85 backdrop-blur-xl ring-1 ring-slate-900/[0.08] dark:ring-white/[0.09] shadow-[0_8px_30px_rgb(15,23,42,0.06)] flex items-center justify-between gap-4">
          <div className="flex items-center gap-2.5 pl-1">
            <div className="w-7 h-7 rounded-full bg-[#111827] dark:bg-white text-white dark:text-[#111827] flex items-center justify-center font-bold text-[11px] tracking-tight">
              LE
            </div>
            <span className="font-semibold text-sm tracking-tight text-[#0F172A] dark:text-white">
              LendingEngine
            </span>
          </div>

          <nav className="hidden md:flex items-center gap-6 text-[13px] font-medium text-slate-600 dark:text-slate-400">
            <a href="#architecture" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              Architecture
            </a>
            <a href="#comparison" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              Comparison
            </a>
            <a href="#deploy" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              Self-Host
            </a>
            <a
              href="/docs"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 text-[#2563EB] dark:text-blue-400 hover:underline transition-colors"
            >
              <BookOpen className="w-3.5 h-3.5" />
              <span>API Docs</span>
            </a>
          </nav>

          <div className="flex items-center gap-2">
            <button
              onClick={onToggleDark}
              className="w-8 h-8 rounded-full ring-1 ring-slate-900/[0.08] dark:ring-white/10 bg-white dark:bg-[#181B24] text-slate-500 dark:text-slate-300 hover:text-[#0F172A] flex items-center justify-center transition-colors"
              aria-label="Toggle theme"
            >
              {darkMode ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
            </button>
            <button
              onClick={onLaunchConsole}
              className="group inline-flex items-center gap-2 pl-4 pr-1.5 py-1.5 rounded-full bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-xs font-medium transition-all duration-300 active:scale-[0.98]"
            >
              <span>Open Console</span>
              <span className="w-6 h-6 rounded-full bg-white/15 dark:bg-black/10 flex items-center justify-center transition-transform duration-300 group-hover:translate-x-0.5">
                <ArrowUpRight className="w-3.5 h-3.5" />
              </span>
            </button>
          </div>
        </header>
      </div>

      {/* Asymmetric Editorial Split Hero */}
      <section className="relative z-10 max-w-6xl mx-auto px-6 pt-16 pb-20 lg:pt-24 lg:pb-28">
        <div className="grid lg:grid-cols-12 gap-12 lg:gap-10 items-center">
          {/* Left: High-Contrast Editorial Copy */}
          <div className="lg:col-span-6 space-y-6">
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.08] dark:ring-white/10 text-[11px] font-medium text-slate-600 dark:text-slate-300">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
              <span>lending-engine-core · OpenAPI v1 · Double-Entry GL</span>
            </div>

            <h1 className="text-4xl sm:text-5xl lg:text-[3.4rem] font-semibold tracking-[-0.035em] leading-[1.06] text-[#0F172A] dark:text-white">
              Core lending infrastructure with zero ledger drift.
            </h1>

            <p className="text-base text-slate-600 dark:text-slate-400 leading-relaxed max-w-xl">
              Run Term Loans, BNPL, and Revolving Virtual Credit Cards on one deterministic Go engine.
              Automate FIFO payment waterfalls, EOD accruals, OJK 100% cost caps, and balanced
              double-entry accounting out of the box.
            </p>

            <div className="flex flex-wrap items-center gap-3 pt-1">
              <button
                onClick={onLaunchConsole}
                className="group inline-flex items-center gap-3 pl-5 pr-2 py-2.5 rounded-full bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-sm font-medium transition-all duration-300 active:scale-[0.98]"
              >
                <span>Launch Operations Console</span>
                <span className="w-7 h-7 rounded-full bg-white/15 dark:bg-black/10 flex items-center justify-center transition-transform duration-300 group-hover:translate-x-0.5">
                  <ArrowRight className="w-3.5 h-3.5" />
                </span>
              </button>
              <a
                href="/docs"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-2 px-5 py-3 rounded-full bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.08] dark:ring-white/10 hover:ring-slate-900/20 text-sm font-medium text-slate-700 dark:text-slate-200 transition-all"
              >
                <BookOpen className="w-4 h-4 text-[#2563EB]" />
                <span>API Docs (OpenAPI v1)</span>
                <ArrowUpRight className="w-3.5 h-3.5 opacity-60" />
              </a>
              <a
                href="#architecture"
                className="inline-flex items-center gap-2 px-4 py-3 rounded-full text-sm font-medium text-slate-600 dark:text-slate-400 hover:text-[#0F172A] dark:hover:text-white transition-all"
              >
                <Terminal className="w-4 h-4 text-slate-400" />
                <span>Architecture</span>
              </a>
            </div>

            <div className="pt-4 border-t border-slate-200/80 dark:border-white/[0.08] grid grid-cols-3 gap-4 text-xs">
              <div>
                <div className="font-mono font-semibold text-sm text-[#0F172A] dark:text-white">
                  100% Cap
                </div>
                <div className="text-slate-500 mt-0.5">Native OJK EOD rule</div>
              </div>
              <div>
                <div className="font-mono font-semibold text-sm text-[#0F172A] dark:text-white">
                  Σ DR = Σ CR
                </div>
                <div className="text-slate-500 mt-0.5">Atomic GL journals</div>
              </div>
              <div>
                <div className="font-mono font-semibold text-sm text-[#0F172A] dark:text-white">
                  Zero Lock-in
                </div>
                <div className="text-slate-500 mt-0.5">Self-hosted Go + SQL</div>
              </div>
            </div>
          </div>

          {/* Right: Double-Bezel Hardware-Grade Ledger Preview */}
          <div className="lg:col-span-6">
            <div className="p-2 rounded-[22px] bg-slate-900/[0.035] dark:bg-white/[0.04] ring-1 ring-slate-900/[0.07] dark:ring-white/[0.08]">
              <div className="rounded-[16px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07] shadow-[0_20px_50px_-16px_rgba(15,23,42,0.12)] overflow-hidden">
                {/* Card Header */}
                <div className="px-5 py-3.5 border-b border-slate-100 dark:border-white/[0.06] flex items-center justify-between text-xs">
                  <div className="flex items-center gap-2 font-mono text-slate-500">
                    <span className="w-2 h-2 rounded-full bg-emerald-500" />
                    <span>FIFO Waterfall · CRQ-2026-0002</span>
                  </div>
                  <span className="font-mono text-[11px] font-medium text-emerald-700 dark:text-emerald-400">
                    BALANCED
                  </span>
                </div>

                <div className="p-5 space-y-5">
                  <div className="flex items-end justify-between">
                    <div>
                      <div className="text-[11px] uppercase tracking-wider text-slate-400 font-medium">
                        Repayment Allocation
                      </div>
                      <div className="font-mono text-2xl font-semibold tabular-nums text-[#0F172A] dark:text-white mt-0.5">
                        Rp 2.500.000
                      </div>
                    </div>
                    <span className="px-2 py-0.5 rounded bg-amber-50 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 font-mono text-[11px] font-medium">
                      14d DPD
                    </span>
                  </div>

                  {/* Waterfall Bars */}
                  <div className="space-y-2.5 text-xs">
                    {[
                      { label: '01 · Penalty Receivable', val: 'Rp 315.000', w: '18%', color: 'bg-rose-500' },
                      { label: '02 · Admin Fee', val: 'Rp 67.500', w: '8%', color: 'bg-amber-500' },
                      { label: '03 · Interest Income', val: 'Rp 67.500', w: '8%', color: 'bg-[#2563EB]' },
                      { label: '04 · Principal Reduction', val: 'Rp 2.050.000', w: '66%', color: 'bg-emerald-600' },
                    ].map((row) => (
                      <div key={row.label} className="space-y-1">
                        <div className="flex justify-between font-mono text-[11px]">
                          <span className="text-slate-600 dark:text-slate-300">{row.label}</span>
                          <span className="font-semibold tabular-nums">{row.val}</span>
                        </div>
                        <div className="h-1.5 rounded-full bg-slate-100 dark:bg-[#1B1F2B] overflow-hidden">
                          <div className={`h-full rounded-full ${row.color}`} style={{ width: row.w }} />
                        </div>
                      </div>
                    ))}
                  </div>

                  {/* Balanced GL Preview */}
                  <div className="pt-4 border-t border-slate-100 dark:border-white/[0.06] space-y-1.5 font-mono text-[11px]">
                    <div className="text-[10px] font-sans uppercase tracking-wider text-slate-400 font-semibold mb-2">
                      Atomic Double-Entry Journal
                    </div>
                    <div className="flex justify-between text-emerald-700 dark:text-emerald-400">
                      <span>DR 1010 · Cash / Virtual Account</span>
                      <span className="tabular-nums">2.500.000</span>
                    </div>
                    <div className="flex justify-between text-slate-600 dark:text-slate-400">
                      <span>CR 1250 · Penalty Receivable</span>
                      <span className="tabular-nums">315.000</span>
                    </div>
                    <div className="flex justify-between text-slate-600 dark:text-slate-400">
                      <span>CR 4200 · Admin &amp; Origination Fee</span>
                      <span className="tabular-nums">67.500</span>
                    </div>
                    <div className="flex justify-between text-slate-600 dark:text-slate-400">
                      <span>CR 4100 · Interest Income</span>
                      <span className="tabular-nums">67.500</span>
                    </div>
                    <div className="flex justify-between text-slate-600 dark:text-slate-400">
                      <span>CR 1200 · Loan Receivable (Principal)</span>
                      <span className="tabular-nums">2.050.000</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Asymmetrical Bento Architecture Section */}
      <section id="architecture" className="max-w-6xl mx-auto px-6 py-20 border-t border-slate-200/70 dark:border-white/[0.06]">
        <div className="max-w-xl mb-12">
          <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-[#2563EB] dark:text-blue-400 font-semibold">
            Core Capabilities
          </div>
          <h2 className="text-3xl font-semibold tracking-tight mt-2 text-[#0F172A] dark:text-white">
            Engineered for finance teams and backend architects.
          </h2>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-12 gap-5">
          {/* Card 1: 7-col */}
          <div className="md:col-span-7 p-1.5 rounded-[20px] bg-slate-900/[0.025] dark:bg-white/[0.03] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07]">
            <div className="h-full p-7 rounded-[14px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.05] dark:ring-white/[0.06] flex flex-col justify-between gap-6">
              <div className="w-9 h-9 rounded-lg bg-[#F3F4F6] dark:bg-[#1B1F2B] flex items-center justify-center text-[#0F172A] dark:text-white">
                <BookOpen className="w-4 h-4" />
              </div>
              <div>
                <h3 className="text-lg font-semibold">Immutable Double-Entry General Ledger</h3>
                <p className="text-sm text-slate-500 dark:text-slate-400 mt-1.5 leading-relaxed">
                  Every disbursement, accrual, repayment, chargeback reversal, and write-off emits
                  balanced debit/credit entries with zero soft deletes and instant Trial Balance reconciliation.
                </p>
              </div>
            </div>
          </div>

          {/* Card 2: 5-col */}
          <div className="md:col-span-5 p-1.5 rounded-[20px] bg-slate-900/[0.025] dark:bg-white/[0.03] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07]">
            <div className="h-full p-7 rounded-[14px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.05] dark:ring-white/[0.06] flex flex-col justify-between gap-6">
              <div className="w-9 h-9 rounded-lg bg-[#F3F4F6] dark:bg-[#1B1F2B] flex items-center justify-center text-[#0F172A] dark:text-white">
                <Clock className="w-4 h-4" />
              </div>
              <div>
                <h3 className="text-lg font-semibold">Time-Travel EOD &amp; OJK Cap</h3>
                <p className="text-sm text-slate-500 dark:text-slate-400 mt-1.5 leading-relaxed">
                  Simulate +1d, +7d, or +30d batches to verify grace periods, DPD transitions, and
                  automatic 100% total-cost cap enforcement.
                </p>
              </div>
            </div>
          </div>

          {/* Card 3: 5-col */}
          <div className="md:col-span-5 p-1.5 rounded-[20px] bg-slate-900/[0.025] dark:bg-white/[0.03] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07]">
            <div className="h-full p-7 rounded-[14px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.05] dark:ring-white/[0.06] flex flex-col justify-between gap-6">
              <div className="w-9 h-9 rounded-lg bg-[#F3F4F6] dark:bg-[#1B1F2B] flex items-center justify-center text-[#0F172A] dark:text-white">
                <Layers className="w-4 h-4" />
              </div>
              <div>
                <h3 className="text-lg font-semibold">Term Loan, BNPL &amp; Revolving VCC</h3>
                <p className="text-sm text-slate-500 dark:text-slate-400 mt-1.5 leading-relaxed">
                  Declining annuity, flat rate, 30-day bullets, and two-phase Auth &amp; Settle virtual
                  credit lines unified in one schema.
                </p>
              </div>
            </div>
          </div>

          {/* Card 4: 7-col */}
          <div className="md:col-span-7 p-1.5 rounded-[20px] bg-slate-900/[0.025] dark:bg-white/[0.03] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07]">
            <div className="h-full p-7 rounded-[14px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.05] dark:ring-white/[0.06] flex flex-col justify-between gap-6">
              <div className="w-9 h-9 rounded-lg bg-[#F3F4F6] dark:bg-[#1B1F2B] flex items-center justify-center text-[#0F172A] dark:text-white">
                <ShieldCheck className="w-4 h-4" />
              </div>
              <div>
                <h3 className="text-lg font-semibold">Multi-Tenant RBAC, JWT &amp; Idempotency</h3>
                <p className="text-sm text-slate-500 dark:text-slate-400 mt-1.5 leading-relaxed">
                  Built-in cross-tenant isolation (<code className="font-mono text-xs">X-Company-Id</code>), role-based authorization
                  (<code className="font-mono text-xs">ADMIN</code>, <code className="font-mono text-xs">OPS</code>, <code className="font-mono text-xs">RISK</code>, <code className="font-mono text-xs">AUDITOR</code>), audit trails, and transactional outbox webhooks.
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Competitor Comparison Matrix */}
      <section id="comparison" className="max-w-6xl mx-auto px-6 py-20 border-t border-slate-200/70 dark:border-white/[0.06]">
        <div className="max-w-xl mb-10">
          <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-[#2563EB] dark:text-blue-400 font-semibold">
            Market Comparison
          </div>
          <h2 className="text-3xl font-semibold tracking-tight mt-2 text-[#0F172A] dark:text-white">
            Own your lending core without SaaS tax.
          </h2>
        </div>

        <div className="rounded-xl bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.08] dark:ring-white/[0.08] overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] tracking-wider border-b border-slate-200 dark:border-white/[0.06]">
                <tr>
                  <th className="px-5 py-3.5">Capability</th>
                  <th className="px-5 py-3.5 text-[#0F172A] dark:text-white font-semibold">
                    lending-engine-core
                  </th>
                  <th className="px-5 py-3.5">Mambu / LoanPro</th>
                  <th className="px-5 py-3.5">Apache Fineract</th>
                  <th className="px-5 py-3.5">Build In-House</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 dark:divide-white/[0.06]">
                {[
                  ['Deployment', 'Self-hosted Go + Docker', 'Closed SaaS (per-loan fee)', 'Heavy Java monolith', 'Self-hosted'],
                  ['OJK 100% Cap', 'Native in EOD engine', 'Custom scripting', 'Not supported', '6+ weeks dev'],
                  ['Double-Entry GL', 'Atomic per event', 'Higher tier add-on', 'Legacy COA setup', 'High drift risk'],
                  ['Term + BNPL + VCC', 'Unified engine', 'Separate modules', 'Limited VCC', '3–6 months build'],
                  ['Ops Console + Auth', 'Included (JWT + RBAC)', 'Admin portal', 'Dated UI', 'Separate FE team'],
                ].map(([cap, us, saas, oss, inhouse]) => (
                  <tr key={cap}>
                    <td className="px-5 py-3.5 font-medium text-[#0F172A] dark:text-white">{cap}</td>
                    <td className="px-5 py-3.5 font-semibold text-[#0F172A] dark:text-white">
                      <span className="inline-flex items-center gap-1.5">
                        <Check className="w-3.5 h-3.5 text-emerald-600" />
                        {us}
                      </span>
                    </td>
                    <td className="px-5 py-3.5 text-slate-500">{saas}</td>
                    <td className="px-5 py-3.5 text-slate-500">{oss}</td>
                    <td className="px-5 py-3.5 text-slate-500">{inhouse}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </section>

      {/* Minimalist Obsidian CTA Footer */}
      <section id="deploy" className="max-w-6xl mx-auto px-6 py-20">
        <div className="rounded-2xl bg-[#111827] dark:bg-[#141722] text-white p-8 sm:p-12 ring-1 ring-white/10 flex flex-col md:flex-row items-start md:items-center justify-between gap-8">
          <div className="max-w-xl space-y-2.5">
            <div className="font-mono text-[11px] uppercase tracking-widest text-slate-400">
              Ready in 60 seconds
            </div>
            <h2 className="text-2xl sm:text-3xl font-semibold tracking-tight">
              Inspect live disbursements, waterfalls, and balanced ledgers.
            </h2>
            <p className="text-sm text-slate-400">
              Sign in with JWT &amp; RBAC to operate your self-hosted{' '}
              <code className="font-mono text-xs text-slate-200">lending-engine-core</code> instance or explore the interactive Swagger docs at{' '}
              <a href="/docs" target="_blank" rel="noreferrer" className="font-mono text-xs text-blue-300 underline hover:text-blue-200">
                /docs
              </a>
              .
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-3 shrink-0">
            <a
              href="/docs"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-2 px-5 py-3 rounded-full bg-white/10 hover:bg-white/15 ring-1 ring-white/15 text-white text-sm font-medium transition-all"
            >
              <BookOpen className="w-4 h-4" />
              <span>API Docs</span>
              <ArrowUpRight className="w-3.5 h-3.5 opacity-75" />
            </a>
            <button
              onClick={onLaunchConsole}
              className="group inline-flex items-center gap-3 pl-5 pr-2 py-2.5 rounded-full bg-white text-[#111827] hover:bg-slate-100 text-sm font-semibold transition-all"
            >
              <span>Open Console</span>
              <span className="w-7 h-7 rounded-full bg-black/5 flex items-center justify-center transition-transform group-hover:translate-x-0.5">
                <ArrowRight className="w-3.5 h-3.5" />
              </span>
            </button>
          </div>
        </div>
      </section>

      <footer className="max-w-6xl mx-auto px-6 py-8 border-t border-slate-200/70 dark:border-white/[0.06] flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-500">
        <span>LendingEngine · Core Credit &amp; Ledger Infrastructure</span>
        <div className="flex items-center gap-4 font-mono">
          <a href="/docs" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
            Swagger UI (/docs)
          </a>
          <a href="/docs/openapi.yaml" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
            OpenAPI YAML
          </a>
          <span className="hidden sm:inline">Go · PostgreSQL · RabbitMQ</span>
        </div>
      </footer>
    </div>
  );
};
