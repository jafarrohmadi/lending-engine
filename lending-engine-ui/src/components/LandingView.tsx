import React from 'react';
import {
  ArrowRight,
  ArrowUpRight,
  BookOpen,
  Building2,
  Check,
  Code2,
  Database,
  FileCode2,
  KeyRound,
  Layers,
  Lock,
  Moon,
  Server,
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
    <div className="min-h-[100dvh] bg-[#F7F8FA] dark:bg-[#090A0F] text-[#0F172A] dark:text-slate-100">
      {/* Flush Institutional Top Bar (No SaaS Floating Pill) */}
      <header className="sticky top-0 z-40 bg-white/95 dark:bg-[#0C0E14]/95 backdrop-blur border-b border-[#E5E7EB] dark:border-[#1E2230]">
        <div className="max-w-6xl mx-auto h-14 px-6 flex items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="w-7 h-7 rounded-md bg-[#111827] dark:bg-white text-white dark:text-[#111827] flex items-center justify-center font-bold text-[11px] tracking-tight">
              LE
            </div>
            <div className="flex items-center gap-2.5">
              <span className="font-semibold text-sm tracking-tight text-[#0F172A] dark:text-white">
                LendingEngine
              </span>
              <span className="hidden sm:inline-block text-[10px] font-mono uppercase tracking-wider px-2 py-0.5 rounded bg-slate-100 dark:bg-[#171A24] text-slate-600 dark:text-slate-400 border border-[#E5E7EB] dark:border-[#242938]">
                On-Premise Core License
              </span>
            </div>
          </div>

          <nav className="hidden md:flex items-center gap-6 text-xs font-medium text-slate-600 dark:text-slate-400">
            <a href="#apps" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              Live Apps
            </a>
            <a href="/bnpl/" className="hover:text-amber-700 dark:hover:text-amber-400 transition-colors">
              App 1: BNPL
            </a>
            <a href="/vcc/" className="hover:text-[#2563EB] dark:hover:text-blue-400 transition-colors">
              App 2: VCC
            </a>
            <a href="#architecture" className="hover:text-[#0F172A] dark:hover:text-white transition-colors">
              Architecture
            </a>
            <a
              href="/docs"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 text-[#2563EB] dark:text-blue-400 hover:underline"
            >
              <BookOpen className="w-3.5 h-3.5" />
              <span>API Docs</span>
            </a>
          </nav>

          <div className="flex items-center gap-2">
            <button
              onClick={onToggleDark}
              className="w-8 h-8 rounded-md border border-[#E5E7EB] dark:border-[#242938] bg-white dark:bg-[#11131A] text-slate-500 dark:text-slate-300 hover:text-[#0F172A] flex items-center justify-center transition-colors"
              aria-label="Toggle theme"
            >
              {darkMode ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
            </button>
            <button
              onClick={onLaunchConsole}
              className="inline-flex items-center gap-2 px-3.5 py-2 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-xs font-semibold transition-colors"
            >
              <span>Open Demo Console</span>
              <ArrowUpRight className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </header>

      {/* Hero: Source-Code Ownership / Perpetual Self-Hosted License */}
      <section className="max-w-6xl mx-auto px-6 pt-14 pb-16 lg:pt-20 lg:pb-24">
        <div className="grid lg:grid-cols-12 gap-10 items-start">
          {/* Left Column: Direct Institutional Value Prop */}
          <div className="lg:col-span-6 space-y-6">
            <div className="inline-flex items-center gap-2 px-2.5 py-1 rounded border border-[#E5E7EB] dark:border-[#242938] bg-white dark:bg-[#11131A] text-[11px] font-mono text-slate-600 dark:text-slate-300">
              <KeyRound className="w-3.5 h-3.5 text-[#2563EB]" />
              <span>PERPETUAL SOURCE LICENSE · 1 COMPANY = 1 SERVER</span>
            </div>

            <h1 className="text-3xl sm:text-4xl lg:text-[2.85rem] font-semibold tracking-[-0.03em] leading-[1.1] text-[#0F172A] dark:text-white">
              Own your core lending engine. One-time acquisition, zero SaaS tax.
            </h1>

            <p className="text-[15px] text-slate-600 dark:text-slate-400 leading-relaxed max-w-xl">
              Built for multifinance, BPR, P2P, and corporate lending teams that refuse per-loan
              SaaS rent. Acquire the complete Go core engine, PostgreSQL ledger schema, and React
              Operations Console—deploy on your own VPC or on-premise server with 100% source code
              control.
            </p>

            <div className="flex flex-wrap items-center gap-2.5 pt-1">
              <button
                onClick={onLaunchConsole}
                className="inline-flex items-center gap-2 px-5 py-2.5 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-sm font-semibold transition-colors"
              >
                <span>Open Ops Console</span>
                <ArrowRight className="w-4 h-4" />
              </button>
              <a
                href="/bnpl/"
                className="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-md bg-amber-50 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/30 hover:border-amber-400 text-sm font-semibold text-amber-800 dark:text-amber-300 transition-colors"
              >
                <span>App 1: BNPL</span>
                <ArrowUpRight className="w-3.5 h-3.5" />
              </a>
              <a
                href="/vcc/"
                className="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-md bg-blue-50 dark:bg-blue-500/10 border border-blue-200 dark:border-blue-500/30 hover:border-blue-400 text-sm font-semibold text-blue-800 dark:text-blue-300 transition-colors"
              >
                <span>App 2: Corporate VCC</span>
                <ArrowUpRight className="w-3.5 h-3.5" />
              </a>
              <a
                href="/docs"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-2 px-4 py-2.5 rounded-md bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#242938] hover:border-slate-400 text-sm font-medium text-slate-700 dark:text-slate-200 transition-colors"
              >
                <BookOpen className="w-4 h-4 text-[#2563EB]" />
                <span>API Docs</span>
              </a>
            </div>

            {/* Key Ownership Facts */}
            <div className="pt-5 border-t border-[#E5E7EB] dark:border-[#1E2230] grid grid-cols-3 gap-4 text-xs">
              <div>
                <div className="font-mono font-semibold text-sm text-[#0F172A] dark:text-white">
                  100% Code
                </div>
                <div className="text-slate-500 mt-0.5">Full Go + React + SQL</div>
              </div>
              <div>
                <div className="font-mono font-semibold text-sm text-[#0F172A] dark:text-white">
                  Rp 0 / Loan
                </div>
                <div className="text-slate-500 mt-0.5">No recurring SaaS fee</div>
              </div>
              <div>
                <div className="font-mono font-semibold text-sm text-[#0F172A] dark:text-white">
                  Dedicated VPC
                </div>
                <div className="text-slate-500 mt-0.5">Your DB, your compliance</div>
              </div>
            </div>
          </div>

          {/* Right Column: Source Code Handover Manifest & Ledger Spec */}
          <div className="lg:col-span-6">
            <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] shadow-sm overflow-hidden">
              <div className="px-4 py-3 bg-[#F9FAFB] dark:bg-[#151822] border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between text-xs">
                <div className="flex items-center gap-2 font-mono text-slate-600 dark:text-slate-300">
                  <FileCode2 className="w-3.5 h-3.5 text-[#2563EB]" />
                  <span>handover-manifest.yaml</span>
                </div>
                <span className="font-mono text-[10px] uppercase tracking-wider px-2 py-0.5 rounded bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 font-semibold">
                  Production Ready
                </span>
              </div>

              <div className="p-5 space-y-4">
                <div className="space-y-2.5">
                  {[
                    {
                      repo: 'lending-engine-core/',
                      stack: 'Go 1.24 · Echo · PostgreSQL · RabbitMQ',
                      desc: 'DDD core engine, FIFO payment waterfall, OJK 100% cap EOD worker, double-entry GL, JWT + RBAC, OpenAPI v1.',
                    },
                    {
                      repo: 'lending-engine-ui/',
                      stack: 'React 18 · TypeScript · Tailwind · Nginx',
                      desc: 'Internal Lending Operations Console: Dashboard, Loan Servicing, Collections, Accounting & Funding, Product Factory.',
                    },
                    {
                      repo: 'docker-compose.prod.yml + scripts/',
                      stack: 'Docker · TLS · Automated Backups',
                      desc: 'Hardened single-tenant deployment overlay, idempotent SQL migrations (000001–000005), smoke test, and backup scripts.',
                    },
                  ].map((item) => (
                    <div
                      key={item.repo}
                      className="p-3.5 rounded-md bg-[#F9FAFB] dark:bg-[#0D0F16] border border-[#E5E7EB] dark:border-[#1E2230]"
                    >
                      <div className="flex items-center justify-between gap-2 flex-wrap">
                        <span className="font-mono text-xs font-semibold text-[#0F172A] dark:text-white">
                          {item.repo}
                        </span>
                        <span className="font-mono text-[10px] text-slate-500">{item.stack}</span>
                      </div>
                      <p className="text-xs text-slate-600 dark:text-slate-400 mt-1.5 leading-relaxed">
                        {item.desc}
                      </p>
                    </div>
                  ))}
                </div>

                {/* Engine Determinism Strip */}
                <div className="pt-3 border-t border-[#E5E7EB] dark:border-[#1E2230] grid grid-cols-2 gap-3 font-mono text-[11px]">
                  <div className="p-2.5 rounded bg-[#F7F8FA] dark:bg-[#151822] border border-[#E5E7EB] dark:border-[#242938]">
                    <div className="text-[10px] text-slate-400 uppercase">Ledger Invariant</div>
                    <div className="font-semibold text-emerald-700 dark:text-emerald-400 mt-0.5">
                      Σ Debits === Σ Credits
                    </div>
                  </div>
                  <div className="p-2.5 rounded bg-[#F7F8FA] dark:bg-[#151822] border border-[#E5E7EB] dark:border-[#242938]">
                    <div className="text-[10px] text-slate-400 uppercase">Regulatory Guard</div>
                    <div className="font-semibold text-[#0F172A] dark:text-white mt-0.5">
                      OJK 100% Total-Cost Cap
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Deliverables Section */}
      <section id="deliverables" className="border-t border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#0C0E14]">
        <div className="max-w-6xl mx-auto px-6 py-16 lg:py-20">
          <div className="max-w-2xl mb-10">
            <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-[#2563EB] dark:text-blue-400 font-semibold">
              System Deliverables
            </div>
            <h2 className="text-2xl sm:text-3xl font-semibold tracking-tight mt-1.5 text-[#0F172A] dark:text-white">
              Everything required to run lending operations in-house.
            </h2>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
            {[
              {
                icon: Database,
                title: 'Deterministic Credit & Double-Entry GL',
                desc: 'Unified support for Term Loans (Declining Annuity & Flat), BNPL Bullets, and Revolving Virtual Credit Cards (Auth & Settle). Every disbursement, repayment, reversal, restructure, and write-off posts atomic balanced journals.',
                tags: ['FIFO Waterfall', 'Trial Balance', 'Immutable GL'],
              },
              {
                icon: Layers,
                title: 'Automated EOD Batch & OJK Compliance',
                desc: 'Grace-period-aware daily penalty accrual, automatic DPD aging transitions (ACTIVE → OVERDUE → DEFAULT), and hard 100% total-cost cap enforcement built directly into the Go domain engine.',
                tags: ['OJK 100% Cap', 'DPD Aging', 'RabbitMQ DLQ'],
              },
              {
                icon: Building2,
                title: 'Ready-to-Deploy Operations Console',
                desc: 'Clean internal back-office portal covering Portfolio Overview, Full-Page Loan Servicing, Collections Desk & PTP tracking, General Ledger & Funding Lines, Product Templates, and Operator Management.',
                tags: ['6 Ops Modules', 'Role-Gated UI', 'Live API Sync'],
              },
              {
                icon: ShieldCheck,
                title: 'Dedicated Server Security & OpenAPI v1',
                desc: 'HS256 JWT + bcrypt authentication in PostgreSQL, 4-role RBAC (ADMIN, OPS, RISK, AUDITOR), persistent token revocation, login rate limiting, audit logs, single-tenant DEFAULT_COMPANY_ID, and built-in Swagger UI.',
                tags: ['JWT + RBAC', 'Swagger /docs', 'Audit Trail'],
              },
            ].map((card) => {
              const Icon = card.icon;
              return (
                <div
                  key={card.title}
                  className="p-6 rounded-lg bg-[#F9FAFB] dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] flex flex-col justify-between gap-4"
                >
                  <div>
                    <div className="w-9 h-9 rounded-md bg-white dark:bg-[#181B24] border border-[#E5E7EB] dark:border-[#242938] flex items-center justify-center text-[#0F172A] dark:text-white mb-4">
                      <Icon className="w-4 h-4" />
                    </div>
                    <h3 className="text-base font-semibold text-[#0F172A] dark:text-white">
                      {card.title}
                    </h3>
                    <p className="text-xs sm:text-[13px] text-slate-600 dark:text-slate-400 mt-2 leading-relaxed">
                      {card.desc}
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-1.5 pt-2">
                    {card.tags.map((tag) => (
                      <span
                        key={tag}
                        className="px-2 py-0.5 rounded bg-white dark:bg-[#181B24] border border-[#E5E7EB] dark:border-[#242938] font-mono text-[10px] text-slate-600 dark:text-slate-300"
                      >
                        {tag}
                      </span>
                    ))}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      </section>

      {/* Single-Company Dedicated Architecture Blueprint */}
      <section id="architecture" className="border-t border-[#E5E7EB] dark:border-[#1E2230]">
        <div className="max-w-6xl mx-auto px-6 py-16 lg:py-20">
          <div className="grid lg:grid-cols-12 gap-8 items-center">
            <div className="lg:col-span-5 space-y-4">
              <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-[#2563EB] dark:text-blue-400 font-semibold">
                Dedicated Topology
              </div>
              <h2 className="text-2xl sm:text-3xl font-semibold tracking-tight text-[#0F172A] dark:text-white">
                Designed for 1 Company = 1 Dedicated Server.
              </h2>
              <p className="text-sm text-slate-600 dark:text-slate-400 leading-relaxed">
                Deploy inside your own private VPC, data center, or cloud account. Connect your
                existing borrower mobile app, LOS, KYC provider, or payment gateway directly to the
                REST API—with zero external vendor dependency.
              </p>
              <ul className="space-y-2 text-xs text-slate-600 dark:text-slate-300 pt-1">
                {[
                  'Single-tenant DEFAULT_COMPANY_ID mode (no header boilerplate required)',
                  'PostgreSQL database stays strictly inside your private network',
                  'Idempotency keys & transactional webhooks for payment gateway integration',
                  'One-command Docker Compose deployment + automated daily pg_dump backups',
                ].map((line) => (
                  <li key={line} className="flex items-start gap-2">
                    <Check className="w-3.5 h-3.5 text-emerald-600 shrink-0 mt-0.5" />
                    <span>{line}</span>
                  </li>
                ))}
              </ul>
            </div>

            <div className="lg:col-span-7">
              <div className="rounded-lg bg-[#111827] text-slate-200 p-6 border border-slate-800 font-mono text-xs space-y-4">
                <div className="flex items-center justify-between text-[11px] text-slate-400 border-b border-slate-800 pb-3">
                  <span className="inline-flex items-center gap-2">
                    <Server className="w-3.5 h-3.5 text-blue-400" />
                    <span>COMPANY PRIVATE VPC / ON-PREMISE SERVER</span>
                  </span>
                  <span className="text-emerald-400">ISOLATED</span>
                </div>

                <div className="grid sm:grid-cols-2 gap-3">
                  <div className="p-3 rounded bg-slate-900/90 border border-slate-800">
                    <div className="text-[10px] text-blue-400 uppercase mb-1">Internal Users</div>
                    <div className="text-white font-semibold">Ops / Risk / Finance Team</div>
                    <div className="text-[11px] text-slate-400 mt-1">
                      Browser → Nginx (:443) → Ops Console SPA
                    </div>
                  </div>
                  <div className="p-3 rounded bg-slate-900/90 border border-slate-800">
                    <div className="text-[10px] text-emerald-400 uppercase mb-1">Your Channels</div>
                    <div className="text-white font-semibold">Mobile App · LOS · VA Gateway</div>
                    <div className="text-[11px] text-slate-400 mt-1">
                      REST /api/v1/* (JWT + Idempotency Key)
                    </div>
                  </div>
                </div>

                <div className="p-3.5 rounded bg-slate-900 border border-blue-500/30">
                  <div className="flex items-center justify-between">
                    <span className="text-white font-semibold flex items-center gap-2">
                      <Code2 className="w-3.5 h-3.5 text-blue-400" />
                      lending-engine-core (Go Binary · :8080)
                    </span>
                    <span className="text-[10px] text-blue-300">/docs · /health</span>
                  </div>
                  <div className="text-[11px] text-slate-400 mt-1">
                    Products · Credit Accounts · FIFO Waterfall · Double-Entry GL · EOD · Collections
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div className="p-3 rounded bg-slate-900/90 border border-slate-800 flex items-center gap-2.5">
                    <Database className="w-4 h-4 text-emerald-400 shrink-0" />
                    <div>
                      <div className="text-white font-semibold">PostgreSQL 16</div>
                      <div className="text-[10px] text-slate-400">Private volume · Daily backup</div>
                    </div>
                  </div>
                  <div className="p-3 rounded bg-slate-900/90 border border-slate-800 flex items-center gap-2.5">
                    <Lock className="w-4 h-4 text-amber-400 shrink-0" />
                    <div>
                      <div className="text-white font-semibold">RabbitMQ 3.13</div>
                      <div className="text-[10px] text-slate-400">EOD jobs &amp; webhook outbox</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Ownership Comparison Table */}
      <section id="ownership" className="border-t border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#0C0E14]">
        <div className="max-w-6xl mx-auto px-6 py-16 lg:py-20">
          <div className="max-w-2xl mb-10">
            <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-[#2563EB] dark:text-blue-400 font-semibold">
              Total Cost of Ownership
            </div>
            <h2 className="text-2xl sm:text-3xl font-semibold tracking-tight mt-1.5 text-[#0F172A] dark:text-white">
              Perpetual Source License vs. SaaS Renting vs. In-House Build.
            </h2>
          </div>

          <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
                  <tr>
                    <th className="px-5 py-3.5">Dimension</th>
                    <th className="px-5 py-3.5 text-[#0F172A] dark:text-white font-semibold">
                      LendingEngine (One-Time Buyout)
                    </th>
                    <th className="px-5 py-3.5">SaaS Core (Mambu / LoanPro)</th>
                    <th className="px-5 py-3.5">Build From Scratch</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#E5E7EB] dark:divide-[#1E2230]">
                  {[
                    [
                      'Source Code Ownership',
                      '100% full Go, React & SQL repository handover',
                      'None (closed vendor API)',
                      '100% owned',
                    ],
                    [
                      'Recurring License Fee',
                      'Rp 0 — zero monthly or per-loan fee',
                      'High monthly base + per-active-loan tax',
                      'Ongoing engineering payroll',
                    ],
                    [
                      'Data & Regulatory Control',
                      'Your own on-premise / Indonesia VPC',
                      'Multi-tenant vendor cloud',
                      'Your own VPC',
                    ],
                    [
                      'Time to Go Live',
                      'Days (Docker + SQL migrations ready)',
                      '1–3 months vendor onboarding',
                      '9–15 months R&D + ledger QA',
                    ],
                    [
                      'Custom Product Rules',
                      'Modify Go domain code directly anytime',
                      'Limited to vendor config / paid CR',
                      'Full flexibility',
                    ],
                  ].map(([dim, buyout, saas, scratch]) => (
                    <tr key={dim}>
                      <td className="px-5 py-3.5 font-medium text-[#0F172A] dark:text-white whitespace-nowrap">
                        {dim}
                      </td>
                      <td className="px-5 py-3.5 font-semibold text-[#0F172A] dark:text-white">
                        <span className="inline-flex items-center gap-1.5">
                          <Check className="w-3.5 h-3.5 text-emerald-600 shrink-0" />
                          <span>{buyout}</span>
                        </span>
                      </td>
                      <td className="px-5 py-3.5 text-slate-500">{saas}</td>
                      <td className="px-5 py-3.5 text-slate-500">{scratch}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </section>

      {/* Skeleton Crew: 2 Distinct Live Applications */}
      <section id="apps" className="max-w-6xl mx-auto px-6 py-16 border-t border-slate-200/70 dark:border-white/[0.06]">
        <div className="max-w-2xl mb-8">
          <div className="text-[11px] font-mono uppercase tracking-[0.14em] text-[#2563EB] dark:text-blue-400 font-semibold">
            Skeleton Crew · 1 Core Foundation, 2 Distinct Applications
          </div>
          <h2 className="text-3xl font-semibold tracking-tight mt-2 text-[#0F172A] dark:text-white">
            Two completely different credit apps, one deterministic engine.
          </h2>
        </div>

        <div className="grid md:grid-cols-2 gap-6">
          <a
            href="/bnpl/"
            className="group p-6 rounded-2xl bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.08] dark:ring-white/[0.08] hover:ring-amber-500/50 transition-all flex flex-col justify-between gap-5"
          >
            <div className="space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-mono px-2.5 py-1 rounded-full bg-amber-50 dark:bg-amber-500/10 text-amber-700 dark:text-amber-300 font-semibold">
                  App 1 · apps/bnpl-checkout
                </span>
                <ArrowUpRight className="w-4 h-4 text-slate-400 group-hover:text-amber-600 transition-colors" />
              </div>
              <h3 className="text-lg font-semibold text-[#0F172A] dark:text-white">
                KiraPay — Consumer BNPL Storefront
              </h3>
              <p className="text-sm text-slate-600 dark:text-slate-400 leading-relaxed">
                E-commerce checkout offering 30-day PayLater bullets and 3x/6x installment plans. Live origination, amortization schedule generation, and FIFO repayment against <code className="font-mono text-xs">lending-engine-core</code>.
              </p>
            </div>
            <div className="text-xs font-semibold text-amber-700 dark:text-amber-400 inline-flex items-center gap-1.5">
              <span>Launch BNPL Checkout (/bnpl/)</span>
              <ArrowRight className="w-3.5 h-3.5 transition-transform group-hover:translate-x-0.5" />
            </div>
          </a>

          <a
            href="/vcc/"
            className="group p-6 rounded-2xl bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.08] dark:ring-white/[0.08] hover:ring-blue-500/50 transition-all flex flex-col justify-between gap-5"
          >
            <div className="space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-mono px-2.5 py-1 rounded-full bg-blue-50 dark:bg-blue-500/10 text-blue-700 dark:text-blue-300 font-semibold">
                  App 2 · apps/vcc-corporate
                </span>
                <ArrowUpRight className="w-4 h-4 text-slate-400 group-hover:text-blue-600 transition-colors" />
              </div>
              <h3 className="text-lg font-semibold text-[#0F172A] dark:text-white">
                VaultCard — Corporate Virtual Credit Cards
              </h3>
              <p className="text-sm text-slate-600 dark:text-slate-400 leading-relaxed">
                B2B treasury portal issuing revolving <code className="font-mono text-xs">STATEMENT_BASED</code> virtual cards with real-time two-phase Authorize &amp; Settle merchant drawdowns, instant freeze/unfreeze, and shared GL accounting.
              </p>
            </div>
            <div className="text-xs font-semibold text-[#2563EB] dark:text-blue-400 inline-flex items-center gap-1.5">
              <span>Launch Corporate VCC (/vcc/)</span>
              <ArrowRight className="w-3.5 h-3.5 transition-transform group-hover:translate-x-0.5" />
            </div>
          </a>
        </div>
      </section>

      {/* Direct Evaluation CTA */}
      <section className="max-w-6xl mx-auto px-6 py-16">
        <div className="rounded-lg bg-[#111827] dark:bg-[#141722] text-white p-8 sm:p-10 border border-slate-800 flex flex-col md:flex-row items-start md:items-center justify-between gap-6">
          <div className="max-w-xl space-y-2">
            <div className="inline-flex items-center gap-2 font-mono text-[11px] uppercase tracking-wider text-slate-400">
              <Terminal className="w-3.5 h-3.5 text-blue-400" />
              <span>Technical Evaluation</span>
            </div>
            <h2 className="text-xl sm:text-2xl font-semibold tracking-tight">
              Test the live Operations Console and OpenAPI endpoints directly.
            </h2>
            <p className="text-xs sm:text-sm text-slate-400 leading-relaxed">
              Sign in with role-based credentials (<code className="text-slate-200">ADMIN</code>,{' '}
              <code className="text-slate-200">OPS</code>,{' '}
              <code className="text-slate-200">RISK</code>,{' '}
              <code className="text-slate-200">AUDITOR</code>) to audit loan origination, FIFO
              waterfalls, EOD accruals, and balanced double-entry journals.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-3 shrink-0">
            <a
              href="/docs"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-2 px-4 py-2.5 rounded-md bg-white/10 hover:bg-white/15 border border-white/15 text-white text-xs font-semibold transition-colors"
            >
              <BookOpen className="w-3.5 h-3.5" />
              <span>Swagger UI (/docs)</span>
            </a>
            <button
              onClick={onLaunchConsole}
              className="inline-flex items-center gap-2 px-4 py-2.5 rounded-md bg-white text-[#111827] hover:bg-slate-100 text-xs font-semibold transition-colors"
            >
              <span>Open Demo Console</span>
              <ArrowRight className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </section>

      <footer className="max-w-6xl mx-auto px-6 py-7 border-t border-[#E5E7EB] dark:border-[#1E2230] flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-500">
        <span>LendingEngine · On-Premise Core Credit &amp; Ledger License</span>
        <div className="flex items-center gap-4 font-mono">
          <a href="/docs" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white">
            /docs
          </a>
          <a href="/docs/openapi.yaml" target="_blank" rel="noreferrer" className="hover:text-[#0F172A] dark:hover:text-white">
            openapi.yaml
          </a>
          <span className="hidden sm:inline">Go · PostgreSQL · RabbitMQ · React</span>
        </div>
      </footer>
    </div>
  );
};
