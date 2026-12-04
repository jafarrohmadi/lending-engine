import React, { useMemo, useState } from 'react';
import { ArrowLeft, Check, Copy } from 'lucide-react';
import {
  AccountTransaction,
  AuthUser,
  BillingStatement,
  CreditAccount,
  JournalEntry,
} from '../types/lending';
import { getAccountTotals, previewWaterfall } from '../engine/sandboxEngine';
import { formatIDR } from '../utils/format';
import { StateMachineTrack, StatusBadge } from './StateMachineBadge';

interface LoanDetailPageProps {
  account: CreditAccount;
  userRole?: AuthUser['role'];
  transactions: AccountTransaction[];
  statements: BillingStatement[];
  journals: JournalEntry[];
  onBack: () => void;
  onDisburse: (accountId: string) => void;
  onRecordPayment: (accountId: string, amount: number, reference: string) => void;
  onReversePayment: (accountId: string, paymentId: string) => void;
  onToggleFreeze: (accountId: string) => void;
  onEarlySettle: (accountId: string) => void;
  onRestructure: (accountId: string, newTenorMonths: number, newAnnualRate: number) => void;
  onWriteOff: (accountId: string) => void;
  onAuthorizeDrawdown: (accountId: string, merchant: string, amount: number) => void;
  onSettleDrawdown: (accountId: string, drawdownId: string) => void;
}

type LoanSubTab = 'overview' | 'schedule' | 'payments' | 'transactions' | 'statements' | 'drawdowns_gl';

