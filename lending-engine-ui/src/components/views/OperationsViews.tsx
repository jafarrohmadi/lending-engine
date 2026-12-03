import React, { useState } from 'react';
import {
  AccountTransaction,
  BillingStatement,
  CollectionAction,
  CollectionCase,
  CreditAccount,
} from '../../types/lending';
import { formatIDR } from '../../utils/format';

/* ==================== TRANSACTIONS VIEW ==================== */
interface TransactionsViewProps {
  accounts: CreditAccount[];
  transactions: AccountTransaction[];
  onCreateTransaction: (input: {
    accountId: string;
    type: AccountTransaction['type'];
    amount: number;
    description: string;
  }) => void;
  onSelectAccount: (id: string) => void;
}

export const TransactionsView: React.FC<TransactionsViewProps> = ({
  accounts,
  transactions,
  onCreateTransaction,
  onSelectAccount,
}) => {
  const [accountId, setAccountId] = useState(accounts[0]?.id || '');
  const [type, setType] = useState<AccountTransaction['type']>('FEE_CHARGE');
  const [amount, setAmount] = useState('150000');
  const [description, setDescription] = useState('');
  const [filterType, setFilterType] = useState<'ALL' | AccountTransaction['type']>('ALL');

  const visible =
    filterType === 'ALL' ? transactions : transactions.filter((t) => t.type === filterType);

  return (
    <div className="space-y-5">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">Transactions</h1>
          <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
            POST /api/v1/transactions · GET /credit-accounts/:id/transactions
          </span>
        </div>
        <p className="text-xs text-slate-500 mt-0.5">
          Immutable log of disbursements, VCC drawdowns, ad-hoc fee charges, accruals, and repayments.
        </p>
      </div>

      <div className="grid lg:grid-cols-12 gap-5">
        {/* Transactions Table */}
        <div className="lg:col-span-8 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
          <div className="px-4 py-2.5 border-b border-[#E5E7EB] dark:border-[#1E2230] flex flex-wrap items-center gap-1">
            {(['ALL', 'DISBURSEMENT', 'DRAWDOWN', 'FEE_CHARGE', 'REPAYMENT', 'PENALTY_ACCRUAL'] as const).map(
              (t) => (
                <button
                  key={t}
                  onClick={() => setFilterType(t)}
                  className={`px-2 py-1 rounded text-[10px] font-mono font-medium transition-colors ${
                    filterType === t
                      ? 'bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900'
                      : 'text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800'
                  }`}
                >
                  {t}
                </button>
              )
            )}
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-slate-50 dark:bg-slate-900/60 text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
                <tr>
                  <th className="px-4 py-2.5">Date / ID</th>
                  <th className="px-4 py-2.5">Account</th>
                  <th className="px-4 py-2.5">Type</th>
                  <th className="px-4 py-2.5">Description</th>
                  <th className="px-4 py-2.5 text-right">Amount</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80">
                {visible.map((tx) => (
                  <tr key={tx.id} className="hover:bg-slate-50 dark:hover:bg-slate-800/40">
                    <td className="px-4 py-2.5 font-mono whitespace-nowrap">
                      <div className="text-slate-900 dark:text-slate-100">{tx.createdAt}</div>
                      <div className="text-[10px] text-slate-400">{tx.id}</div>
                    </td>
                    <td className="px-4 py-2.5">
                      <button
                        onClick={() => onSelectAccount(tx.accountId)}
                        className="font-medium text-[#1D4ED8] dark:text-blue-400 hover:underline text-left"
                      >
                        {tx.borrowerName}
                      </button>
                      <div className="font-mono text-[10px] text-slate-400">{tx.accountNumber}</div>
                    </td>
                    <td className="px-4 py-2.5">
                      <span className="px-1.5 py-0.5 rounded font-mono text-[10px] bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300">
                        {tx.type}
                      </span>
                    </td>
                    <td className="px-4 py-2.5 text-slate-600 dark:text-slate-400">
                      {tx.description}
                    </td>
                    <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                      {formatIDR(tx.amount)}
                    </td>
                  </tr>
                ))}
                {visible.length === 0 && (
                  <tr>
                    <td colSpan={5} className="px-4 py-10 text-center text-slate-400">
                      No transactions in this filter.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        {/* Post Transaction / Ad-hoc Fee Form */}
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!accountId) return;
            onCreateTransaction({
              accountId,
              type,
              amount: Number(amount) || 0,
              description: description.trim() || `${type} posted via console`,
            });
            setDescription('');
          }}
          className="lg:col-span-4 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3.5 text-xs h-fit"
        >
          <h2 className="text-sm font-semibold">Post Transaction / Fee</h2>
          <div>
            <label className="block text-[11px] font-medium text-slate-500 mb-1">
              Credit Account
            </label>
            <select
              value={accountId}
              onChange={(e) => setAccountId(e.target.value)}
              className="w-full h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
            >
              {accounts.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.accountNumber} — {a.borrowerName}
                </option>
              ))}
            </select>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-[11px] font-medium text-slate-500 mb-1">Type</label>
              <select
                value={type}
                onChange={(e) => setType(e.target.value as AccountTransaction['type'])}
                className="w-full h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
              >
                <option value="FEE_CHARGE">FEE_CHARGE</option>
                <option value="DRAWDOWN">DRAWDOWN</option>
                <option value="INTEREST_ACCRUAL">INTEREST_ACCRUAL</option>
              </select>
            </div>
            <div>
              <label className="block text-[11px] font-medium text-slate-500 mb-1">
                Amount (IDR)
              </label>
              <input
                type="number"
                required
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900 font-mono"
              />
            </div>
          </div>
          <div>
            <label className="block text-[11px] font-medium text-slate-500 mb-1">Description</label>
            <input
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="e.g. Late administration fee"
              className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
            />
          </div>
          <button
            type="submit"
            className="w-full h-8 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
          >
            Post Transaction
          </button>
        </form>
      </div>
    </div>
  );
};

