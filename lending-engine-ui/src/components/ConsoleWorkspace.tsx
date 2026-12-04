import React, { useState } from 'react';
import { AlertTriangle, CheckCircle2, Plus, Search } from 'lucide-react';
import {
  AccountStatus,
  AccountTransaction,
  ApiLogEntry,
  AuthUser,
  BillingStatement,
  CollectionAction,
  CollectionCase,
  CompanyTenant,
  CreditAccount,
  EngineConfig,
  FundingSource,
  JournalEntry,
  Product,
  WebhookSubscription,
} from '../types/lending';
import { getAccountTotals } from '../engine/sandboxEngine';
import { formatCompactIDR, formatIDR } from '../utils/format';
import { StatusBadge } from './StateMachineBadge';
import { SimulatorView } from './SimulatorView';
import { ConsoleTabId } from './ConsoleSidebar';
import { LoanDetailPage } from './LoanDetailPage';
import {
  CollectionsView,
  StatementsView,
  TransactionsView,
} from './views/OperationsViews';
import { CompaniesView, WebhooksApiView } from './views/PlatformViews';

interface AgingBucketItem {
  label: string;
  count: number;
  amount: number;
  color: string;
}

interface PaymentRow {
  id: string;
  accountId: string;
  accountNumber: string;
  borrowerName: string;
  productName: string;
  amount: number;
  paidAt: string;
  reference: string;
  reversed: boolean;
  allocation: {
    penalty: number;
    fee: number;
    interest: number;
    principal: number;
    overpayment: number;
  };
}

interface TrialBalanceRow {
  glAccount: string;
  debit: number;
  credit: number;
}

interface ConsoleWorkspaceProps {
  activeTab: ConsoleTabId;
  onSelectTab: (tab: ConsoleTabId) => void;
  businessDate: string;
  accounts: CreditAccount[];
  filteredAccounts: CreditAccount[];
  delinquentAccounts: CreditAccount[];
  selectedAccount: CreditAccount | null;
  onSelectAccount: (id: string | null) => void;
  products: Product[];
  journals: JournalEntry[];
  allPayments: PaymentRow[];
  trialBalance: TrialBalanceRow[];
  transactions: AccountTransaction[];
  statements: BillingStatement[];
  collectionCases: CollectionCase[];
  fundingSources: FundingSource[];
  companies: CompanyTenant[];
  webhooks: WebhookSubscription[];
  apiLogs: ApiLogEntry[];
  engineConfig: EngineConfig;
  onChangeEngineConfig: (cfg: EngineConfig) => void;
  healthStatus: 'idle' | 'checking' | 'ok' | 'error';
  onCheckCoreHealth: () => void;
  onSyncLiveCore: () => Promise<void>;
  onLogin: (email: string, password: string) => Promise<void>;
  onLogout: () => void;
  onRegisterOperator: (input: {
    name: string;
    email: string;
    passcode: string;
    role: AuthUser['role'];
  }) => Promise<void>;
  onClearApiLogs: () => void;
  portfolio: {
    totalPrincipalDisbursed: number;
    totalOutstanding: number;
    totalCollected: number;
    totalPenalty: number;
    overdueCount: number;
    totalDebits: number;
    totalCredits: number;
    ledgerBalanced: boolean;
  };
  agingBuckets: {
    list: AgingBucketItem[];
    totalAmount: number;
  };
  searchQuery: string;
  onSearchChange: (q: string) => void;
  statusFilter: 'ALL' | AccountStatus;
  onStatusFilterChange: (s: 'ALL' | AccountStatus) => void;
  onOpenNewAccount: () => void;
  onOpenNewProduct: () => void;
  onDisburse: (accountId: string) => void;
  onRecordPayment: (accountId: string, amount: number, reference: string) => void;
  onReversePayment: (accountId: string, paymentId: string) => void;
  onToggleFreeze: (accountId: string) => void;
  onEarlySettle: (accountId: string) => void;
  onRestructure: (accountId: string, newTenorMonths: number, newAnnualRate: number) => void;
  onWriteOff: (accountId: string) => void;
  onAuthorizeDrawdown: (accountId: string, merchant: string, amount: number) => void;
  onSettleDrawdown: (accountId: string, drawdownId: string) => void;
  onCreateTransaction: (input: {
    accountId: string;
    type: AccountTransaction['type'];
    amount: number;
    description: string;
  }) => void;
  onCreateCollectionCase: (accountId: string, assignedAgent: string) => void;
  onAddCollectionAction: (
    caseId: string,
    actionType: CollectionAction['actionType'],
    outcome: CollectionAction['outcome'],
    notes: string
  ) => void;
  onCreateFundingSource: (input: {
    name: string;
    type: FundingSource['type'];
    currencyCode: string;
    totalFacilityLimit: number;
  }) => void;
  onCreateCompany: (name: string) => void;
  onRegisterWebhook: (url: string, events: string[]) => void;
  onSimulateLog: (
    path: '/public/v1/calculate' | '/public/v1/simulate-extra-payment' | '/public/v1/compare-tenors',
    req: Record<string, unknown>,
    res: Record<string, unknown>
  ) => void;
}

const SubTabBar: React.FC<{
  tabs: Array<{ id: string; label: string; count?: number }>;
  active: string;
  onChange: (id: string) => void;
}> = ({ tabs, active, onChange }) => (
  <div className="border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center gap-6 overflow-x-auto">
    {tabs.map((t) => {
      const isActive = active === t.id;
      return (
        <button
          key={t.id}
          onClick={() => onChange(t.id)}
          className={`pb-2.5 text-xs font-medium whitespace-nowrap border-b-2 transition-colors flex items-center gap-1.5 ${
            isActive
              ? 'border-[#2563EB] text-[#111827] dark:text-white font-semibold'
              : 'border-transparent text-slate-500 hover:text-[#111827] dark:hover:text-slate-200'
          }`}
        >
          <span>{t.label}</span>
          {t.count !== undefined && (
            <span className="font-mono text-[10px] text-slate-400">({t.count})</span>
          )}
        </button>
      );
    })}
  </div>
);