export const LoanDetailPage: React.FC<LoanDetailPageProps> = ({
  account,
  userRole,
  transactions,
  statements,
  journals,
  onBack,
  onDisburse,
  onRecordPayment,
  onReversePayment,
  onToggleFreeze,
  onEarlySettle,
  onRestructure,
  onWriteOff,
  onAuthorizeDrawdown,
  onSettleDrawdown,
}) => {
  const [subTab, setSubTab] = useState<LoanSubTab>('overview');
  const [copied, setCopied] = useState(false);
  const [showRestructure, setShowRestructure] = useState(false);
  const [restructureTenor, setRestructureTenor] = useState(String(Math.max(3, account.tenorMonths + 3)));
  const [restructureRate, setRestructureRate] = useState(String(Math.max(6, account.annualInterestRate - 4)));

  const totals = useMemo(() => getAccountTotals(account), [account]);
  const [payAmount, setPayAmount] = useState(() =>
    String(Math.min(totals.totalOutstanding || 1_000_000, 2_500_000))
  );
  const [payRef, setPayRef] = useState('VA-BCA-9821');
  const [merchant, setMerchant] = useState('AWS Cloud Singapore');
  const [drawAmount, setDrawAmount] = useState('1500000');

  const waterfallPreview = useMemo(
    () => previewWaterfall(account, Number(payAmount) || 0),
    [account, payAmount]
  );

  const accountTxns = useMemo(
    () => transactions.filter((t) => t.accountId === account.id),
    [transactions, account.id]
  );
  const accountStatements = useMemo(
    () => statements.filter((s) => s.accountId === account.id),
    [statements, account.id]
  );
  const accountJournals = useMemo(
    () => journals.filter((j) => j.accountId === account.id),
    [journals, account.id]
  );

  const totalCostRatio =
    account.principalAmount > 0
      ? Math.min(
          100,
          Math.round((totals.nonPrincipalCost / account.principalAmount) * 100)
        )
      : 0;

  const copyAccountNumber = () => {
    navigator.clipboard?.writeText(account.accountNumber);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  const canTransact =
    account.status === 'ACTIVE' || account.status === 'OVERDUE' || account.status === 'DEFAULT';

  return (
    <div className="space-y-5">
      {/* Back + Header */}
      <div className="space-y-3">
        <button
          onClick={onBack}
          className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-500 hover:text-[#111827] dark:hover:text-white transition-colors"
        >
          <ArrowLeft className="w-3.5 h-3.5" />
          Back to Credit Accounts
        </button>

        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
          <div>
            <div className="flex flex-wrap items-center gap-2.5">
              <h1 className="text-xl font-semibold text-[#111827] dark:text-white">
                {account.borrowerName}
              </h1>
              <StatusBadge status={account.status} />
              <button
                onClick={copyAccountNumber}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-100 dark:bg-[#181C27] text-xs font-mono text-slate-600 dark:text-slate-300 hover:text-[#111827]"
                title="Copy account number"
              >
                {account.accountNumber}
                {copied ? (
                  <Check className="w-3 h-3 text-emerald-600" />
                ) : (
                  <Copy className="w-3 h-3 text-slate-400" />
                )}
              </button>
            </div>
            <p className="text-xs text-slate-500 mt-1">
              {account.productName} · {account.structure} · {account.annualInterestRate}% p.a. (
              {account.interestMethod}) · {account.borrowerEmail}
            </p>
          </div>

          {/* State-Aware Action Bar (Mambu / LoanPro Pattern) */}
          <div className="flex flex-wrap items-center gap-2">
            {account.status === 'PENDING' && (!userRole || userRole === 'ADMIN' || userRole === 'OPS') && (
              <button
                onClick={() => onDisburse(account.id)}
                className="h-8 px-3.5 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white text-xs font-medium"
              >
                Disburse Loan
              </button>
            )}
            {canTransact && (
              <>
                {(!userRole || userRole === 'ADMIN' || userRole === 'OPS') && (
                  <button
                    onClick={() => setSubTab('payments')}
                    className="h-8 px-3.5 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white text-xs font-medium"
                  >
                    Record Payment
                  </button>
                )}
                {(!userRole || userRole === 'ADMIN' || userRole === 'OPS' || userRole === 'RISK') && (
                  <button
                    onClick={() => onToggleFreeze(account.id)}
                    className="h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#11131A] text-xs font-medium text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-[#181C27]"
                  >
                    Freeze
                  </button>
                )}
                {(!userRole || userRole === 'ADMIN' || userRole === 'OPS') && (
                  <button
                    onClick={() => onEarlySettle(account.id)}
                    className="h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#11131A] text-xs font-medium text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-[#181C27]"
                  >
                    Early Settle
                  </button>
                )}
                {(!userRole || userRole === 'ADMIN' || userRole === 'OPS' || userRole === 'RISK') && (
                  <button
                    onClick={() => setShowRestructure((v) => !v)}
                    className="h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#11131A] text-xs font-medium text-[#2563EB] dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-950/30"
                  >
                    Restructure
                  </button>
                )}
                {(!userRole || userRole === 'ADMIN' || userRole === 'RISK') && (
                  <button
                    onClick={() => onWriteOff(account.id)}
                    className="h-8 px-3 rounded-md border border-rose-200 dark:border-rose-500/30 bg-white dark:bg-[#11131A] text-xs font-medium text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                  >
                    Write-Off
                  </button>
                )}
              </>
            )}
            {account.status === 'FROZEN' && (!userRole || userRole === 'ADMIN' || userRole === 'OPS' || userRole === 'RISK') && (
              <button
                onClick={() => onToggleFreeze(account.id)}
                className="h-8 px-3.5 rounded-md bg-[#111827] dark:bg-white dark:text-[#111827] text-white text-xs font-medium"
              >
                Unfreeze Account
              </button>
            )}
            {userRole === 'AUDITOR' && (
              <span className="h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] text-[11px] font-mono text-slate-500 inline-flex items-center">
                AUDITOR · Read-Only
              </span>
            )}
          </div>
        </div>
      </div>

      {/* Inline Restructure Panel */}
      {showRestructure && canTransact && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            onRestructure(
              account.id,
              Math.max(1, Number(restructureTenor) || account.tenorMonths),
              Math.max(0, Number(restructureRate) || account.annualInterestRate)
            );
            setShowRestructure(false);
          }}
          className="rounded-lg bg-blue-50/60 dark:bg-blue-950/20 border border-blue-200 dark:border-blue-500/30 p-4 flex flex-wrap items-end gap-3 text-xs"
        >
          <div className="min-w-[180px] flex-1">
            <div className="font-semibold text-[#0F172A] dark:text-white">
              Restructure Remaining Principal ({formatIDR(totals.outstandingPrincipal)})
            </div>
            <div className="text-[11px] text-slate-500">
              Re-amortizes unpaid balance into new tenor &amp; interest rate (`POST /restructure`).
            </div>
          </div>
          <div className="w-28">
            <label className="block text-[10px] font-medium text-slate-500 mb-1">New Tenor (mo)</label>
            <input
              type="number"
              min={1}
              max={60}
              value={restructureTenor}
              onChange={(e) => setRestructureTenor(e.target.value)}
              className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#11131A] font-mono"
            />
          </div>
          <div className="w-28">
            <label className="block text-[10px] font-medium text-slate-500 mb-1">New Rate (% p.a.)</label>
            <input
              type="number"
              step="0.5"
              min={0}
              max={48}
              value={restructureRate}
              onChange={(e) => setRestructureRate(e.target.value)}
              className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-white dark:bg-[#11131A] font-mono"
            />
          </div>
          <button
            type="submit"
            className="h-8 px-3.5 rounded-md bg-[#111827] dark:bg-white dark:text-[#111827] text-white font-medium"
          >
            Apply Restructure
          </button>
          <button
            type="button"
            onClick={() => setShowRestructure(false)}
            className="h-8 px-2.5 text-slate-500 hover:text-slate-800"
          >
            Cancel
          </button>
        </form>
      )}

      {/* 4-Column Hairline Account KPI Strip */}
      <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] grid grid-cols-2 lg:grid-cols-4 divide-y lg:divide-y-0 lg:divide-x divide-[#E5E7EB] dark:divide-[#1E2230]">
        <div className="p-4">
          <div className="text-[11px] uppercase tracking-wider text-slate-500 font-medium">
            Principal
          </div>
          <div className="font-mono text-lg font-semibold tabular-nums mt-1 text-[#0F172A] dark:text-white">
            {formatIDR(account.principalAmount)}
          </div>
        </div>
        <div className="p-4">
          <div className="text-[11px] uppercase tracking-wider text-slate-500 font-medium">
            Total Outstanding
          </div>
          <div className="font-mono text-lg font-semibold tabular-nums mt-1 text-[#0F172A] dark:text-white">
            {account.status === 'PENDING' ? '—' : formatIDR(totals.totalOutstanding)}
          </div>
        </div>
        <div className="p-4">
          <div className="text-[11px] uppercase tracking-wider text-slate-500 font-medium">
            Total Paid
          </div>
          <div className="font-mono text-lg font-semibold tabular-nums mt-1 text-emerald-700 dark:text-emerald-400">
            {formatIDR(totals.totalPaid)}
          </div>
        </div>
        <div className="p-4">
          <div className="text-[11px] uppercase tracking-wider text-slate-500 font-medium">
            DPD / Penalty
          </div>
          <div
            className={`font-mono text-lg font-semibold tabular-nums mt-1 ${
              account.daysPastDue > 0
                ? 'text-rose-600 dark:text-rose-400'
                : 'text-[#0F172A] dark:text-white'
            }`}
          >
            {account.daysPastDue}d{' '}
            <span className="text-xs font-normal text-slate-500">
              ({formatIDR(totals.outstandingPenalty)})
            </span>
          </div>
        </div>
      </div>

      {/* Horizontal Sub-Tabs (Stripe / Modern Treasury Underline Pattern) */}
      <div className="border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center gap-6 overflow-x-auto">
        {(
          [
            ['overview', 'Overview'],
            ['schedule', `Schedule (${account.schedules.length})`],
            ['payments', `Payments (${account.payments.length})`],
            ['transactions', `Transactions (${accountTxns.length})`],
            ['statements', `Statements (${accountStatements.length})`],
            ['drawdowns_gl', `Drawdowns & GL (${accountJournals.length})`],
          ] as Array<[LoanSubTab, string]>
        ).map(([id, label]) => {
          const active = subTab === id;
          return (
            <button
              key={id}
              onClick={() => setSubTab(id)}
              className={`pb-2.5 text-xs font-medium whitespace-nowrap border-b-2 transition-colors ${
                active
                  ? 'border-[#2563EB] text-[#111827] dark:text-white font-semibold'
                  : 'border-transparent text-slate-500 hover:text-[#111827] dark:hover:text-slate-200'
              }`}
            >
              {label}
            </button>
          );
        })}
      </div>

      {/* ==================== TAB 1: OVERVIEW ==================== */}
      {subTab === 'overview' && (
        <div className="grid lg:grid-cols-12 gap-5">
          <div className="lg:col-span-7 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-4">
            <h2 className="text-sm font-semibold">Lifecycle State Machine</h2>
            <StateMachineTrack status={account.status} daysPastDue={account.daysPastDue} />

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-3 border-t border-slate-100 dark:border-[#1E2230] text-xs font-mono tabular-nums">
              <div>
                <div className="font-sans text-[11px] text-slate-500">Principal Due</div>
                <div className="font-semibold mt-0.5">{formatIDR(totals.outstandingPrincipal)}</div>
              </div>
              <div>
                <div className="font-sans text-[11px] text-slate-500">Interest Due</div>
                <div className="font-semibold mt-0.5">{formatIDR(totals.outstandingInterest)}</div>
              </div>
              <div>
                <div className="font-sans text-[11px] text-slate-500">Fee Due</div>
                <div className="font-semibold mt-0.5">{formatIDR(totals.outstandingFee)}</div>
              </div>
              <div>
                <div className="font-sans text-[11px] text-slate-500">Penalty Due</div>
                <div className="font-semibold mt-0.5 text-rose-600 dark:text-rose-400">
                  {formatIDR(totals.outstandingPenalty)}
                </div>
              </div>
            </div>
          </div>

          <div className="lg:col-span-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3 text-xs">
            <h2 className="text-sm font-semibold">OJK 100% Total-Cost Cap Monitor</h2>
            <p className="text-slate-500">
              Total accumulated interest, fees, and penalties are capped at 100% of original principal.
            </p>
            <div className="pt-1">
              <div className="flex justify-between font-mono mb-1.5">
                <span className="text-slate-500">Cost / Principal Ratio</span>
                <span className="font-semibold">{totalCostRatio}% / 100%</span>
              </div>
              <div className="h-2 rounded-full bg-slate-100 dark:bg-[#1E2230] overflow-hidden">
                <div
                  className={`h-full rounded-full ${
                    account.ojkCapHit ? 'bg-amber-500' : 'bg-[#2563EB]'
                  }`}
                  style={{ width: `${totalCostRatio}%` }}
                />
              </div>
            </div>
          </div>
        </div>
      )}

      {/* ==================== TAB 2: SCHEDULE ==================== */}
      {subTab === 'schedule' && (
        <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs font-mono tabular-nums">
              <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-[10px] text-slate-500 uppercase border-b border-[#E5E7EB] dark:border-[#1E2230]">
                <tr>
                  <th className="px-4 py-2.5">#</th>
                  <th className="px-4 py-2.5">Due Date</th>
                  <th className="px-4 py-2.5 text-right">Principal</th>
                  <th className="px-4 py-2.5 text-right">Interest</th>
                  <th className="px-4 py-2.5 text-right">Fee</th>
                  <th className="px-4 py-2.5 text-right">Penalty</th>
                  <th className="px-4 py-2.5 text-right">Paid</th>
                  <th className="px-4 py-2.5 text-right font-sans">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                {account.schedules.map((s) => (
                  <tr key={s.installmentNumber}>
                    <td className="px-4 py-2.5 text-slate-500">{s.installmentNumber}</td>
                    <td className="px-4 py-2.5">{s.dueDate}</td>
                    <td className="px-4 py-2.5 text-right">{formatIDR(s.principalDue)}</td>
                    <td className="px-4 py-2.5 text-right">{formatIDR(s.interestDue)}</td>
                    <td className="px-4 py-2.5 text-right">{formatIDR(s.feeDue)}</td>
                    <td className="px-4 py-2.5 text-right text-rose-600 dark:text-rose-400">
                      {s.penaltyAccrued > 0 ? formatIDR(s.penaltyAccrued) : '—'}
                    </td>
                    <td className="px-4 py-2.5 text-right text-emerald-700 dark:text-emerald-400">
                      {formatIDR(s.principalPaid + s.interestPaid + s.feePaid + s.penaltyPaid)}
                    </td>
                    <td className="px-4 py-2.5 text-right font-sans">
                      <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-slate-100 dark:bg-[#181C27] text-slate-700 dark:text-slate-300">
                        {s.status}
                      </span>
                    </td>
                  </tr>
                ))}
                {account.schedules.length === 0 && (
                  <tr>
                    <td colSpan={8} className="px-4 py-8 text-center font-sans text-slate-400">
                      Disburse this loan to generate the amortization schedule.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* ==================== TAB 3: PAYMENTS & LIVE WATERFALL ==================== */}
      {subTab === 'payments' && (
        <div className="grid lg:grid-cols-12 gap-5">
          {canTransact && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const amt = Number(payAmount);
                if (amt <= 0) return;
                onRecordPayment(account.id, amt, payRef.trim() || 'VA-REF');
              }}
              className="lg:col-span-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3.5 text-xs h-fit"
            >
              <h2 className="text-sm font-semibold">Record Repayment (Live FIFO Preview)</h2>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-[11px] text-slate-500 mb-1">Amount (IDR)</label>
                  <input
                    type="number"
                    required
                    value={payAmount}
                    onChange={(e) => setPayAmount(e.target.value)}
                    className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                  />
                </div>
                <div>
                  <label className="block text-[11px] text-slate-500 mb-1">Reference</label>
                  <input
                    value={payRef}
                    onChange={(e) => setPayRef(e.target.value)}
                    className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                  />
                </div>
              </div>

              <div className="p-3 rounded-md bg-[#F7F8FA] dark:bg-[#151822] border border-[#E5E7EB] dark:border-[#1E2230] space-y-1.5 font-mono text-[11px]">
                <div className="flex justify-between">
                  <span className="text-rose-600">1. Penalty</span>
                  <span>{formatIDR(waterfallPreview.penalty)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-amber-600">2. Fee</span>
                  <span>{formatIDR(waterfallPreview.fee)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-[#2563EB]">3. Interest</span>
                  <span>{formatIDR(waterfallPreview.interest)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-emerald-600">4. Principal</span>
                  <span>{formatIDR(waterfallPreview.principal)}</span>
                </div>
              </div>

              <button
                type="submit"
                className="w-full h-8 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
              >
                Post Repayment
              </button>
            </form>
          )}

          <div
            className={`${
              canTransact ? 'lg:col-span-7' : 'lg:col-span-12'
            } rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden h-fit`}
          >
            <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230]">
              <h2 className="text-sm font-semibold">Payment History ({account.payments.length})</h2>
            </div>
            <table className="w-full text-left text-xs font-mono tabular-nums">
              <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-[10px] text-slate-500 uppercase border-b border-[#E5E7EB] dark:border-[#1E2230]">
                <tr>
                  <th className="px-4 py-2">Date / Ref</th>
                  <th className="px-4 py-2 text-right">Amount</th>
                  <th className="px-4 py-2 text-right font-sans">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                {account.payments.map((p) => (
                  <tr key={p.id}>
                    <td className="px-4 py-2.5">
                      <div>{p.paidAt}</div>
                      <div className="text-[10px] text-slate-400">{p.reference}</div>
                    </td>
                    <td className="px-4 py-2.5 text-right font-semibold">{formatIDR(p.amount)}</td>
                    <td className="px-4 py-2.5 text-right font-sans">
                      {p.reversed ? (
                        <span className="text-[10px] text-slate-400 font-semibold">REVERSED</span>
                      ) : (
                        <button
                          onClick={() => onReversePayment(account.id, p.id)}
                          className="px-2 py-1 rounded border border-[#E5E7EB] dark:border-[#1E2230] text-[11px] text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                        >
                          Reverse
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
                {account.payments.length === 0 && (
                  <tr>
                    <td colSpan={3} className="px-4 py-8 text-center font-sans text-slate-400">
                      No payments posted on this account yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* ==================== TAB 4: TRANSACTIONS ==================== */}
      {subTab === 'transactions' && (
        <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
          <table className="w-full text-left text-xs">
            <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-[10px] text-slate-500 uppercase border-b border-[#E5E7EB] dark:border-[#1E2230]">
              <tr>
                <th className="px-4 py-2.5">Date</th>
                <th className="px-4 py-2.5">Type</th>
                <th className="px-4 py-2.5">Description</th>
                <th className="px-4 py-2.5 text-right">Amount</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
              {accountTxns.map((t) => (
                <tr key={t.id}>
                  <td className="px-4 py-2.5 font-mono">{t.createdAt}</td>
                  <td className="px-4 py-2.5 font-mono text-[11px]">{t.type}</td>
                  <td className="px-4 py-2.5 text-slate-600 dark:text-slate-400">{t.description}</td>
                  <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                    {formatIDR(t.amount)}
                  </td>
                </tr>
              ))}
              {accountTxns.length === 0 && (
                <tr>
                  <td colSpan={4} className="px-4 py-8 text-center text-slate-400">
                    No transactions recorded yet.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* ==================== TAB 5: STATEMENTS ==================== */}
      {subTab === 'statements' && (
        <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
          <table className="w-full text-left text-xs font-mono tabular-nums">
            <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-[10px] text-slate-500 uppercase border-b border-[#E5E7EB] dark:border-[#1E2230]">
              <tr>
                <th className="px-4 py-2.5">Statement</th>
                <th className="px-4 py-2.5">Cycle</th>
                <th className="px-4 py-2.5">Due Date</th>
                <th className="px-4 py-2.5 text-right">Balance</th>
                <th className="px-4 py-2.5 text-right">Min. Payment</th>
                <th className="px-4 py-2.5 text-right font-sans">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
              {accountStatements.map((s) => (
                <tr key={s.id}>
                  <td className="px-4 py-2.5 font-semibold">{s.id}</td>
                  <td className="px-4 py-2.5 text-slate-500">
                    {s.cycleStart} → {s.cycleEnd}
                  </td>
                  <td className="px-4 py-2.5">{s.dueDate}</td>
                  <td className="px-4 py-2.5 text-right font-semibold">
                    {formatIDR(s.statementBalance)}
                  </td>
                  <td className="px-4 py-2.5 text-right">{formatIDR(s.minimumPayment)}</td>
                  <td className="px-4 py-2.5 text-right font-sans">{s.status}</td>
                </tr>
              ))}
              {accountStatements.length === 0 && (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center font-sans text-slate-400">
                    No billing statements generated yet.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* ==================== TAB 6: DRAWDOWNS & GL ==================== */}
      {subTab === 'drawdowns_gl' && (
        <div className="space-y-5">
          {account.structure === 'STATEMENT_BASED' && canTransact && (
            <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-4 text-xs">
              <h2 className="text-sm font-semibold">Revolving VCC Drawdowns (Auth &amp; Settle)</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  onAuthorizeDrawdown(account.id, merchant.trim() || 'Merchant', Number(drawAmount) || 0);
                }}
                className="flex flex-wrap gap-2"
              >
                <input
                  value={merchant}
                  onChange={(e) => setMerchant(e.target.value)}
                  placeholder="Merchant name"
                  className="flex-1 min-w-[180px] h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822]"
                />
                <input
                  type="number"
                  value={drawAmount}
                  onChange={(e) => setDrawAmount(e.target.value)}
                  className="w-36 h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                />
                <button
                  type="submit"
                  className="h-8 px-3 rounded-md bg-[#111827] dark:bg-white dark:text-[#111827] text-white font-medium"
                >
                  Authorize Drawdown
                </button>
              </form>
              {account.drawdowns.length > 0 && (
                <div className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                  {account.drawdowns.map((d) => (
                    <div key={d.id} className="py-2 flex items-center justify-between">
                      <div>
                        <span className="font-medium">{d.merchant}</span>
                        <span className="ml-2 font-mono text-[10px] text-slate-400">{d.id}</span>
                      </div>
                      <div className="flex items-center gap-3">
                        <span className="font-mono font-semibold">{formatIDR(d.amount)}</span>
                        {d.status === 'AUTHORIZED' ? (
                          <button
                            onClick={() => onSettleDrawdown(account.id, d.id)}
                            className="px-2 py-1 rounded bg-[#2563EB] text-white text-[11px] font-medium"
                          >
                            Settle
                          </button>
                        ) : (
                          <span className="text-[10px] font-semibold text-emerald-600">SETTLED</span>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
            <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230]">
              <h2 className="text-sm font-semibold">
                Account Double-Entry GL Journals ({accountJournals.length})
              </h2>
            </div>
            <div className="divide-y divide-[#E5E7EB] dark:divide-[#1E2230]">
              {accountJournals.map((j) => (
                <div key={j.id} className="p-4 space-y-1.5 text-xs">
                  <div className="flex justify-between font-mono text-[11px]">
                    <span className="font-semibold">
                      {j.id} · {j.eventType}
                    </span>
                    <span className="text-slate-400">{j.businessDate}</span>
                  </div>
                  {j.lines.map((l, idx) => (
                    <div key={idx} className="flex justify-between font-mono text-[11px]">
                      <span className="text-slate-600 dark:text-slate-400">{l.glAccount}</span>
                      <span>
                        {l.debit > 0 ? `DR ${formatIDR(l.debit)}` : `CR ${formatIDR(l.credit)}`}
                      </span>
                    </div>
                  ))}
                </div>
              ))}
              {accountJournals.length === 0 && (
                <div className="px-4 py-8 text-center text-xs text-slate-400">
                  No journal entries posted for this account yet.
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
