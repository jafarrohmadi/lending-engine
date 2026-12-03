import React, { useMemo, useState } from 'react';
import {
  AlertTriangle,
  ArrowDownRight,
  CheckCircle2,
  CreditCard,
  Flame,
  Lock,
  Play,
  RotateCcw,
  ShieldAlert,
  Sparkles,
  Unlock,
  X,
} from 'lucide-react';
import { CreditAccount } from '../types/lending';
import { getAccountTotals, previewWaterfall } from '../engine/sandboxEngine';
import { formatIDR } from '../utils/format';
import { StateMachineTrack, StatusBadge } from './StateMachineBadge';

interface AccountDetailModalProps {
  account: CreditAccount;
  onClose: () => void;
  onDisburse: (accountId: string) => void;
  onRecordPayment: (accountId: string, amount: number, reference: string) => void;
  onReversePayment: (accountId: string, paymentId: string) => void;
  onToggleFreeze: (accountId: string) => void;
  onEarlySettle: (accountId: string) => void;
  onWriteOff: (accountId: string) => void;
  onAuthorizeDrawdown: (accountId: string, merchant: string, amount: number) => void;
  onSettleDrawdown: (accountId: string, drawdownId: string) => void;
}

export const AccountDetailModal: React.FC<AccountDetailModalProps> = ({
  account,
  onClose,
  onDisburse,
  onRecordPayment,
  onReversePayment,
  onToggleFreeze,
  onEarlySettle,
  onWriteOff,
  onAuthorizeDrawdown,
  onSettleDrawdown,
}) => {
  const totals = useMemo(() => getAccountTotals(account), [account]);
  const [subTab, setSubTab] = useState<'schedule' | 'payments' | 'drawdowns'>('schedule');
  const [payAmount, setPayAmount] = useState<string>(
    String(Math.min(totals.totalOutstanding, Math.max(500_000, Math.round(totals.totalOutstanding / 2))))
  );
  const [payRef, setPayRef] = useState<string>('BCA-VA-MANUAL');
  const [showPayForm, setShowPayForm] = useState(false);

  const [merchant, setMerchant] = useState('Tokopedia Merchant');
  const [drawdownAmount, setDrawdownAmount] = useState('1500000');

  const parsedAmount = Math.max(0, Number(payAmount) || 0);
  const waterfall = useMemo(
    () => previewWaterfall(account, parsedAmount),
    [account, parsedAmount]
  );

  const ojkCapRatio =
    account.principalAmount > 0
      ? Math.min(100, Math.round((totals.nonPrincipalCost / account.principalAmount) * 100))
      : 0;

  const canPay =
    account.status === 'ACTIVE' ||
    account.status === 'OVERDUE' ||
    account.status === 'DEFAULT';

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/55 backdrop-blur-sm">
      <div className="w-full max-w-5xl max-h-[92vh] flex flex-col rounded-[22px] bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 shadow-fintech-lg overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between gap-4 bg-[#F8FAFC] dark:bg-slate-900/70">
          <div>
            <div className="flex items-center gap-2.5 flex-wrap">
              <span className="font-mono text-xs font-bold px-2 py-0.5 rounded-md bg-[#EFF6FF] dark:bg-[#1D4ED8]/20 text-[#1D4ED8] dark:text-blue-300">
                {account.accountNumber}
              </span>
              <StatusBadge status={account.status} />
              <span className="text-xs font-medium text-slate-500 dark:text-slate-400">
                {account.productName} · {account.structure} ({account.interestMethod})
              </span>
            </div>
            <h2 className="text-xl font-extrabold mt-1">{account.borrowerName}</h2>
          </div>

          <button
            onClick={onClose}
            className="w-9 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-500 hover:text-slate-900 dark:hover:text-white flex items-center justify-center transition-colors"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Scrollable Content */}
        <div className="flex-1 overflow-y-auto p-6 space-y-5">
          {/* State Machine Track */}
          <StateMachineTrack status={account.status} daysPastDue={account.daysPastDue} />

          {/* Summary KPI Row */}
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3.5">
            <div className="p-4 rounded-2xl bg-white dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800">
              <div className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
                Principal
              </div>
              <div className="text-lg font-extrabold font-mono tabular-nums mt-1">
                {formatIDR(account.principalAmount)}
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                {account.annualInterestRate}% p.a. · {account.tenorMonths}m
              </div>
            </div>

            <div className="p-4 rounded-2xl bg-white dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800">
              <div className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
                Total Outstanding
              </div>
              <div className="text-lg font-extrabold font-mono tabular-nums mt-1 text-[#1D4ED8] dark:text-indigo-400">
                {formatIDR(totals.totalOutstanding)}
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                Paid: {formatIDR(totals.totalPaid)}
              </div>
            </div>

            <div className="p-4 rounded-2xl bg-white dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800">
              <div className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
                Penalty Accrued
              </div>
              <div
                className={`text-lg font-extrabold font-mono tabular-nums mt-1 ${
                  totals.outstandingPenalty > 0
                    ? 'text-rose-600 dark:text-rose-400'
                    : 'text-slate-700 dark:text-slate-300'
                }`}
              >
                {formatIDR(totals.outstandingPenalty)}
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                Rate: {account.dailyPenaltyRate}% / day
              </div>
            </div>

            <div className="p-4 rounded-2xl bg-white dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800">
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
                  OJK 100% Cap
                </span>
                {account.ojkCapHit && (
                  <span className="text-[10px] font-bold px-1.5 py-0.5 rounded bg-rose-100 dark:bg-rose-500/20 text-rose-700 dark:text-rose-300">
                    CAPPED
                  </span>
                )}
              </div>
              <div className="text-lg font-extrabold font-mono tabular-nums mt-1">
                {ojkCapRatio}%
              </div>
              <div className="h-1.5 rounded-full bg-slate-100 dark:bg-slate-800 mt-1.5 overflow-hidden">
                <div
                  className={`h-full rounded-full transition-all ${
                    ojkCapRatio >= 90 ? 'bg-rose-500' : 'bg-[#0F2942] dark:bg-[#1D4ED8]'
                  }`}
                  style={{ width: `${ojkCapRatio}%` }}
                />
              </div>
            </div>
          </div>

          {/* Lifecycle Action Bar */}
          <div className="flex flex-wrap items-center gap-2.5 p-3.5 rounded-2xl bg-[#F8FAFC] dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800">
            {account.status === 'PENDING' && (
              <button
                onClick={() => onDisburse(account.id)}
                className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-[#0F2942] hover:bg-[#163A5F] dark:bg-[#1D4ED8] dark:hover:bg-[#2563EB] text-white text-xs font-bold shadow-brand-glow transition-all"
              >
                <Play className="w-3.5 h-3.5" />
                Disburse Loan (POST /disburse)
              </button>
            )}

            {canPay && (
              <button
                onClick={() => {
                  setPayAmount(String(Math.min(totals.totalOutstanding, Math.round(totals.totalOutstanding / 2) || totals.totalOutstanding)));
                  setShowPayForm((v) => !v);
                }}
                className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shadow-sm transition-all"
              >
                <ArrowDownRight className="w-3.5 h-3.5" />
                {showPayForm ? 'Hide Repayment Panel' : 'Record Repayment (Waterfall)'}
              </button>
            )}

            {canPay && totals.totalOutstanding > 0 && (
              <button
                onClick={() => onEarlySettle(account.id)}
                className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-[#1D4ED8] text-xs font-semibold transition-all"
              >
                <Sparkles className="w-3.5 h-3.5 text-[#1D4ED8]" />
                Early Settle ({formatIDR(totals.totalOutstanding)})
              </button>
            )}

            {(canPay || account.status === 'FROZEN') && (
              <button
                onClick={() => onToggleFreeze(account.id)}
                className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-sky-400 text-xs font-semibold transition-all"
              >
                {account.status === 'FROZEN' ? (
                  <>
                    <Unlock className="w-3.5 h-3.5 text-sky-500" />
                    Unfreeze Account
                  </>
                ) : (
                  <>
                    <Lock className="w-3.5 h-3.5 text-sky-500" />
                    Freeze Account
                  </>
                )}
              </button>
            )}

            {(account.status === 'OVERDUE' || account.status === 'DEFAULT') && (
              <button
                onClick={() => onWriteOff(account.id)}
                className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 text-rose-700 dark:text-rose-300 hover:bg-rose-100 text-xs font-semibold transition-all ml-auto"
              >
                <Flame className="w-3.5 h-3.5" />
                Write-Off
              </button>
            )}
          </div>

          {/* Interactive Payment Waterfall Drawer */}
          {showPayForm && canPay && (
            <div className="p-5 rounded-2xl border-2 border-[#1D4ED8]/30 bg-[#EFF6FF]/50 dark:bg-[#1D4ED8]/10 space-y-4">
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div>
                  <h3 className="text-sm font-extrabold text-[#1D4ED8] dark:text-blue-300">
                    Interactive Payment Waterfall Simulator
                  </h3>
                  <p className="text-xs text-slate-600 dark:text-slate-400">
                    Adjust amount to preview live FIFO allocation: Penalty → Fee → Interest → Principal
                  </p>
                </div>
                <div className="flex gap-1.5">
                  {[
                    { label: '25%', val: Math.round(totals.totalOutstanding * 0.25) },
                    { label: '50%', val: Math.round(totals.totalOutstanding * 0.5) },
                    { label: 'Full', val: totals.totalOutstanding },
                  ].map((preset) => (
                    <button
                      key={preset.label}
                      type="button"
                      onClick={() => setPayAmount(String(preset.val))}
                      className="px-2.5 py-1 rounded-lg text-[11px] font-bold bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-[#1D4ED8] transition-colors"
                    >
                      {preset.label}
                    </button>
                  ))}
                </div>
              </div>

              <div className="grid sm:grid-cols-3 gap-3">
                <div>
                  <label className="block text-[11px] font-semibold text-slate-600 dark:text-slate-300 mb-1">
                    Payment Amount (IDR)
                  </label>
                  <input
                    type="number"
                    value={payAmount}
                    onChange={(e) => setPayAmount(e.target.value)}
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono text-sm font-bold focus:outline-none focus:ring-2 focus:ring-[#1D4ED8]"
                  />
                </div>
                <div>
                  <label className="block text-[11px] font-semibold text-slate-600 dark:text-slate-300 mb-1">
                    Payment Reference
                  </label>
                  <input
                    type="text"
                    value={payRef}
                    onChange={(e) => setPayRef(e.target.value)}
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono text-sm focus:outline-none focus:ring-2 focus:ring-[#1D4ED8]"
                  />
                </div>
                <div className="flex items-end">
                  <button
                    disabled={parsedAmount <= 0}
                    onClick={() => {
                      onRecordPayment(account.id, parsedAmount, payRef);
                      setShowPayForm(false);
                    }}
                    className="w-full py-2.5 px-4 rounded-xl bg-[#0F2942] hover:bg-[#163A5F] dark:bg-[#1D4ED8] dark:hover:bg-[#2563EB] disabled:opacity-50 text-white text-xs font-bold shadow-brand-glow transition-all"
                  >
                    Post Repayment &amp; Ledger
                  </button>
                </div>
              </div>

              {/* Live Waterfall Allocation Bars */}
              <div className="grid grid-cols-2 sm:grid-cols-5 gap-2.5 pt-2">
                {[
                  { label: '1. Penalty', val: waterfall.penalty, color: 'text-rose-600 dark:text-rose-400', bar: 'bg-rose-500' },
                  { label: '2. Fee', val: waterfall.fee, color: 'text-amber-600 dark:text-amber-400', bar: 'bg-amber-500' },
                  { label: '3. Interest', val: waterfall.interest, color: 'text-[#1D4ED8] dark:text-indigo-400', bar: 'bg-[#0F2942] dark:bg-[#1D4ED8]' },
                  { label: '4. Principal', val: waterfall.principal, color: 'text-emerald-600 dark:text-emerald-400', bar: 'bg-emerald-500' },
                  { label: 'Overpay', val: waterfall.overpayment, color: 'text-sky-600 dark:text-sky-400', bar: 'bg-sky-500' },
                ].map((bucket) => {
                  const pct = parsedAmount > 0 ? Math.round((bucket.val / parsedAmount) * 100) : 0;
                  return (
                    <div
                      key={bucket.label}
                      className="p-2.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800"
                    >
                      <div className="flex items-center justify-between text-[10px] font-semibold text-slate-500">
                        <span>{bucket.label}</span>
                        <span className="font-mono">{pct}%</span>
                      </div>
                      <div className={`font-mono text-xs font-bold tabular-nums mt-1 ${bucket.color}`}>
                        {formatIDR(bucket.val)}
                      </div>
                      <div className="h-1.5 rounded-full bg-slate-100 dark:bg-slate-800 mt-1.5 overflow-hidden">
                        <div className={`h-full rounded-full ${bucket.bar}`} style={{ width: `${pct}%` }} />
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

          {/* Sub-tabs */}
          <div className="flex items-center gap-2 border-b border-slate-200 dark:border-slate-800 pb-2">
            {[
              { id: 'schedule', label: `Installment Schedule (${account.schedules.length})` },
              { id: 'payments', label: `Payments & Reversals (${account.payments.length})` },
              ...(account.structure === 'STATEMENT_BASED'
                ? [{ id: 'drawdowns', label: `VCC Drawdowns (${account.drawdowns.length})` }]
                : []),
            ].map((t) => (
              <button
                key={t.id}
                onClick={() => setSubTab(t.id as typeof subTab)}
                className={`px-3.5 py-1.5 rounded-xl text-xs font-bold transition-colors ${
                  subTab === t.id
                    ? 'bg-[#EFF6FF] dark:bg-[#1D4ED8]/20 text-[#1D4ED8] dark:text-blue-300'
                    : 'text-slate-500 hover:text-slate-900 dark:hover:text-white'
                }`}
              >
                {t.label}
              </button>
            ))}
          </div>

          {/* Schedule Table */}
          {subTab === 'schedule' && (
            <div className="overflow-x-auto rounded-2xl border border-slate-200/80 dark:border-slate-800">
              {account.schedules.length === 0 ? (
                <div className="p-8 text-center text-sm text-slate-500">
                  Account is <span className="font-mono font-bold">PENDING</span>. Click{' '}
                  <strong>Disburse Loan</strong> above to generate amortization schedules and post
                  the initial disbursement journal.
                </div>
              ) : (
                <table className="w-full text-left text-xs">
                  <thead className="bg-[#F8FAFC] dark:bg-slate-900/90 text-slate-500 uppercase text-[10px] tracking-wider border-b border-slate-200 dark:border-slate-800">
                    <tr>
                      <th className="px-4 py-3">#</th>
                      <th className="px-4 py-3">Due Date</th>
                      <th className="px-4 py-3 text-right">Principal</th>
                      <th className="px-4 py-3 text-right">Interest</th>
                      <th className="px-4 py-3 text-right">Fee</th>
                      <th className="px-4 py-3 text-right">Penalty</th>
                      <th className="px-4 py-3 text-right">Paid</th>
                      <th className="px-4 py-3 text-center">Status</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-200/70 dark:divide-slate-800 font-mono tabular-nums">
                    {account.schedules.map((s) => {
                      const totalRow =
                        s.principalDue + s.interestDue + s.feeDue + s.penaltyAccrued;
                      const paidRow =
                        s.principalPaid + s.interestPaid + s.feePaid + s.penaltyPaid;
                      return (
                        <tr
                          key={s.installmentNumber}
                          className="hover:bg-slate-50/70 dark:hover:bg-slate-800/40"
                        >
                          <td className="px-4 py-3 font-bold text-slate-500">
                            {s.installmentNumber}
                          </td>
                          <td className="px-4 py-3">{s.dueDate}</td>
                          <td className="px-4 py-3 text-right">{formatIDR(s.principalDue)}</td>
                          <td className="px-4 py-3 text-right">{formatIDR(s.interestDue)}</td>
                          <td className="px-4 py-3 text-right">{formatIDR(s.feeDue)}</td>
                          <td
                            className={`px-4 py-3 text-right ${
                              s.penaltyAccrued > 0 ? 'text-rose-600 dark:text-rose-400 font-bold' : 'text-slate-400'
                            }`}
                          >
                            {formatIDR(s.penaltyAccrued)}
                          </td>
                          <td className="px-4 py-3 text-right text-emerald-600 dark:text-emerald-400 font-semibold">
                            {formatIDR(paidRow)}
                            <span className="text-[10px] text-slate-400 ml-1">
                              /{Math.round((paidRow / Math.max(1, totalRow)) * 100)}%
                            </span>
                          </td>
                          <td className="px-4 py-3 text-center font-sans">
                            <span
                              className={`inline-flex px-2 py-0.5 rounded-full text-[10px] font-bold ${
                                s.status === 'PAID'
                                  ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                                  : s.status === 'OVERDUE'
                                    ? 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-300'
                                    : s.status === 'PARTIAL'
                                      ? 'bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300'
                                      : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400'
                              }`}
                            >
                              {s.status}
                            </span>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              )}
            </div>
          )}

          {/* Payments & Reversal Tab */}
          {subTab === 'payments' && (
            <div className="space-y-2.5">
              {account.payments.length === 0 ? (
                <div className="p-8 text-center text-sm text-slate-500 rounded-2xl border border-slate-200 dark:border-slate-800">
                  No repayments recorded yet.
                </div>
              ) : (
                account.payments.map((p) => (
                  <div
                    key={p.id}
                    className={`p-4 rounded-2xl border flex flex-col sm:flex-row sm:items-center justify-between gap-3 ${
                      p.reversed
                        ? 'bg-rose-50/50 dark:bg-rose-950/20 border-rose-200 dark:border-rose-900/50 opacity-75'
                        : 'bg-white dark:bg-slate-900/60 border-slate-200/80 dark:border-slate-800'
                    }`}
                  >
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="font-mono text-xs font-bold text-[#1D4ED8] dark:text-blue-300">
                          {p.id}
                        </span>
                        <span className="font-mono text-xs text-slate-400">{p.paidAt}</span>
                        <span className="text-xs text-slate-500">· Ref: {p.reference}</span>
                        {p.reversed && (
                          <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-rose-100 dark:bg-rose-500/20 text-rose-700 dark:text-rose-300">
                            REVERSED
                          </span>
                        )}
                      </div>
                      <div className="mt-1.5 flex flex-wrap gap-3 text-[11px] font-mono text-slate-600 dark:text-slate-400">
                        <span>Penalty: {formatIDR(p.allocation.penalty)}</span>
                        <span>Fee: {formatIDR(p.allocation.fee)}</span>
                        <span>Interest: {formatIDR(p.allocation.interest)}</span>
                        <span>Principal: {formatIDR(p.allocation.principal)}</span>
                      </div>
                    </div>

                    <div className="flex items-center gap-3">
                      <span className="font-mono text-base font-extrabold tabular-nums">
                        {formatIDR(p.amount)}
                      </span>
                      {!p.reversed && (
                        <button
                          onClick={() => onReversePayment(account.id, p.id)}
                          className="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl border border-rose-200 dark:border-rose-500/30 bg-rose-50 dark:bg-rose-500/10 text-rose-700 dark:text-rose-300 hover:bg-rose-100 text-xs font-bold transition-colors"
                        >
                          <RotateCcw className="w-3 h-3" />
                          Reverse
                        </button>
                      )}
                    </div>
                  </div>
                ))
              )}
            </div>
          )}

          {/* VCC Drawdowns Tab */}
          {subTab === 'drawdowns' && (
            <div className="space-y-4">
              {account.status !== 'FROZEN' && account.status !== 'CLOSED' && (
                <div className="p-4 rounded-2xl bg-[#F8FAFC] dark:bg-slate-900/70 border border-slate-200 dark:border-slate-800 grid sm:grid-cols-3 gap-3">
                  <div>
                    <label className="block text-[11px] font-semibold text-slate-500 mb-1">
                      Merchant Name
                    </label>
                    <input
                      value={merchant}
                      onChange={(e) => setMerchant(e.target.value)}
                      className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs"
                    />
                  </div>
                  <div>
                    <label className="block text-[11px] font-semibold text-slate-500 mb-1">
                      Auth Amount (IDR)
                    </label>
                    <input
                      type="number"
                      value={drawdownAmount}
                      onChange={(e) => setDrawdownAmount(e.target.value)}
                      className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono text-xs"
                    />
                  </div>
                  <div className="flex items-end">
                    <button
                      onClick={() =>
                        onAuthorizeDrawdown(
                          account.id,
                          merchant || 'Merchant Checkout',
                          Math.max(100_000, Number(drawdownAmount) || 0)
                        )
                      }
                      className="w-full py-2 px-3 rounded-xl bg-[#0F2942] hover:bg-[#163A5F] dark:bg-[#1D4ED8] dark:hover:bg-[#2563EB] text-white text-xs font-bold flex items-center justify-center gap-1.5"
                    >
                      <CreditCard className="w-3.5 h-3.5" />
                      Authorize Card Swipe
                    </button>
                  </div>
                </div>
              )}

              <div className="space-y-2.5">
                {account.drawdowns.map((d) => (
                  <div
                    key={d.id}
                    className="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900/60 flex items-center justify-between gap-3"
                  >
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="font-mono text-xs font-bold text-[#1D4ED8]">
                          {d.id}
                        </span>
                        <span className="font-semibold text-sm">{d.merchant}</span>
                        <span
                          className={`px-2 py-0.5 rounded-full text-[10px] font-bold ${
                            d.status === 'SETTLED'
                              ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                              : 'bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300'
                          }`}
                        >
                          {d.status}
                        </span>
                      </div>
                      <div className="text-[11px] font-mono text-slate-400 mt-0.5">
                        Authorized on {d.createdAt}
                      </div>
                    </div>

                    <div className="flex items-center gap-3">
                      <span className="font-mono font-bold tabular-nums">
                        {formatIDR(d.amount)}
                      </span>
                      {d.status === 'AUTHORIZED' && (
                        <button
                          onClick={() => onSettleDrawdown(account.id, d.id)}
                          className="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold"
                        >
                          <CheckCircle2 className="w-3.5 h-3.5" />
                          Settle (Capture)
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {account.status === 'FROZEN' && (
            <div className="p-3.5 rounded-xl bg-sky-50 dark:bg-sky-500/10 border border-sky-200 dark:border-sky-500/30 text-xs text-sky-800 dark:text-sky-300 flex items-center gap-2">
              <ShieldAlert className="w-4 h-4 shrink-0" />
              Account is currently FROZEN — EOD penalty accruals and VCC drawdowns are halted.
            </div>
          )}
          {account.ojkCapHit && (
            <div className="p-3.5 rounded-xl bg-amber-50 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/30 text-xs text-amber-800 dark:text-amber-300 flex items-center gap-2">
              <AlertTriangle className="w-4 h-4 shrink-0" />
              OJK 100% Cap reached: total interest + fees + penalties will not exceed 100% of original principal.
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