export const ConsoleWorkspace: React.FC<ConsoleWorkspaceProps> = ({
  activeTab,
  onSelectTab,
  businessDate,
  accounts,
  filteredAccounts,
  delinquentAccounts,
  selectedAccount,
  onSelectAccount,
  products,
  journals,
  allPayments,
  trialBalance,
  transactions,
  statements,
  collectionCases,
  fundingSources,
  companies,
  webhooks,
  apiLogs,
  engineConfig,
  onChangeEngineConfig,
  healthStatus,
  onCheckCoreHealth,
  onSyncLiveCore,
  onLogin,
  onLogout,
  onRegisterOperator,
  onClearApiLogs,
  portfolio,
  agingBuckets,
  searchQuery,
  onSearchChange,
  statusFilter,
  onStatusFilterChange,
  onOpenNewAccount,
  onOpenNewProduct,
  onDisburse,
  onRecordPayment,
  onReversePayment,
  onToggleFreeze,
  onEarlySettle,
  onRestructure,
  onWriteOff,
  onAuthorizeDrawdown,
  onSettleDrawdown,
  onCreateTransaction,
  onCreateCollectionCase,
  onAddCollectionAction,
  onCreateFundingSource,
  onCreateCompany,
  onRegisterWebhook,
  onSimulateLog,
}) => {
  // Contextual Sub-Tabs inside each of the 6 Macro Menus
  const [loansSubTab, setLoansSubTab] = useState<'accounts' | 'payments' | 'transactions' | 'statements'>('accounts');
  const [collectionsSubTab, setCollectionsSubTab] = useState<'queue' | 'cases'>('queue');
  const [accountingSubTab, setAccountingSubTab] = useState<'ledger' | 'funding'>('ledger');
  const [productsSubTab, setProductsSubTab] = useState<'catalog' | 'simulator'>('catalog');
  const [settingsSubTab, setSettingsSubTab] = useState<'companies' | 'webhooks'>('companies');

  // Funding form state
  const [fundName, setFundName] = useState('');
  const [fundType, setFundType] = useState<FundingSource['type']>('BANK_FACILITY');
  const [fundLimit, setFundLimit] = useState('500000000');

  const collectionRate =
    portfolio.totalPrincipalDisbursed > 0
      ? Math.min(100, Math.round((portfolio.totalCollected / portfolio.totalPrincipalDisbursed) * 100))
      : 0;
  const ojkCapCount = accounts.filter((a) => a.ojkCapHit).length;
  const totalFacility = fundingSources.reduce((s, f) => s + f.totalFacilityLimit, 0);
  const availableFacility = Math.max(0, totalFacility - portfolio.totalPrincipalDisbursed);
  const facilityUtilization =
    totalFacility > 0 ? Math.min(100, Math.round((portfolio.totalPrincipalDisbursed / totalFacility) * 100)) : 0;

  const userRole = engineConfig.authUser?.role || 'ADMIN';
  const canOperate = userRole === 'ADMIN' || userRole === 'OPS';
  const isAdmin = userRole === 'ADMIN';

  const openAccountDetail = (id: string) => {
    onSelectAccount(id);
    onSelectTab('loans');
  };

  return (
    <main className="flex-1 max-w-[1320px] w-full mx-auto px-4 sm:px-6 py-6 space-y-6">
      {/* ==================== 1. DASHBOARD ==================== */}
      {activeTab === 'dashboard' && (
        <div className="space-y-6">
          {/* Executive Portfolio Hero Card (Mercury "Am I Okay?" Row) */}
          <div className="p-1.5 rounded-[18px] bg-slate-900/[0.03] dark:bg-white/[0.03] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07]">
            <div className="rounded-[12px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.05] dark:ring-white/[0.06] p-5 sm:p-6 flex flex-col lg:flex-row lg:items-center justify-between gap-6">
              <div className="space-y-1.5">
                <div className="flex items-center gap-2 text-xs text-slate-500">
                  <span className="font-medium">Net Portfolio Outstanding</span>
                  <span>·</span>
                  <span className="font-mono text-[11px]">{businessDate}</span>
                </div>
                <div className="flex flex-wrap items-baseline gap-3">
                  <span className="text-3xl sm:text-4xl font-semibold font-mono tracking-tight tabular-nums text-[#0F172A] dark:text-white">
                    {formatIDR(portfolio.totalOutstanding)}
                  </span>
                  <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 text-[11px] font-medium">
                    <CheckCircle2 className="w-3 h-3" />
                    {collectionRate}% recovered · GL Balanced
                  </span>
                </div>
                <p className="text-xs text-slate-500">
                  {accounts.filter((a) => a.status !== 'PENDING').length} active disbursed accounts ·{' '}
                  {formatCompactIDR(portfolio.totalDebits)} DR = {formatCompactIDR(portfolio.totalCredits)} CR
                </p>
              </div>

              {/* Clean SVG Collection Velocity Sparkline */}
              <div className="flex items-center gap-5 shrink-0">
                <div className="hidden sm:block">
                  <div className="text-[10px] font-mono uppercase tracking-wider text-slate-400 mb-1">
                    Repayment Velocity (30d)
                  </div>
                  <svg width="168" height="44" viewBox="0 0 168 44" className="overflow-visible">
                    <defs>
                      <linearGradient id="sparkFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="0%" stopColor="#2563EB" stopOpacity="0.18" />
                        <stop offset="100%" stopColor="#2563EB" stopOpacity="0" />
                      </linearGradient>
                    </defs>
                    <path
                      d="M 2 36 L 26 30 L 50 32 L 74 22 L 98 24 L 122 14 L 146 16 L 166 6 L 166 42 L 2 42 Z"
                      fill="url(#sparkFill)"
                    />
                    <path
                      d="M 2 36 L 26 30 L 50 32 L 74 22 L 98 24 L 122 14 L 146 16 L 166 6"
                      fill="none"
                      stroke="#2563EB"
                      strokeWidth="2"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    />
                    <circle cx="166" cy="6" r="3" fill="#2563EB" />
                  </svg>
                </div>
              </div>
            </div>
          </div>

          {/* 4 Distinct Hairline KPI Cards */}
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            {[
              {
                label: 'Principal Disbursed',
                value: formatCompactIDR(portfolio.totalPrincipalDisbursed),
                meta: `${accounts.filter((a) => a.status !== 'PENDING').length} of ${accounts.length} accounts`,
                pct: 100,
                bar: 'bg-[#111827] dark:bg-slate-200',
              },
              {
                label: 'Total Collected',
                value: formatCompactIDR(portfolio.totalCollected),
                meta: `${collectionRate}% recovery · FIFO`,
                pct: collectionRate,
                bar: 'bg-emerald-600',
                positive: true,
              },
              {
                label: 'Available Funding',
                value: formatCompactIDR(availableFacility),
                meta: `${facilityUtilization}% of ${formatCompactIDR(totalFacility)} used`,
                pct: 100 - facilityUtilization,
                bar: 'bg-[#2563EB]',
              },
              {
                label: 'Accrued Penalties',
                value: formatCompactIDR(portfolio.totalPenalty),
                meta: `${portfolio.overdueCount} delinquent account(s)`,
                pct: portfolio.overdueCount > 0 ? 45 : 0,
                bar: 'bg-rose-500',
                danger: portfolio.overdueCount > 0,
              },
            ].map((kpi) => (
              <div
                key={kpi.label}
                className="rounded-xl bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07] p-4 space-y-3 shadow-[0_1px_2px_rgba(15,23,42,0.03)]"
              >
                <div className="text-[11px] font-medium text-slate-500">{kpi.label}</div>
                <div
                  className={`text-2xl font-semibold font-mono tabular-nums tracking-tight ${
                    kpi.danger
                      ? 'text-rose-600 dark:text-rose-400'
                      : kpi.positive
                      ? 'text-emerald-700 dark:text-emerald-400'
                      : 'text-[#0F172A] dark:text-white'
                  }`}
                >
                  {kpi.value}
                </div>
                <div className="space-y-1.5">
                  <div className="h-1 rounded-full bg-slate-100 dark:bg-[#1C202E] overflow-hidden">
                    <div
                      className={`h-full rounded-full ${kpi.bar}`}
                      style={{ width: `${Math.max(4, kpi.pct)}%` }}
                    />
                  </div>
                  <div className="text-[11px] text-slate-400">{kpi.meta}</div>
                </div>
              </div>
            ))}
          </div>

          {/* 2-Column Analytics */}
          <div className="grid lg:grid-cols-12 gap-5">
            <div className="lg:col-span-7 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <h2 className="text-sm font-semibold text-[#111827] dark:text-white">
                    Portfolio Aging (DPD Distribution)
                  </h2>
                  <p className="text-xs text-slate-500">Outstanding exposure by Days Past Due</p>
                </div>
                <button
                  onClick={() => onSelectTab('collections')}
                  className="text-xs font-medium text-[#2563EB] dark:text-blue-400 hover:underline"
                >
                  Open Collections →
                </button>
              </div>
              <div className="h-2.5 w-full rounded-full bg-slate-100 dark:bg-[#1E2230] overflow-hidden flex">
                {agingBuckets.list.map((b) => {
                  const pct =
                    agingBuckets.totalAmount > 0 ? (b.amount / agingBuckets.totalAmount) * 100 : 0;
                  if (pct <= 0) return null;
                  return (
                    <div
                      key={b.label}
                      style={{ width: `${pct}%` }}
                      className={`${b.color} h-full`}
                      title={`${b.label}: ${formatIDR(b.amount)}`}
                    />
                  );
                })}
              </div>
              <div className="grid grid-cols-2 sm:grid-cols-5 gap-3 pt-1">
                {agingBuckets.list.map((b) => (
                  <div key={b.label} className="space-y-0.5">
                    <div className="flex items-center gap-1.5 text-[11px] text-slate-500">
                      <span className={`w-2 h-2 rounded-full ${b.color}`} />
                      <span className="truncate">{b.label}</span>
                    </div>
                    <div className="font-mono text-xs font-semibold tabular-nums">
                      {formatCompactIDR(b.amount)}
                    </div>
                    <div className="text-[10px] text-slate-400">{b.count} acct(s)</div>
                  </div>
                ))}
              </div>
            </div>

            <div className="lg:col-span-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 flex flex-col justify-between space-y-4">
              <div>
                <h2 className="text-sm font-semibold text-[#111827] dark:text-white">
                  Servicing &amp; Compliance
                </h2>
                <p className="text-xs text-slate-500">OJK 100% cap &amp; double-entry GL status</p>
              </div>
              <div className="space-y-3 text-xs">
                <div>
                  <div className="flex justify-between mb-1">
                    <span className="text-slate-500">Collection Progress</span>
                    <span className="font-mono font-semibold tabular-nums">{collectionRate}%</span>
                  </div>
                  <div className="h-1.5 rounded-full bg-slate-100 dark:bg-[#1E2230] overflow-hidden">
                    <div
                      className="h-full bg-emerald-600 rounded-full"
                      style={{ width: `${collectionRate}%` }}
                    />
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-3 pt-2 border-t border-slate-100 dark:border-[#1E2230]">
                  <div>
                    <div className="text-[11px] text-slate-500">GL Journals</div>
                    <div className="font-mono text-sm font-semibold mt-0.5">{journals.length}</div>
                  </div>
                  <div>
                    <div className="text-[11px] text-slate-500">OJK Cap Alerts</div>
                    <div className="font-mono text-sm font-semibold mt-0.5">{ojkCapCount}</div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Exception Queue Strip */}
          {delinquentAccounts.length > 0 && (
            <div className="rounded-lg border border-amber-200 dark:border-amber-500/30 bg-amber-50/70 dark:bg-amber-950/20 px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div className="flex items-center gap-2.5 text-xs">
                <AlertTriangle className="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0" />
                <span className="font-semibold text-amber-900 dark:text-amber-200">
                  {portfolio.overdueCount} delinquent account(s) require attention
                </span>
              </div>
              <div className="flex items-center gap-2">
                {delinquentAccounts.slice(0, 2).map((acc) => (
                  <button
                    key={acc.id}
                    onClick={() => openAccountDetail(acc.id)}
                    className="px-2.5 py-1 rounded-md bg-white dark:bg-[#11131A] border border-amber-300 dark:border-amber-500/40 text-[11px] font-mono font-medium text-amber-900 dark:text-amber-200"
                  >
                    {acc.accountNumber} ({acc.daysPastDue}d) →
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* Credit Accounts Quick Table */}
          <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
            <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between">
              <h3 className="text-sm font-semibold text-[#111827] dark:text-white">
                Credit Accounts
              </h3>
              <button
                onClick={() => {
                  onSelectAccount(null);
                  setLoansSubTab('accounts');
                  onSelectTab('loans');
                }}
                className="text-xs font-medium text-[#2563EB] dark:text-blue-400 hover:underline"
              >
                View all ({accounts.length}) →
              </button>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
                  <tr>
                    <th className="px-4 py-2.5">Borrower / Account</th>
                    <th className="px-4 py-2.5">Product</th>
                    <th className="px-4 py-2.5 text-right">Principal</th>
                    <th className="px-4 py-2.5 text-right">Outstanding</th>
                    <th className="px-4 py-2.5 text-center">DPD</th>
                    <th className="px-4 py-2.5 text-right">Status</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                  {accounts.map((acc) => {
                    const t = getAccountTotals(acc);
                    return (
                      <tr
                        key={acc.id}
                        onClick={() => openAccountDetail(acc.id)}
                        className="cursor-pointer hover:bg-[#F7F8FA] dark:hover:bg-[#151822] transition-colors"
                      >
                        <td className="px-4 py-2.5">
                          <div className="font-medium text-[#0F172A] dark:text-white">
                            {acc.borrowerName}
                          </div>
                          <div className="font-mono text-[11px] text-slate-400">
                            {acc.accountNumber}
                          </div>
                        </td>
                        <td className="px-4 py-2.5">
                          <div>{acc.productName}</div>
                          <div className="font-mono text-[10px] text-slate-400">
                            {acc.structure} · {acc.annualInterestRate}% p.a.
                          </div>
                        </td>
                        <td className="px-4 py-2.5 text-right font-mono tabular-nums">
                          {formatIDR(acc.principalAmount)}
                        </td>
                        <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                          {acc.status === 'PENDING' ? '—' : formatIDR(t.totalOutstanding)}
                        </td>
                        <td className="px-4 py-2.5 text-center font-mono">
                          {acc.daysPastDue > 0 ? (
                            <span className="text-rose-600 font-semibold">{acc.daysPastDue}d</span>
                          ) : (
                            <span className="text-slate-400">0d</span>
                          )}
                        </td>
                        <td className="px-4 py-2.5 text-right">
                          <StatusBadge status={acc.status} />
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* ==================== 2. LOANS & SERVICING ==================== */}
      {activeTab === 'loans' && (
        selectedAccount ? (
          <LoanDetailPage
            key={selectedAccount.id}
            account={selectedAccount}
            userRole={engineConfig.authUser?.role}
            transactions={transactions}
            statements={statements}
            journals={journals}
            onBack={() => onSelectAccount(null)}
            onDisburse={onDisburse}
            onRecordPayment={onRecordPayment}
            onReversePayment={onReversePayment}
            onToggleFreeze={onToggleFreeze}
            onEarlySettle={onEarlySettle}
            onRestructure={onRestructure}
            onWriteOff={onWriteOff}
            onAuthorizeDrawdown={onAuthorizeDrawdown}
            onSettleDrawdown={onSettleDrawdown}
          />
        ) : (
          <div className="space-y-5">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div>
                <h1 className="text-xl font-semibold text-[#111827] dark:text-white">
                  Loans &amp; Servicing
                </h1>
              </div>
              {canOperate && (
                <button
                  onClick={onOpenNewAccount}
                  className="inline-flex items-center gap-1.5 h-8 px-3 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white text-xs font-medium"
                >
                  <Plus className="w-3.5 h-3.5" />
                  New Loan
                </button>
              )}
            </div>

            <SubTabBar
              active={loansSubTab}
              onChange={(id) => setLoansSubTab(id as typeof loansSubTab)}
              tabs={[
                { id: 'accounts', label: 'Credit Accounts', count: accounts.length },
                { id: 'payments', label: 'Payments & Waterfall', count: allPayments.length },
                { id: 'transactions', label: 'Transactions', count: transactions.length },
                { id: 'statements', label: 'Billing Statements', count: statements.length },
              ]}
            />

            {loansSubTab === 'accounts' && (
              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
                <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230] flex flex-wrap items-center justify-between gap-3">
                  <div className="flex flex-wrap items-center gap-1">
                    {(['ALL', 'PENDING', 'ACTIVE', 'OVERDUE', 'FROZEN', 'CLOSED'] as const).map(
                      (st) => (
                        <button
                          key={st}
                          onClick={() => onStatusFilterChange(st)}
                          className={`px-2.5 py-1 rounded-md text-[11px] font-medium transition-colors ${
                            statusFilter === st
                              ? 'bg-[#111827] dark:bg-white text-white dark:text-[#111827]'
                              : 'text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-[#181C27]'
                          }`}
                        >
                          {st}
                        </button>
                      )
                    )}
                  </div>
                  <div className="relative w-64">
                    <Search className="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2" />
                    <input
                      value={searchQuery}
                      onChange={(e) => onSearchChange(e.target.value)}
                      placeholder="Filter borrower or ID..."
                      className="w-full h-8 pl-8 pr-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] text-xs focus:outline-none focus:border-[#2563EB]"
                    />
                  </div>
                </div>
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
                      <tr>
                        <th className="px-4 py-2.5">Account</th>
                        <th className="px-4 py-2.5">Borrower</th>
                        <th className="px-4 py-2.5">Product</th>
                        <th className="px-4 py-2.5 text-right">Principal</th>
                        <th className="px-4 py-2.5 text-right">Outstanding</th>
                        <th className="px-4 py-2.5 text-center">DPD</th>
                        <th className="px-4 py-2.5 text-right">Status</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                      {filteredAccounts.map((acc) => {
                        const t = getAccountTotals(acc);
                        return (
                          <tr
                            key={acc.id}
                            onClick={() => openAccountDetail(acc.id)}
                            className="cursor-pointer hover:bg-[#F7F8FA] dark:hover:bg-[#151822] transition-colors"
                          >
                            <td className="px-4 py-2.5 font-mono font-medium text-[#2563EB] dark:text-blue-400">
                              {acc.accountNumber}
                            </td>
                            <td className="px-4 py-2.5">
                              <div className="font-medium">{acc.borrowerName}</div>
                              <div className="text-[11px] text-slate-400">{acc.borrowerEmail}</div>
                            </td>
                            <td className="px-4 py-2.5">
                              <div>{acc.productName}</div>
                              <div className="font-mono text-[10px] text-slate-400">
                                {acc.structure} · {acc.tenorMonths}m
                              </div>
                            </td>
                            <td className="px-4 py-2.5 text-right font-mono tabular-nums">
                              {formatIDR(acc.principalAmount)}
                            </td>
                            <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                              {acc.status === 'PENDING' ? '—' : formatIDR(t.totalOutstanding)}
                            </td>
                            <td className="px-4 py-2.5 text-center font-mono">
                              {acc.daysPastDue > 0 ? `${acc.daysPastDue}d` : '0d'}
                            </td>
                            <td className="px-4 py-2.5 text-right">
                              <StatusBadge status={acc.status} />
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {loansSubTab === 'payments' && (
              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] tracking-wider border-b border-[#E5E7EB] dark:border-[#1E2230]">
                      <tr>
                        <th className="px-4 py-2.5">Date / Ref</th>
                        <th className="px-4 py-2.5">Account</th>
                        <th className="px-4 py-2.5 text-right">Amount</th>
                        <th className="px-4 py-2.5 text-right">Penalty</th>
                        <th className="px-4 py-2.5 text-right">Fee</th>
                        <th className="px-4 py-2.5 text-right">Interest</th>
                        <th className="px-4 py-2.5 text-right">Principal</th>
                        <th className="px-4 py-2.5 text-right">Action</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230] font-mono tabular-nums">
                      {allPayments.map((p) => (
                        <tr key={p.id}>
                          <td className="px-4 py-2.5">
                            <div>{p.paidAt}</div>
                            <div className="text-[10px] text-slate-400">{p.reference}</div>
                          </td>
                          <td className="px-4 py-2.5 font-sans">
                            <button
                              onClick={() => openAccountDetail(p.accountId)}
                              className="font-medium text-[#2563EB] dark:text-blue-400 hover:underline text-left"
                            >
                              {p.borrowerName}
                            </button>
                            <div className="font-mono text-[10px] text-slate-400">
                              {p.accountNumber}
                            </div>
                          </td>
                          <td className="px-4 py-2.5 text-right font-semibold">
                            {formatIDR(p.amount)}
                          </td>
                          <td className="px-4 py-2.5 text-right text-rose-600">
                            {p.allocation.penalty > 0 ? formatIDR(p.allocation.penalty) : '—'}
                          </td>
                          <td className="px-4 py-2.5 text-right text-amber-600">
                            {p.allocation.fee > 0 ? formatIDR(p.allocation.fee) : '—'}
                          </td>
                          <td className="px-4 py-2.5 text-right text-[#2563EB]">
                            {p.allocation.interest > 0 ? formatIDR(p.allocation.interest) : '—'}
                          </td>
                          <td className="px-4 py-2.5 text-right text-emerald-600">
                            {p.allocation.principal > 0 ? formatIDR(p.allocation.principal) : '—'}
                          </td>
                          <td className="px-4 py-2.5 text-right font-sans">
                            {p.reversed ? (
                              <span className="text-[10px] text-slate-400 font-semibold">
                                REVERSED
                              </span>
                            ) : (
                              <button
                                onClick={() => onReversePayment(p.accountId, p.id)}
                                className="px-2 py-1 rounded border border-[#E5E7EB] dark:border-[#1E2230] text-[11px] text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                              >
                                Reverse
                              </button>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {loansSubTab === 'transactions' && (
              <TransactionsView
                accounts={accounts}
                transactions={transactions}
                onCreateTransaction={onCreateTransaction}
                onSelectAccount={openAccountDetail}
              />
            )}

            {loansSubTab === 'statements' && (
              <StatementsView statements={statements} onSelectAccount={openAccountDetail} />
            )}
          </div>
        )
      )}

      {/* ==================== 3. COLLECTIONS ==================== */}
      {activeTab === 'collections' && (
        <div className="space-y-5">
          <div>
            <h1 className="text-xl font-semibold text-[#111827] dark:text-white">Collections</h1>
          </div>

          <SubTabBar
            active={collectionsSubTab}
            onChange={(id) => setCollectionsSubTab(id as typeof collectionsSubTab)}
            tabs={[
              { id: 'queue', label: 'Delinquency Queue', count: delinquentAccounts.length },
              { id: 'cases', label: 'Collection Cases & Actions', count: collectionCases.length },
            ]}
          />

          {collectionsSubTab === 'queue' && (
            <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
              <table className="w-full text-left text-xs">
                <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] border-b border-[#E5E7EB] dark:border-[#1E2230]">
                  <tr>
                    <th className="px-4 py-2.5">Borrower / Account</th>
                    <th className="px-4 py-2.5 text-center">DPD</th>
                    <th className="px-4 py-2.5 text-right">Outstanding</th>
                    <th className="px-4 py-2.5 text-right">Penalty</th>
                    <th className="px-4 py-2.5 text-right">Status</th>
                    <th className="px-4 py-2.5 text-right">Actions</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                  {delinquentAccounts.map((acc) => {
                    const t = getAccountTotals(acc);
                    return (
                      <tr key={acc.id}>
                        <td className="px-4 py-2.5">
                          <div className="font-medium">{acc.borrowerName}</div>
                          <div className="font-mono text-[10px] text-slate-400">
                            {acc.accountNumber}
                          </div>
                        </td>
                        <td className="px-4 py-2.5 text-center font-mono font-semibold text-rose-600">
                          {acc.daysPastDue}d
                        </td>
                        <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                          {formatIDR(t.totalOutstanding)}
                        </td>
                        <td className="px-4 py-2.5 text-right font-mono text-rose-600 tabular-nums">
                          {formatIDR(t.outstandingPenalty)}
                        </td>
                        <td className="px-4 py-2.5 text-right">
                          <StatusBadge status={acc.status} />
                        </td>
                        <td className="px-4 py-2.5 text-right space-x-1.5">
                          <button
                            onClick={() => openAccountDetail(acc.id)}
                            className="px-2.5 py-1 rounded bg-[#111827] dark:bg-white dark:text-[#111827] text-white text-[11px] font-medium"
                          >
                            Inspect
                          </button>
                          <button
                            onClick={() => onToggleFreeze(acc.id)}
                            className="px-2.5 py-1 rounded border border-[#E5E7EB] dark:border-[#1E2230] text-[11px]"
                          >
                            {acc.status === 'FROZEN' ? 'Unfreeze' : 'Freeze'}
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                  {delinquentAccounts.length === 0 && (
                    <tr>
                      <td colSpan={6} className="px-4 py-10 text-center text-slate-400">
                        No delinquent accounts. Use +30d EOD in the top bar to simulate overdue accounts.
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          )}

          {collectionsSubTab === 'cases' && (
            <CollectionsView
              accounts={accounts}
              cases={collectionCases}
              onCreateCase={onCreateCollectionCase}
              onAddAction={onAddCollectionAction}
              onSelectAccount={openAccountDetail}
            />
          )}
        </div>
      )}

      {/* ==================== 4. ACCOUNTING & FUNDING ==================== */}
      {activeTab === 'accounting' && (
        <div className="space-y-5">
          <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-2">
            <div>
              <h1 className="text-xl font-semibold text-[#111827] dark:text-white">
                Accounting &amp; Funding
              </h1>
            </div>
            <div className="font-mono text-xs font-semibold text-emerald-700 dark:text-emerald-400">
              Σ DR {formatIDR(portfolio.totalDebits)} === Σ CR {formatIDR(portfolio.totalCredits)}
            </div>
          </div>

          <SubTabBar
            active={accountingSubTab}
            onChange={(id) => setAccountingSubTab(id as typeof accountingSubTab)}
            tabs={[
              { id: 'ledger', label: 'General Ledger & Trial Balance', count: journals.length },
              { id: 'funding', label: 'Funding Sources', count: fundingSources.length },
            ]}
          />

          {accountingSubTab === 'ledger' && (
            <div className="space-y-5">
              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
                <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230]">
                  <h2 className="text-sm font-semibold">Trial Balance by GL Account</h2>
                </div>
                <table className="w-full text-left text-xs font-mono tabular-nums">
                  <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] border-b border-[#E5E7EB] dark:border-[#1E2230]">
                    <tr>
                      <th className="px-4 py-2.5 font-sans">GL Account</th>
                      <th className="px-4 py-2.5 text-right">Total Debit</th>
                      <th className="px-4 py-2.5 text-right">Total Credit</th>
                      <th className="px-4 py-2.5 text-right">Net Movement</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                    {trialBalance.map((row) => (
                      <tr key={row.glAccount}>
                        <td className="px-4 py-2">{row.glAccount}</td>
                        <td className="px-4 py-2 text-right">
                          {row.debit > 0 ? formatIDR(row.debit) : '—'}
                        </td>
                        <td className="px-4 py-2 text-right">
                          {row.credit > 0 ? formatIDR(row.credit) : '—'}
                        </td>
                        <td className="px-4 py-2 text-right font-semibold">
                          {formatIDR(row.debit - row.credit)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
                <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230]">
                  <h2 className="text-sm font-semibold">Journal Entries ({journals.length})</h2>
                </div>
                <div className="divide-y divide-[#E5E7EB] dark:divide-[#1E2230]">
                  {journals.map((j) => (
                    <div key={j.id} className="p-4 space-y-2 text-xs">
                      <div className="flex flex-wrap justify-between gap-2">
                        <div className="flex items-center gap-2">
                          <span className="font-mono font-semibold">{j.id}</span>
                          <span className="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#181C27] font-mono text-[10px]">
                            {j.eventType}
                          </span>
                          <span className="text-slate-500">{j.description}</span>
                        </div>
                        <span className="font-mono text-[11px] text-slate-400">
                          {j.businessDate}
                        </span>
                      </div>
                      <div className="border border-slate-100 dark:border-[#1E2230] rounded divide-y divide-slate-100 dark:divide-[#1E2230] font-mono">
                        {j.lines.map((line, i) => (
                          <div key={i} className="px-3 py-1.5 flex justify-between">
                            <span className="text-slate-600 dark:text-slate-400">
                              {line.glAccount}
                            </span>
                            <span className={line.debit > 0 ? 'text-emerald-700 dark:text-emerald-400' : ''}>
                              {line.debit > 0
                                ? `DR ${formatIDR(line.debit)}`
                                : `CR ${formatIDR(line.credit)}`}
                            </span>
                          </div>
                        ))}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}

          {accountingSubTab === 'funding' && (
            <div className="space-y-5">
              <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-[#E5E7EB] dark:divide-[#1E2230]">
                <div className="p-4">
                  <div className="text-[11px] uppercase tracking-wider text-slate-500">
                    Total Facility Limit
                  </div>
                  <div className="font-mono text-lg font-semibold mt-1">
                    {formatIDR(totalFacility)}
                  </div>
                </div>
                <div className="p-4">
                  <div className="text-[11px] uppercase tracking-wider text-slate-500">
                    Utilized Principal
                  </div>
                  <div className="font-mono text-lg font-semibold mt-1">
                    {formatIDR(portfolio.totalPrincipalDisbursed)} ({facilityUtilization}%)
                  </div>
                </div>
                <div className="p-4">
                  <div className="text-[11px] uppercase tracking-wider text-slate-500">
                    Available Headroom
                  </div>
                  <div className="font-mono text-lg font-semibold mt-1 text-emerald-700 dark:text-emerald-400">
                    {formatIDR(availableFacility)}
                  </div>
                </div>
              </div>

              <div className="grid lg:grid-cols-12 gap-5">
                <div className="lg:col-span-7 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-[#F7F8FA] dark:bg-[#151822] text-slate-500 uppercase text-[10px] border-b border-[#E5E7EB] dark:border-[#1E2230]">
                      <tr>
                        <th className="px-4 py-2.5">Facility Name</th>
                        <th className="px-4 py-2.5">Type</th>
                        <th className="px-4 py-2.5 text-right">Limit</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-[#1E2230]">
                      {fundingSources.map((fs) => (
                        <tr key={fs.id}>
                          <td className="px-4 py-2.5">
                            <div className="font-medium">{fs.name}</div>
                            <div className="font-mono text-[10px] text-slate-400">{fs.id}</div>
                          </td>
                          <td className="px-4 py-2.5 font-mono text-[10px]">{fs.type}</td>
                          <td className="px-4 py-2.5 text-right font-mono font-semibold tabular-nums">
                            {formatIDR(fs.totalFacilityLimit)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>

                {isAdmin && (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    if (!fundName.trim()) return;
                    onCreateFundingSource({
                      name: fundName.trim(),
                      type: fundType,
                      currencyCode: 'IDR',
                      totalFacilityLimit: Number(fundLimit) || 100_000_000,
                    });
                    setFundName('');
                  }}
                  className="lg:col-span-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3.5 text-xs h-fit"
                >
                  <h2 className="text-sm font-semibold">Register Funding Source</h2>
                  <input
                    required
                    value={fundName}
                    onChange={(e) => setFundName(e.target.value)}
                    placeholder="Facility name (e.g. Bank Mandiri Line B)"
                    className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822]"
                  />
                  <div className="grid grid-cols-2 gap-3">
                    <select
                      value={fundType}
                      onChange={(e) => setFundType(e.target.value as FundingSource['type'])}
                      className="h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822]"
                    >
                      <option value="BANK_FACILITY">BANK_FACILITY</option>
                      <option value="OWN_CAPITAL">OWN_CAPITAL</option>
                      <option value="INSTITUTIONAL_POOL">INSTITUTIONAL_POOL</option>
                    </select>
                    <input
                      type="number"
                      required
                      value={fundLimit}
                      onChange={(e) => setFundLimit(e.target.value)}
                      className="h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                    />
                  </div>
                  <button
                    type="submit"
                    className="w-full h-8 rounded-md bg-[#111827] dark:bg-white dark:text-[#111827] text-white font-medium"
                  >
                    Register Facility
                  </button>
                </form>
                )}
              </div>
            </div>
          )}
        </div>
      )}

      {/* ==================== 5. PRODUCTS ==================== */}
      {activeTab === 'products' && (
        <div className="space-y-5">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <h1 className="text-xl font-semibold text-[#111827] dark:text-white">Products</h1>
            </div>
            {productsSubTab === 'catalog' && canOperate && (
              <button
                onClick={onOpenNewProduct}
                className="inline-flex items-center gap-1.5 h-8 px-3 rounded-md bg-[#111827] dark:bg-white dark:text-[#111827] text-white text-xs font-medium"
              >
                <Plus className="w-3.5 h-3.5" />
                New Product
              </button>
            )}
          </div>

          <SubTabBar
            active={productsSubTab}
            onChange={(id) => setProductsSubTab(id as typeof productsSubTab)}
            tabs={[
              { id: 'catalog', label: 'Credit Products', count: products.length },
              { id: 'simulator', label: 'Loan Simulator' },
            ]}
          />

          {productsSubTab === 'catalog' && (
            <div className="rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                  <thead>
                    <tr className="border-b border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#0C0E14] text-[10px] font-mono uppercase tracking-[0.08em] text-slate-500">
                      <th className="py-2.5 px-4 font-semibold">Product</th>
                      <th className="py-2.5 px-4 font-semibold">Structure</th>
                      <th className="py-2.5 px-4 font-semibold text-right">Interest Rate</th>
                      <th className="py-2.5 px-4 font-semibold text-right">Tenor</th>
                      <th className="py-2.5 px-4 font-semibold text-right">Fee / Penalty</th>
                      <th className="py-2.5 px-4 font-semibold text-right">Cost Cap</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#E5E7EB]/80 dark:divide-[#1E2230] text-xs">
                    {products.length === 0 ? (
                      <tr>
                        <td colSpan={6} className="py-10 px-4 text-center text-slate-500">
                          No credit products configured for this tenant.
                        </td>
                      </tr>
                    ) : (
                      products.map((p) => (
                        <tr
                          key={p.id}
                          className="hover:bg-[#F7F8FA]/80 dark:hover:bg-[#151822]/80 transition-colors"
                        >
                          <td className="py-3.5 px-4">
                            <div className="font-semibold text-[#0F172A] dark:text-white leading-snug">
                              {p.name}
                            </div>
                            <div className="font-mono text-[11px] text-slate-500 mt-0.5">
                              {p.id}
                            </div>
                          </td>
                          <td className="py-3.5 px-4">
                            <span className="font-mono text-[11px] text-[#0F172A] dark:text-slate-200">
                              {p.structure === 'INSTALLMENT'
                                ? 'INSTALLMENT_BASED'
                                : p.structure === 'BULLET'
                                ? 'BULLET_REPAYMENT'
                                : p.structure}
                            </span>
                            <div className="font-mono text-[10px] text-slate-500 mt-0.5">
                              {p.interestMethod === 'DECLINING' ? 'DECLINING_BALANCE' : 'FLAT'}
                            </div>
                          </td>
                          <td className="py-3.5 px-4 text-right font-mono tabular-nums font-semibold text-[#0F172A] dark:text-white">
                            {p.annualInterestRate}% p.a.
                          </td>
                          <td className="py-3.5 px-4 text-right font-mono tabular-nums text-slate-600 dark:text-slate-300">
                            {p.defaultTenorMonths} mo
                          </td>
                          <td className="py-3.5 px-4 text-right font-mono tabular-nums text-slate-600 dark:text-slate-300">
                            {p.adminFeeRate}% · {p.dailyPenaltyRate}%/d
                          </td>
                          <td className="py-3.5 px-4 text-right font-mono text-[11px]">
                            {p.ojkCapEnabled ? (
                              <span className="text-emerald-700 dark:text-emerald-400 font-medium">
                                100% Cap
                              </span>
                            ) : (
                              <span className="text-slate-400">Off</span>
                            )}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {productsSubTab === 'simulator' && (
            <SimulatorView businessDate={businessDate} onSimulateLog={onSimulateLog} />
          )}
        </div>
      )}

      {/* ==================== 6. SETTINGS & API ==================== */}
      {activeTab === 'settings' && (
        <div className="space-y-5">
          <div>
            <h1 className="text-xl font-semibold text-[#111827] dark:text-white">
              Settings &amp; API
            </h1>
          </div>

          <SubTabBar
            active={settingsSubTab}
            onChange={(id) => setSettingsSubTab(id as typeof settingsSubTab)}
            tabs={[
              { id: 'companies', label: 'Companies (Tenants)', count: companies.length },
              { id: 'webhooks', label: 'Webhooks & API Logs', count: apiLogs.length },
            ]}
          />

          {settingsSubTab === 'companies' && (
            <CompaniesView
              companies={companies}
              engineConfig={engineConfig}
              onSelectCompany={(companyId) =>
                onChangeEngineConfig({ ...engineConfig, companyId })
              }
              onCreateCompany={onCreateCompany}
            />
          )}

          {settingsSubTab === 'webhooks' && (
            <WebhooksApiView
              webhooks={webhooks}
              apiLogs={apiLogs}
              engineConfig={engineConfig}
              healthStatus={healthStatus}
              onChangeEngineConfig={onChangeEngineConfig}
              onCheckCoreHealth={onCheckCoreHealth}
              onSyncLiveCore={onSyncLiveCore}
              onLogin={onLogin}
              onLogout={onLogout}
              onRegisterOperator={onRegisterOperator}
              onRegisterWebhook={onRegisterWebhook}
              onClearApiLogs={onClearApiLogs}
            />
          )}
        </div>
      )}
    </main>
  );
};
