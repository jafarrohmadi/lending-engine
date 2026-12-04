import React, { useMemo, useState } from 'react';
import { Calculator, Play } from 'lucide-react';
import { generateSchedules } from '../engine/sandboxEngine';
import { InterestMethod, RepaymentStructure } from '../types/lending';
import { formatIDR } from '../utils/format';
import { applyRate } from '../utils/money';

interface SimulatorViewProps {
  businessDate: string;
  onSimulateLog?: (
    path: '/public/v1/calculate' | '/public/v1/simulate-extra-payment' | '/public/v1/compare-tenors',
    payload: Record<string, unknown>,
    resultSummary: Record<string, unknown>
  ) => void;
}

type SimulatorMode = 'calculate' | 'extra_payment' | 'compare_tenors';

export const SimulatorView: React.FC<SimulatorViewProps> = ({
  businessDate,
  onSimulateLog,
}) => {
  const [mode, setMode] = useState<SimulatorMode>('calculate');
  const [principal, setPrincipal] = useState(15_000_000);
  const [annualRate, setAnnualRate] = useState(24);
  const [adminFeeRate, setAdminFeeRate] = useState(2);
  const [tenorMonths, setTenorMonths] = useState(6);
  const [extraMonthly, setExtraMonthly] = useState(500_000);
  const [structure, setStructure] = useState<RepaymentStructure>('INSTALLMENT');
  const [interestMethod, setInterestMethod] = useState<InterestMethod>('DECLINING');

  const schedules = useMemo(
    () =>
      generateSchedules({
        principal,
        annualInterestRate: annualRate,
        adminFeeRate,
        tenorMonths,
        structure,
        interestMethod,
        startDate: businessDate,
      }),
    [principal, annualRate, adminFeeRate, tenorMonths, structure, interestMethod, businessDate]
  );

  const summary = useMemo(() => {
    const totalInterest = schedules.reduce((s, r) => s + r.interestDue, 0);
    const totalFee = schedules.reduce((s, r) => s + r.feeDue, 0);
    const totalRepayable = principal + totalInterest + totalFee;
    const firstInstallment =
      schedules.length > 0
        ? schedules[0].principalDue + schedules[0].interestDue + schedules[0].feeDue
        : 0;
    return { totalInterest, totalFee, totalRepayable, firstInstallment };
  }, [schedules, principal]);

  // Extra payment simulation (declining monthly amortization with extra principal)
  const extraPaymentSim = useMemo(() => {
    const basePayment =
      schedules.length > 0
        ? schedules[0].principalDue + schedules[0].interestDue
        : 0;
    let remaining = Math.round(principal);
    let months = 0;
    let totalInterestPaid = 0;
    while (remaining > 0 && months < 120) {
      months += 1;
      const interest = applyRate(remaining, annualRate, 12);
      totalInterestPaid += interest;
      const principalPay = Math.min(remaining, Math.max(0, basePayment - interest) + extraMonthly);
      if (principalPay <= 0) break;
      remaining -= principalPay;
    }
    const interestSaved = Math.max(0, summary.totalInterest - totalInterestPaid);
    const monthsSaved = Math.max(0, tenorMonths - months);
    return { newTenor: months, totalInterestPaid, interestSaved, monthsSaved };
  }, [principal, annualRate, schedules, summary.totalInterest, extraMonthly, tenorMonths]);

  // Compare Tenors (3, 6, 12, 24 months)
  const tenorComparison = useMemo(() => {
    return [3, 6, 12, 24].map((t) => {
      const sc = generateSchedules({
        principal,
        annualInterestRate: annualRate,
        adminFeeRate,
        tenorMonths: t,
        structure: 'INSTALLMENT',
        interestMethod,
        startDate: businessDate,
      });
      const totalInterest = sc.reduce((s, r) => s + r.interestDue, 0);
      const totalFee = sc.reduce((s, r) => s + r.feeDue, 0);
      const monthly =
        sc.length > 0 ? sc[0].principalDue + sc[0].interestDue : 0;
      return {
        tenor: t,
        monthly,
        totalInterest,
        totalFee,
        totalRepayable: principal + totalInterest + totalFee,
      };
    });
  }, [principal, annualRate, adminFeeRate, interestMethod, businessDate]);

  const activeEndpoint =
    mode === 'calculate'
      ? '/public/v1/calculate'
      : mode === 'extra_payment'
      ? '/public/v1/simulate-extra-payment'
      : '/public/v1/compare-tenors';

  const handleDispatchLog = () => {
    if (!onSimulateLog) return;
    if (mode === 'calculate') {
      onSimulateLog(
        '/public/v1/calculate',
        {
          principal,
          annual_interest_rate: annualRate,
          admin_fee_rate: adminFeeRate,
          tenor_months: tenorMonths,
          structure,
          interest_method: interestMethod,
        },
        {
          installments: schedules.length,
          total_interest: summary.totalInterest,
          total_repayable: summary.totalRepayable,
        }
      );
    } else if (mode === 'extra_payment') {
      const apiInterestType = interestMethod === 'DECLINING' ? 'DECLINING_BALANCE' : 'FLAT';
      const extraPayments = extraMonthly > 0
        ? Array.from({ length: tenorMonths }, (_, i) => ({ at_month: i + 1, amount: String(extraMonthly) }))
        : [];
      onSimulateLog(
        '/public/v1/simulate-extra-payment',
        {
          principal: String(principal),
          tenor: tenorMonths,
          annual_rate: String(annualRate / 100),
          interest_type: apiInterestType,
          extra_payments: extraPayments,
          strategy: 'REDUCE_TENOR',
        },
        extraPaymentSim
      );
    } else {
      const apiInterestType = interestMethod === 'DECLINING' ? 'DECLINING_BALANCE' : 'FLAT';
      onSimulateLog(
        '/public/v1/compare-tenors',
        {
          principal: String(principal),
          annual_rate: String(annualRate / 100),
          interest_type: apiInterestType,
          tenors: [3, 6, 12, 24],
        },
        { options: tenorComparison.length }
      );
    }
  };

  return (
    <div className="space-y-5">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
              Loan Simulator
            </h1>
            <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
              POST {activeEndpoint}
            </span>
          </div>
          <p className="text-xs text-slate-500 mt-0.5">
            Stateless public calculation endpoints for amortization, extra-payment savings, and tenor comparison.
          </p>
        </div>

        <button
          onClick={handleDispatchLog}
          className="inline-flex items-center gap-1.5 h-8 px-3 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white text-xs font-medium transition-colors"
        >
          <Play className="w-3 h-3" />
          Execute {activeEndpoint}
        </button>
      </div>

      {/* Mode Switcher matching the 3 Public Endpoints */}
      <div className="inline-flex p-0.5 rounded-md bg-slate-100 dark:bg-slate-900 border border-[#E5E7EB] dark:border-[#1E2230] text-xs">
        {(
          [
            ['calculate', 'Amortization Schedule'],
            ['extra_payment', 'Extra Payment Savings'],
            ['compare_tenors', 'Compare Tenors'],
          ] as Array<[SimulatorMode, string]>
        ).map(([id, label]) => (
          <button
            key={id}
            onClick={() => setMode(id)}
            className={`px-3 py-1.5 rounded font-medium transition-colors ${
              mode === id
                ? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
                : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-200'
            }`}
          >
            {label}
          </button>
        ))}
      </div>

      <div className="grid lg:grid-cols-12 gap-5">
        {/* Controls Panel */}
        <div className="lg:col-span-5 p-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] space-y-4">
          <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-slate-500">
            <Calculator className="w-3.5 h-3.5" />
            Parameters
          </div>

          <div>
            <div className="flex justify-between text-xs mb-1.5">
              <span className="text-slate-600 dark:text-slate-400">Principal Amount</span>
              <span className="font-mono font-semibold tabular-nums text-slate-900 dark:text-slate-100">
                {formatIDR(principal)}
              </span>
            </div>
            <input
              type="range"
              min={1_000_000}
              max={100_000_000}
              step={500_000}
              value={principal}
              onChange={(e) => setPrincipal(Number(e.target.value))}
              className="w-full accent-[#111827] dark:accent-[#2563EB]"
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <div className="flex justify-between text-xs mb-1.5">
                <span className="text-slate-600 dark:text-slate-400">Rate (p.a.)</span>
                <span className="font-mono font-semibold tabular-nums">{annualRate}%</span>
              </div>
              <input
                type="range"
                min={6}
                max={48}
                step={1}
                value={annualRate}
                onChange={(e) => setAnnualRate(Number(e.target.value))}
                className="w-full accent-[#111827] dark:accent-[#2563EB]"
              />
            </div>

            <div>
              <div className="flex justify-between text-xs mb-1.5">
                <span className="text-slate-600 dark:text-slate-400">Admin Fee</span>
                <span className="font-mono font-semibold tabular-nums">{adminFeeRate}%</span>
              </div>
              <input
                type="range"
                min={0}
                max={5}
                step={0.5}
                value={adminFeeRate}
                onChange={(e) => setAdminFeeRate(Number(e.target.value))}
                className="w-full accent-[#111827] dark:accent-[#2563EB]"
              />
            </div>
          </div>

          {mode !== 'compare_tenors' && (
            <div>
              <div className="flex justify-between text-xs mb-1.5">
                <span className="text-slate-600 dark:text-slate-400">Tenor</span>
                <span className="font-mono font-semibold tabular-nums">{tenorMonths} months</span>
              </div>
              <input
                type="range"
                min={1}
                max={24}
                step={1}
                value={tenorMonths}
                onChange={(e) => setTenorMonths(Number(e.target.value))}
                className="w-full accent-[#111827] dark:accent-[#2563EB]"
              />
            </div>
          )}

          {mode === 'extra_payment' && (
            <div>
              <div className="flex justify-between text-xs mb-1.5">
                <span className="text-slate-600 dark:text-slate-400">Extra Monthly Principal</span>
                <span className="font-mono font-semibold tabular-nums text-emerald-700 dark:text-emerald-400">
                  +{formatIDR(extraMonthly)}
                </span>
              </div>
              <input
                type="range"
                min={100_000}
                max={5_000_000}
                step={100_000}
                value={extraMonthly}
                onChange={(e) => setExtraMonthly(Number(e.target.value))}
                className="w-full accent-emerald-600"
              />
            </div>
          )}

          <div className="grid grid-cols-2 gap-3 pt-2 border-t border-slate-100 dark:border-slate-800">
            <div>
              <label className="block text-[11px] font-medium text-slate-500 mb-1.5">
                Structure
              </label>
              <div className="grid grid-cols-2 p-0.5 rounded-md bg-slate-100 dark:bg-slate-900 border border-[#E5E7EB] dark:border-[#1E2230] text-[11px]">
                {(['INSTALLMENT', 'BULLET'] as RepaymentStructure[]).map((s) => (
                  <button
                    key={s}
                    onClick={() => setStructure(s)}
                    className={`py-1 rounded font-medium ${
                      structure === s
                        ? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
                        : 'text-slate-500'
                    }`}
                  >
                    {s === 'INSTALLMENT' ? 'Installment' : 'Bullet'}
                  </button>
                ))}
              </div>
            </div>

            <div>
              <label className="block text-[11px] font-medium text-slate-500 mb-1.5">
                Interest Method
              </label>
              <div className="grid grid-cols-2 p-0.5 rounded-md bg-slate-100 dark:bg-slate-900 border border-[#E5E7EB] dark:border-[#1E2230] text-[11px]">
                {(['DECLINING', 'FLAT'] as InterestMethod[]).map((m) => (
                  <button
                    key={m}
                    onClick={() => setInterestMethod(m)}
                    className={`py-1 rounded font-medium ${
                      interestMethod === m
                        ? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
                        : 'text-slate-500'
                    }`}
                  >
                    {m === 'DECLINING' ? 'Declining' : 'Flat'}
                  </button>
                ))}
              </div>
            </div>
          </div>
        </div>

        {/* Output Panel */}
        <div className="lg:col-span-7 space-y-4">
          {mode === 'calculate' && (
            <>
              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] grid grid-cols-3 divide-x divide-slate-200 dark:divide-slate-800">
                <div className="p-4">
                  <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                    1st Installment
                  </div>
                  <div className="font-mono text-base font-semibold tabular-nums mt-1 text-slate-900 dark:text-slate-100">
                    {formatIDR(summary.firstInstallment)}
                  </div>
                </div>
                <div className="p-4">
                  <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                    Total Interest + Fee
                  </div>
                  <div className="font-mono text-base font-semibold tabular-nums mt-1 text-slate-900 dark:text-slate-100">
                    {formatIDR(summary.totalInterest + summary.totalFee)}
                  </div>
                </div>
                <div className="p-4">
                  <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                    Total Repayable
                  </div>
                  <div className="font-mono text-base font-semibold tabular-nums mt-1 text-[#0F2942] dark:text-blue-400">
                    {formatIDR(summary.totalRepayable)}
                  </div>
                </div>
              </div>

              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
                <div className="px-4 py-2.5 border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between text-xs">
                  <span className="font-semibold text-slate-900 dark:text-slate-100">
                    Amortization Schedule
                  </span>
                  <span className="font-mono text-[11px] text-slate-400">
                    {schedules.length} period(s)
                  </span>
                </div>
                <div className="overflow-x-auto max-h-[340px]">
                  <table className="w-full text-left text-xs font-mono tabular-nums">
                    <thead className="bg-slate-50 dark:bg-slate-900/60 text-[10px] text-slate-500 uppercase sticky top-0 border-b border-[#E5E7EB] dark:border-[#1E2230]">
                      <tr>
                        <th className="px-4 py-2">#</th>
                        <th className="px-3 py-2">Due Date</th>
                        <th className="px-3 py-2 text-right">Principal</th>
                        <th className="px-3 py-2 text-right">Interest</th>
                        <th className="px-3 py-2 text-right">Fee</th>
                        <th className="px-4 py-2 text-right">Total Due</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80">
                      {schedules.map((s) => (
                        <tr key={s.installmentNumber}>
                          <td className="px-4 py-2 text-slate-500">{s.installmentNumber}</td>
                          <td className="px-3 py-2 text-slate-700 dark:text-slate-300">{s.dueDate}</td>
                          <td className="px-3 py-2 text-right">{formatIDR(s.principalDue)}</td>
                          <td className="px-3 py-2 text-right">{formatIDR(s.interestDue)}</td>
                          <td className="px-3 py-2 text-right text-slate-500">
                            {s.feeDue > 0 ? formatIDR(s.feeDue) : '—'}
                          </td>
                          <td className="px-4 py-2 text-right font-semibold text-slate-900 dark:text-slate-100">
                            {formatIDR(s.principalDue + s.interestDue + s.feeDue)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </>
          )}

          {mode === 'extra_payment' && (
            <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-4">
              <div>
                <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                  Early Payoff Impact
                </h2>
                <p className="text-xs text-slate-500">
                  Adding {formatIDR(extraMonthly)}/mo directly to principal reduces total cost and tenor.
                </p>
              </div>
              <div className="grid grid-cols-3 gap-4 pt-2">
                <div className="p-3.5 rounded-md bg-emerald-50/70 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-500/30">
                  <div className="text-[10px] uppercase font-semibold text-emerald-700 dark:text-emerald-400">
                    Interest Saved
                  </div>
                  <div className="font-mono text-lg font-semibold tabular-nums text-emerald-800 dark:text-emerald-300 mt-1">
                    {formatIDR(extraPaymentSim.interestSaved)}
                  </div>
                </div>
                <div className="p-3.5 rounded-md bg-slate-50 dark:bg-slate-900 border border-[#E5E7EB] dark:border-[#1E2230]">
                  <div className="text-[10px] uppercase font-semibold text-slate-500">
                    New Payoff Tenor
                  </div>
                  <div className="font-mono text-lg font-semibold tabular-nums mt-1">
                    {extraPaymentSim.newTenor} mo{' '}
                    <span className="text-xs text-emerald-600 dark:text-emerald-400">
                      (-{extraPaymentSim.monthsSaved}m)
                    </span>
                  </div>
                </div>
                <div className="p-3.5 rounded-md bg-slate-50 dark:bg-slate-900 border border-[#E5E7EB] dark:border-[#1E2230]">
                  <div className="text-[10px] uppercase font-semibold text-slate-500">
                    New Total Interest
                  </div>
                  <div className="font-mono text-lg font-semibold tabular-nums mt-1">
                    {formatIDR(extraPaymentSim.totalInterestPaid)}
                  </div>
                </div>
              </div>
            </div>
          )}

          {mode === 'compare_tenors' && (
            <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
              <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230]">
                <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                  Tenor Comparison Matrix (3 / 6 / 12 / 24 Months)
                </h2>
              </div>
              <table className="w-full text-left text-xs font-mono tabular-nums">
                <thead className="bg-slate-50 dark:bg-slate-900/60 text-[10px] text-slate-500 uppercase border-b border-[#E5E7EB] dark:border-[#1E2230]">
                  <tr>
                    <th className="px-4 py-2.5 font-sans">Tenor</th>
                    <th className="px-4 py-2.5 text-right">Monthly Installment</th>
                    <th className="px-4 py-2.5 text-right">Total Interest</th>
                    <th className="px-4 py-2.5 text-right">Total Repayable</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80">
                  {tenorComparison.map((row) => (
                    <tr key={row.tenor}>
                      <td className="px-4 py-2.5 font-sans font-semibold text-slate-900 dark:text-slate-100">
                        {row.tenor} Months
                      </td>
                      <td className="px-4 py-2.5 text-right">{formatIDR(row.monthly)}</td>
                      <td className="px-4 py-2.5 text-right text-slate-600 dark:text-slate-400">
                        {formatIDR(row.totalInterest)}
                      </td>
                      <td className="px-4 py-2.5 text-right font-semibold text-slate-900 dark:text-slate-100">
                        {formatIDR(row.totalRepayable)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