/* ==================== BILLING STATEMENTS VIEW ==================== */
interface StatementsViewProps {
  statements: BillingStatement[];
  onSelectAccount: (id: string) => void;
}

export const StatementsView: React.FC<StatementsViewProps> = ({
  statements,
  onSelectAccount,
}) => {
  return (
    <div className="space-y-4">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
            Billing Statements
          </h1>
          <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
            GET /api/v1/credit-accounts/:id/statements
          </span>
        </div>
        <p className="text-xs text-slate-500 mt-0.5">
          Monthly billing cycles, statement balances, minimum payment due, and payment status for revolving &amp; statement-based credit accounts.
        </p>
      </div>

      <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 dark:bg-slate-900/60 text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
              <tr>
                <th className="px-4 py-2.5">Statement ID</th>
                <th className="px-4 py-2.5">Account / Borrower</th>
                <th className="px-4 py-2.5">Billing Cycle</th>
                <th className="px-4 py-2.5">Due Date</th>
                <th className="px-4 py-2.5 text-right">Statement Balance</th>
                <th className="px-4 py-2.5 text-right">Min. Payment</th>
                <th className="px-4 py-2.5 text-right">Paid</th>
                <th className="px-4 py-2.5 text-right">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80 font-mono tabular-nums">
              {statements.map((st) => (
                <tr key={st.id} className="hover:bg-slate-50 dark:hover:bg-slate-800/40">
                  <td className="px-4 py-2.5 font-medium text-slate-900 dark:text-slate-100">
                    {st.id}
                  </td>
                  <td className="px-4 py-2.5 font-sans">
                    <button
                      onClick={() => onSelectAccount(st.accountId)}
                      className="font-medium text-[#1D4ED8] dark:text-blue-400 hover:underline text-left"
                    >
                      {st.borrowerName}
                    </button>
                    <div className="font-mono text-[10px] text-slate-400">{st.accountNumber}</div>
                  </td>
                  <td className="px-4 py-2.5 text-slate-600 dark:text-slate-400 whitespace-nowrap">
                    {st.cycleStart} → {st.cycleEnd}
                  </td>
                  <td className="px-4 py-2.5 whitespace-nowrap">{st.dueDate}</td>
                  <td className="px-4 py-2.5 text-right font-semibold text-slate-900 dark:text-slate-100">
                    {formatIDR(st.statementBalance)}
                  </td>
                  <td className="px-4 py-2.5 text-right text-slate-600 dark:text-slate-400">
                    {formatIDR(st.minimumPayment)}
                  </td>
                  <td className="px-4 py-2.5 text-right text-emerald-700 dark:text-emerald-400">
                    {formatIDR(st.paidAmount)}
                  </td>
                  <td className="px-4 py-2.5 text-right font-sans">
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-semibold ${
                        st.status === 'PAID'
                          ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400'
                          : st.status === 'OVERDUE'
                          ? 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-400'
                          : 'bg-blue-50 dark:bg-blue-500/15 text-blue-700 dark:text-blue-400'
                      }`}
                    >
                      {st.status}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};

/* ==================== COLLECTIONS VIEW ==================== */
interface CollectionsViewProps {
  accounts: CreditAccount[];
  cases: CollectionCase[];
  onCreateCase: (accountId: string, assignedAgent: string) => void;
  onAddAction: (
    caseId: string,
    actionType: CollectionAction['actionType'],
    outcome: CollectionAction['outcome'],
    notes: string
  ) => void;
  onSelectAccount: (id: string) => void;
}

export const CollectionsView: React.FC<CollectionsViewProps> = ({
  accounts,
  cases,
  onCreateCase,
  onAddAction,
  onSelectAccount,
}) => {
  const [selectedCaseId, setSelectedCaseId] = useState<string>(cases[0]?.id || '');
  const [newCaseAccId, setNewCaseAccId] = useState(
    accounts.find((a) => a.status === 'OVERDUE')?.id || accounts[0]?.id || ''
  );
  const [agentName, setAgentName] = useState('Rina Kusuma (Desk A)');
  const [actionType, setActionType] = useState<CollectionAction['actionType']>('WHATSAPP');
  const [outcome, setOutcome] = useState<CollectionAction['outcome']>('CONTACTED');
  const [notes, setNotes] = useState('');

  const activeCase = cases.find((c) => c.id === selectedCaseId) || cases[0] || null;

  return (
    <div className="space-y-5">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
            Collections &amp; Recovery
          </h1>
          <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
            Collection Cases &amp; Actions
          </span>
        </div>
        <p className="text-xs text-slate-500 mt-0.5">
          Manage delinquent collection cases, assign agents, and log outbound contact actions or Promise-to-Pay (PTP).
        </p>
      </div>

      <div className="grid lg:grid-cols-12 gap-5">
        {/* Left: Cases List + Create Case */}
        <div className="lg:col-span-7 space-y-4">
          <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
            <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between">
              <h2 className="text-sm font-semibold">Active Collection Cases ({cases.length})</h2>
            </div>
            <table className="w-full text-left text-xs">
              <thead className="bg-slate-50 dark:bg-slate-900/60 text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
                <tr>
                  <th className="px-4 py-2.5">Case / Borrower</th>
                  <th className="px-4 py-2.5">Agent</th>
                  <th className="px-4 py-2.5 text-center">DPD</th>
                  <th className="px-4 py-2.5 text-right">Total Due</th>
                  <th className="px-4 py-2.5 text-right">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 dark:divide-slate-800/80">
                {cases.map((c) => {
                  const selected = activeCase?.id === c.id;
                  return (
                    <tr
                      key={c.id}
                      onClick={() => setSelectedCaseId(c.id)}
                      className={`cursor-pointer transition-colors ${
                        selected
                          ? 'bg-slate-100/80 dark:bg-slate-800/80'
                          : 'hover:bg-slate-50 dark:hover:bg-slate-800/40'
                      }`}
                    >
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        <div className="font-medium text-slate-900 dark:text-slate-100">
                          {c.borrowerName}
                        </div>
                        <div className="font-mono text-[10px] text-slate-400">
                          {c.id} · {c.accountNumber}
                        </div>
                      </td>
                      <td className="px-4 py-2.5 text-slate-600 dark:text-slate-400 whitespace-nowrap">
                        {c.assignedAgent}
                      </td>
                      <td className="px-4 py-2.5 text-center font-mono font-semibold text-rose-600 dark:text-rose-400">
                        {c.daysPastDue}d
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                        {formatIDR(c.totalDue)}
                      </td>
                      <td className="px-4 py-2.5 text-right">
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300">
                          {c.status}
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          {/* Open New Collection Case */}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!newCaseAccId) return;
              onCreateCase(newCaseAccId, agentName.trim() || 'Unassigned');
            }}
            className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-4 flex flex-wrap items-end gap-3 text-xs"
          >
            <div className="flex-1 min-w-[180px]">
              <label className="block text-[11px] font-medium text-slate-500 mb-1">
                Open Case for Account
              </label>
              <select
                value={newCaseAccId}
                onChange={(e) => setNewCaseAccId(e.target.value)}
                className="w-full h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
              >
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.accountNumber} — {a.borrowerName} ({a.daysPastDue}d DPD)
                  </option>
                ))}
              </select>
            </div>
            <div className="w-48">
              <label className="block text-[11px] font-medium text-slate-500 mb-1">
                Assign Agent
              </label>
              <input
                value={agentName}
                onChange={(e) => setAgentName(e.target.value)}
                className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
              />
            </div>
            <button
              type="submit"
              className="h-8 px-3 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
            >
              Create Case
            </button>
          </form>
        </div>

        {/* Right: Case Action Log + Add Action */}
        <div className="lg:col-span-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-4 text-xs h-fit">
          {activeCase ? (
            <>
              <div className="flex items-start justify-between gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
                <div>
                  <div className="font-mono text-[11px] text-slate-400">{activeCase.id}</div>
                  <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                    {activeCase.borrowerName}
                  </h3>
                </div>
                <button
                  onClick={() => onSelectAccount(activeCase.accountId)}
                  className="text-xs font-medium text-[#1D4ED8] dark:text-blue-400 hover:underline"
                >
                  Open Account →
                </button>
              </div>

              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  onAddAction(
                    activeCase.id,
                    actionType,
                    outcome,
                    notes.trim() || `${actionType} — ${outcome}`
                  );
                  setNotes('');
                }}
                className="space-y-2.5"
              >
                <div className="grid grid-cols-2 gap-2">
                  <select
                    value={actionType}
                    onChange={(e) => setActionType(e.target.value as CollectionAction['actionType'])}
                    className="h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
                  >
                    <option value="WHATSAPP">WHATSAPP</option>
                    <option value="CALL">CALL</option>
                    <option value="EMAIL">EMAIL</option>
                    <option value="FIELD_VISIT">FIELD_VISIT</option>
                    <option value="PROMISE_TO_PAY">PROMISE_TO_PAY</option>
                  </select>
                  <select
                    value={outcome}
                    onChange={(e) => setOutcome(e.target.value as CollectionAction['outcome'])}
                    className="h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
                  >
                    <option value="CONTACTED">CONTACTED</option>
                    <option value="NO_ANSWER">NO_ANSWER</option>
                    <option value="PTP_COMMITTED">PTP_COMMITTED</option>
                    <option value="ESCALATED">ESCALATED</option>
                  </select>
                </div>
                <input
                  value={notes}
                  onChange={(e) => setNotes(e.target.value)}
                  placeholder="Log agent notes or promise-to-pay date..."
                  className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
                />
                <button
                  type="submit"
                  className="w-full h-8 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
                >
                  Log Collection Action
                </button>
              </form>

              <div className="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800 max-h-[260px] overflow-y-auto">
                {activeCase.actions.map((act) => (
                  <div
                    key={act.id}
                    className="p-2.5 rounded-md bg-slate-50 dark:bg-slate-900/60 border border-slate-100 dark:border-slate-800"
                  >
                    <div className="flex items-center justify-between font-mono text-[10px]">
                      <span className="font-semibold text-slate-800 dark:text-slate-200">
                        {act.actionType} · {act.outcome}
                      </span>
                      <span className="text-slate-400">{act.createdAt}</span>
                    </div>
                    <p className="text-slate-600 dark:text-slate-400 mt-1">{act.notes}</p>
                  </div>
                ))}
              </div>
            </>
          ) : (
            <div className="py-8 text-center text-slate-400">Select a collection case.</div>
          )}
        </div>
      </div>
    </div>
  );
};
