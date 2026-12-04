import React, { useEffect, useMemo, useState } from 'react';
import { CreditCard, X } from 'lucide-react';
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
  InterestMethod,
  JournalEntry,
  Product,
  RepaymentStructure,
  WebhookSubscription,
} from './types/lending';
import {
  applyPaymentToAccount,
  createInitialSeed,
  generateSchedules,
  getAccountTotals,
  runEodForAccounts,
} from './engine/sandboxEngine';
import { addDays, formatIDR, uid, uuidV4 } from './utils/format';
import { percentToFraction } from './utils/money';
import { LandingView } from './components/LandingView';
import { LoginPage } from './components/LoginPage';
import { ApiInspectorDrawer } from './components/ApiInspectorDrawer';
import { ConsoleSidebar, ConsoleTabId, ROLE_ALLOWED_TABS } from './components/ConsoleSidebar';
import { ConsoleTopbar } from './components/ConsoleTopbar';
import { ConsoleWorkspace } from './components/ConsoleWorkspace';
import {
  buildCreateProductPayload,
  buildOriginateAccountPayload,
  buildRecordPaymentPayload,
  syncLiveCoreData,
} from './services/coreApiClient';

type ConsoleTab = ConsoleTabId;

// The console opens on today's date (local time), so day counts match the live engine.
const INITIAL_DATE = (() => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
})();

export default function App() {
  const [view, setView] = useState<'landing' | 'console'>(() => {
    try {
      const saved = sessionStorage.getItem('le_auth_session');
      if (saved && JSON.parse(saved)?.authUser) return 'console';
    } catch {
      // ignore
    }
    return 'landing';
  });
  const [activeTab, setActiveTab] = useState<ConsoleTab>('dashboard');
  const [darkMode, setDarkMode] = useState(false);
  const [healthStatus, setHealthStatus] = useState<'idle' | 'checking' | 'ok' | 'error'>('idle');

  const [businessDate, setBusinessDate] = useState(INITIAL_DATE);
  const initialSeed = useMemo(() => createInitialSeed(INITIAL_DATE), []);
  const [products, setProducts] = useState<Product[]>(initialSeed.products);
  const [accounts, setAccounts] = useState<CreditAccount[]>(initialSeed.accounts);
  const [journals, setJournals] = useState<JournalEntry[]>(initialSeed.journals);
  const [fundingSources, setFundingSources] = useState<FundingSource[]>([
    {
      id: 'fund-001',
      name: 'PT Nusantara Capital — Own Balance Sheet',
      type: 'OWN_CAPITAL',
      currencyCode: 'IDR',
      totalFacilityLimit: 250_000_000,
      createdAt: INITIAL_DATE,
    },
    {
      id: 'fund-002',
      name: 'Bank Institutional Channeling Line A',
      type: 'BANK_FACILITY',
      currencyCode: 'IDR',
      totalFacilityLimit: 500_000_000,
      createdAt: INITIAL_DATE,
    },
  ]);
  const [companies, setCompanies] = useState<CompanyTenant[]>([
    {
      id: '00000000-0000-0000-0000-000000000001',
      name: 'LendingEngine Demo Corp',
      status: 'ACTIVE',
      createdAt: INITIAL_DATE,
    },
  ]);
  const [webhooks, setWebhooks] = useState<WebhookSubscription[]>([]);
  const [transactions, setTransactions] = useState<AccountTransaction[]>(() => {
    const seeded: AccountTransaction[] = [];
    for (const acc of initialSeed.accounts) {
      if (acc.status !== 'PENDING') {
        seeded.push({
          id: `tx-disb-${acc.id}`,
          accountId: acc.id,
          accountNumber: acc.accountNumber,
          borrowerName: acc.borrowerName,
          type: 'DISBURSEMENT',
          amount: acc.principalAmount,
          currencyCode: 'IDR',
          description: `Loan disbursement — ${acc.productName}`,
          createdAt: acc.disbursedAt || INITIAL_DATE,
        });
      }
      for (const p of acc.payments) {
        seeded.push({
          id: `tx-pay-${p.id}`,
          accountId: acc.id,
          accountNumber: acc.accountNumber,
          borrowerName: acc.borrowerName,
          type: 'REPAYMENT',
          amount: p.amount,
          currencyCode: 'IDR',
          description: `Repayment ${p.reference}`,
          createdAt: p.paidAt,
        });
      }
    }
    return seeded;
  });

  const [collectionCases, setCollectionCases] = useState<CollectionCase[]>(() => {
    return initialSeed.accounts
      .filter((a) => a.status === 'OVERDUE' || a.daysPastDue > 0)
      .map((a, idx) => ({
        id: `COL-00${idx + 1}`,
        accountId: a.id,
        accountNumber: a.accountNumber,
        borrowerName: a.borrowerName,
        daysPastDue: a.daysPastDue,
        totalDue: getAccountTotals(a).totalOutstanding,
        assignedAgent: 'Rina Kusuma (Desk A)',
        status: 'IN_PROGRESS',
        createdAt: INITIAL_DATE,
        actions: [
          {
            id: `act-init-${idx + 1}`,
            caseId: `COL-00${idx + 1}`,
            actionType: 'WHATSAPP',
            outcome: 'CONTACTED',
            notes: 'Sent automated overdue reminder + virtual account payment link.',
            createdAt: INITIAL_DATE,
          },
        ],
      }));
  });

  const billingStatements = useMemo<BillingStatement[]>(() => {
    return accounts
      .filter((a) => a.status !== 'PENDING')
      .map((a, idx) => {
        const t = getAccountTotals(a);
        const minPay = Math.round(t.totalOutstanding * 0.1);
        return {
          id: `STMT-${String(idx + 1).padStart(3, '0')}`,
          accountId: a.id,
          accountNumber: a.accountNumber,
          borrowerName: a.borrowerName,
          cycleStart: addDays(businessDate, -30),
          cycleEnd: businessDate,
          dueDate: addDays(businessDate, 15),
          statementBalance: t.totalOutstanding,
          minimumPayment: minPay,
          paidAmount: t.totalPaid,
          status: t.totalOutstanding <= 0 ? 'PAID' : a.daysPastDue > 0 ? 'OVERDUE' : 'OPEN',
        };
      });
  }, [accounts, businessDate]);

  const [selectedAccountId, setSelectedAccountId] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<'ALL' | AccountStatus>('ALL');

  const [inspectorOpen, setInspectorOpen] = useState(false);
  const [apiLogs, setApiLogs] = useState<ApiLogEntry[]>([]);
  const [engineConfig, setEngineConfig] = useState<EngineConfig>(() => {
    try {
      const saved = sessionStorage.getItem('le_auth_session');
      if (saved) {
        const parsed = JSON.parse(saved) as Partial<EngineConfig>;
        return {
          baseUrl: '',
          companyId: '00000000-0000-0000-0000-000000000001',
          authUser: null,
          ...parsed,
          mode: 'LIVE_API',
        };
      }
    } catch {
      // ignore storage errors
    }
    return {
      mode: 'LIVE_API',
      baseUrl: '',
      companyId: '00000000-0000-0000-0000-000000000001',
      authToken: undefined,
      authUser: null,
    };
  });

  const [showNewAccountModal, setShowNewAccountModal] = useState(false);
  const [showNewProductModal, setShowNewProductModal] = useState(false);
  const [toast, setToast] = useState<string | null>(null);

  // New Account Form State
  const [newBorrowerName, setNewBorrowerName] = useState('');
  const [newBorrowerEmail, setNewBorrowerEmail] = useState('');
  const [newAccProductId, setNewAccProductId] = useState(initialSeed.products[0].id);
  const [newAccPrincipal, setNewAccPrincipal] = useState('12000000');
  const [newAccTenor, setNewAccTenor] = useState('6');

  // New Product Form State
  const [prodName, setProdName] = useState('');
  const [prodCode, setProdCode] = useState('');
  const [prodStructure, setProdStructure] = useState<RepaymentStructure>('INSTALLMENT');
  const [prodMethod, setProdMethod] = useState<InterestMethod>('DECLINING');
  const [prodRate, setProdRate] = useState('22');
  const [prodFee, setProdFee] = useState('1.5');
  const [prodPenalty, setProdPenalty] = useState('0.4');
  const [prodTenor, setProdTenor] = useState('6');

  useEffect(() => {
    const root = document.documentElement;
    if (darkMode) root.classList.add('dark');
    else root.classList.remove('dark');
  }, [darkMode]);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => {
      setToast((prev) => (prev === msg ? null : prev));
    }, 3400);
  };

  const logApiCall = async (
    method: 'GET' | 'POST' | 'PATCH',
    path: string,
    requestBody: unknown,
    responsePreview: unknown
  ) => {
    const idempotencyKey = method !== 'GET' ? uuidV4() : undefined;
    const started = performance.now();
    let status = 200;

    let actualResponsePreview = responsePreview;
    if (engineConfig.mode === 'LIVE_API') {
      try {
        const res = await fetch(`${engineConfig.baseUrl.replace(/\/$/, '')}${path}`, {
          method,
          headers: {
            'Content-Type': 'application/json',
            'X-Company-Id': engineConfig.companyId,
            ...(engineConfig.authToken
              ? { Authorization: `Bearer ${engineConfig.authToken}` }
              : {}),
            ...(idempotencyKey ? { 'X-Idempotency-Key': idempotencyKey } : {}),
          },
          body: method !== 'GET' ? JSON.stringify(requestBody) : undefined,
        });
        status = res.status;
        try {
          actualResponsePreview = await res.json();
        } catch {
          // non-json response
        }
        if (res.status === 401) {
          notify('401 Unauthorized — Sign in first under Settings & API');
        } else if (res.status === 403) {
          notify(`403 Forbidden — Role ${engineConfig.authUser?.role || 'current'} not authorized`);
        } else if (res.status === 404) {
          notify('404 Not found — the record does not exist in this company');
        } else if (res.status === 409) {
          notify('409 — the same request is still being processed; wait and refresh');
        } else if (res.status === 422) {
          notify('422 — the engine refused the request; see the API log for the reason');
        }
      } catch {
        status = 0;
        actualResponsePreview = { error: 'Network error — unable to reach lending-engine-core' };
      }
    }

    const entry: ApiLogEntry = {
      id: uid('REQ'),
      timestamp: new Date().toISOString(),
      method,
      path,
      mode: engineConfig.mode,
      status,
      durationMs: Math.max(4, Math.round(performance.now() - started)),
      idempotencyKey,
      requestBody,
      responsePreview: actualResponsePreview,
    };
    setApiLogs((prev) => [entry, ...prev].slice(0, 50));
  };

  // Portfolio Metrics
  const portfolio = useMemo(() => {
    let totalPrincipalDisbursed = 0;
    let totalOutstanding = 0;
    let totalCollected = 0;
    let totalPenalty = 0;
    let overdueCount = 0;

    for (const acc of accounts) {
      if (acc.status !== 'PENDING') {
        totalPrincipalDisbursed += acc.principalAmount;
      }
      const t = getAccountTotals(acc);
      totalOutstanding += t.totalOutstanding;
      totalCollected += t.totalPaid;
      totalPenalty += t.outstandingPenalty;
      if (acc.status === 'OVERDUE' || acc.status === 'DEFAULT') {
        overdueCount += 1;
      }
    }

    const totalDebits = journals.reduce(
      (sum, j) => sum + j.lines.reduce((s, l) => s + l.debit, 0),
      0
    );
    const totalCredits = journals.reduce(
      (sum, j) => sum + j.lines.reduce((s, l) => s + l.credit, 0),
      0
    );

    return {
      totalPrincipalDisbursed,
      totalOutstanding,
      totalCollected,
      totalPenalty,
      overdueCount,
      totalDebits,
      totalCredits,
      ledgerBalanced: totalDebits === totalCredits,
    };
  }, [accounts, journals]);

  const selectedAccount = useMemo(
    () => accounts.find((a) => a.id === selectedAccountId) || null,
    [accounts, selectedAccountId]
  );

  const filteredAccounts = useMemo(() => {
    return accounts.filter((a) => {
      const matchStatus = statusFilter === 'ALL' || a.status === statusFilter;
      const q = searchQuery.trim().toLowerCase();
      const matchSearch =
        !q ||
        a.borrowerName.toLowerCase().includes(q) ||
        a.accountNumber.toLowerCase().includes(q) ||
        a.productName.toLowerCase().includes(q);
      return matchStatus && matchSearch;
    });
  }, [accounts, statusFilter, searchQuery]);

  const agingBuckets = useMemo(() => {
    const buckets = {
      current: { label: 'Current (0d)', count: 0, amount: 0, color: 'bg-emerald-500' },
      dpd1_30: { label: '1–30 DPD', count: 0, amount: 0, color: 'bg-amber-400' },
      dpd31_60: { label: '31–60 DPD', count: 0, amount: 0, color: 'bg-amber-600' },
      dpd61_90: { label: '61–90 DPD', count: 0, amount: 0, color: 'bg-orange-600' },
      dpd90plus: { label: '90+ Default', count: 0, amount: 0, color: 'bg-rose-600' },
    };
    for (const acc of accounts) {
      if (acc.status === 'PENDING' || acc.status === 'CLOSED') continue;
      const out = getAccountTotals(acc).totalOutstanding;
      if (acc.daysPastDue === 0) {
        buckets.current.count += 1;
        buckets.current.amount += out;
      } else if (acc.daysPastDue <= 30) {
        buckets.dpd1_30.count += 1;
        buckets.dpd1_30.amount += out;
      } else if (acc.daysPastDue <= 60) {
        buckets.dpd31_60.count += 1;
        buckets.dpd31_60.amount += out;
      } else if (acc.daysPastDue <= 90) {
        buckets.dpd61_90.count += 1;
        buckets.dpd61_90.amount += out;
      } else {
        buckets.dpd90plus.count += 1;
        buckets.dpd90plus.amount += out;
      }
    }
    const list = Object.values(buckets);
    const totalAmount = list.reduce((s, b) => s + b.amount, 0);
    return { list, totalAmount, ...buckets };
  }, [accounts]);

  const allPayments = useMemo(() => {
    return accounts
      .flatMap((acc) =>
        acc.payments.map((p) => ({
          ...p,
          accountNumber: acc.accountNumber,
          borrowerName: acc.borrowerName,
          productName: acc.productName,
        }))
      )
      .sort((a, b) => (a.paidAt < b.paidAt ? 1 : -1));
  }, [accounts]);

  const trialBalance = useMemo(() => {
    const map = new Map<string, { glAccount: string; debit: number; credit: number }>();
    for (const j of journals) {
      for (const line of j.lines) {
        const cur = map.get(line.glAccount) || { glAccount: line.glAccount, debit: 0, credit: 0 };
        cur.debit += line.debit;
        cur.credit += line.credit;
        map.set(line.glAccount, cur);
      }
    }
    return Array.from(map.values()).sort((a, b) => a.glAccount.localeCompare(b.glAccount));
  }, [journals]);

  const delinquentAccounts = useMemo(() => {
    return accounts.filter(
      (a) => a.daysPastDue > 0 || a.status === 'OVERDUE' || a.status === 'DEFAULT' || a.ojkCapHit
    );
  }, [accounts]);

  const handleCheckCoreHealth = async () => {
    setHealthStatus('checking');
    try {
      const res = await fetch(`${engineConfig.baseUrl.replace(/\/$/, '')}/health`);
      if (res.ok) {
        setHealthStatus('ok');
        notify('Connected to lending-engine-core (/health 200 OK)');
      } else {
        setHealthStatus('error');
        notify(`Core health returned HTTP ${res.status}`);
      }
    } catch {
      setHealthStatus('error');
      notify('Unable to reach lending-engine-core — check Docker or Base URL');
    }
  };

  const handleSyncLiveCore = async (overrideConfig?: EngineConfig) => {
    const cfg = overrideConfig || engineConfig;
    const res = await syncLiveCoreData(cfg);
    if (res.products && res.products.length > 0) setProducts(res.products);
    if (res.accounts) setAccounts(res.accounts);
    if (res.journals) setJournals(res.journals);
    if (res.collections) setCollectionCases(res.collections);

    if (res.errors.length > 0) {
      notify(`Partial sync (${res.errors.join(', ')})`);
    } else {
      notify(
        `Synced Live Core: ${res.products?.length ?? 0} products · ${res.accounts?.length ?? 0} accounts · ${res.journals?.length ?? 0} journals`
      );
    }
  };

  const handleLogin = async (
    email: string,
    password: string
  ): Promise<string | null> => {
    try {
      const res = await fetch(`${engineConfig.baseUrl.replace(/\/$/, '')}/api/v1/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      });
      const data = await res.json();
      if (!res.ok || !data.token) {
        const msg = data.error || `Login failed (HTTP ${res.status})`;
        notify(msg);
        return msg;
      }
      const nextCfg: EngineConfig = {
        ...engineConfig,
        mode: 'LIVE_API',
        companyId: data.user?.company_id || engineConfig.companyId,
        authToken: data.token,
        authUser: data.user,
      };
      setEngineConfig(nextCfg);
      const userRole = (data.user?.role || 'ADMIN') as AuthUser['role'];
      const allowed = ROLE_ALLOWED_TABS[userRole] || ROLE_ALLOWED_TABS.ADMIN;
      if (!allowed.includes(activeTab)) {
        setActiveTab('dashboard');
      }
      try {
        sessionStorage.setItem('le_auth_session', JSON.stringify(nextCfg));
      } catch {
        // ignore
      }
      setHealthStatus('ok');
      notify(`Signed in as ${data.user.name} (${data.user.role}) · Syncing Core API...`);
      await handleSyncLiveCore(nextCfg);
      return null;
    } catch {
      const msg = 'Unable to reach lending-engine-core — ensure the Core API server is running';
      notify(msg);
      return msg;
    }
  };

  const handleLogout = () => {
    if (engineConfig.mode === 'LIVE_API' && engineConfig.authToken) {
      fetch(`${engineConfig.baseUrl.replace(/\/$/, '')}/api/v1/auth/logout`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${engineConfig.authToken}`,
          'X-Company-Id': engineConfig.companyId,
        },
      }).catch(() => {});
    }
    try {
      sessionStorage.removeItem('le_auth_session');
    } catch {
      // ignore
    }
    setEngineConfig((prev) => ({
      ...prev,
      authToken: undefined,
      authUser: null,
    }));
    setSelectedAccountId(null);
    setAccounts(initialSeed.accounts);
    setProducts(initialSeed.products);
    setJournals(initialSeed.journals);
    setCollectionCases([]);
    setTransactions([]);
    setApiLogs([]);
    setActiveTab('dashboard');
    notify('Signed out — session cleared');
  };

  const guardRole = (action: 'WRITE' | 'ADMIN_ONLY' | 'RISK_ONLY' | 'DISBURSE'): boolean => {
    const role = engineConfig.authUser?.role;
    if (!role || role === 'ADMIN') return true;
    if (role === 'AUDITOR') {
      notify('403 Forbidden — AUDITOR role is read-only');
      return false;
    }
    if (action === 'ADMIN_ONLY') {
      notify(`403 Forbidden — ${role} role cannot perform admin actions`);
      return false;
    }
    if (role === 'OPS' && action === 'RISK_ONLY') {
      notify('403 Forbidden — OPS role cannot execute risk/write-off actions');
      return false;
    }
    if (role === 'RISK' && action === 'DISBURSE') {
      notify('403 Forbidden — RISK role cannot disburse loans');
      return false;
    }
    return true;
  };

  // --- Engine Operations ---
  const handleAdvanceTime = (days: number) => {
    const nextDate = addDays(businessDate, days);
    const { accounts: nextAccounts, newJournals } = runEodForAccounts(
      accounts,
      nextDate,
      days
    );
    setBusinessDate(nextDate);
    setAccounts(nextAccounts);
    if (newJournals.length > 0) {
      setJournals((prev) => [...newJournals, ...prev]);
    }
    logApiCall(
      'POST',
      '/api/v1/eod/calculate',
      { business_date: nextDate, days_advanced: days },
      {
        business_date: nextDate,
        accounts_processed: nextAccounts.length,
        penalty_journals_posted: newJournals.length,
      }
    );
    notify(
      `EOD batch ran for ${nextDate} (+${days}d) · ${newJournals.length} accrual journal(s) posted`
    );
  };

  const handleDisburse = (accountId: string) => {
    if (!guardRole('DISBURSE')) return;
    const target = accounts.find((a) => a.id === accountId);
    if (!target || target.status !== 'PENDING') return;

    const schedules = generateSchedules({
      principal: target.principalAmount,
      annualInterestRate: target.annualInterestRate,
      adminFeeRate: target.adminFeeRate,
      tenorMonths: target.tenorMonths,
      structure: target.structure,
      interestMethod: target.interestMethod,
      startDate: businessDate,
    });

    const updated: CreditAccount = {
      ...target,
      status: 'ACTIVE',
      disbursedAt: businessDate,
      schedules,
    };

    const journal: JournalEntry = {
      id: uid('JRN'),
      timestamp: new Date().toISOString(),
      businessDate,
      accountId: target.id,
      eventType: 'DISBURSEMENT',
      description: `Disbursement of ${target.accountNumber} (${target.productName})`,
      lines: [
        { glAccount: '1200 · Loan Receivable (Principal)', debit: target.principalAmount, credit: 0 },
        { glAccount: '1010 · Cash / Virtual Account', debit: 0, credit: target.principalAmount },
      ],
    };

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    setJournals((prev) => [journal, ...prev]);
    setTransactions((prev) => [
      {
        id: uid('tx').toLowerCase(),
        accountId: target.id,
        accountNumber: target.accountNumber,
        borrowerName: target.borrowerName,
        type: 'DISBURSEMENT',
        amount: target.principalAmount,
        currencyCode: 'IDR',
        description: `Loan disbursement — ${target.productName}`,
        createdAt: businessDate,
      },
      ...prev,
    ]);

    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/disburse`,
      { disbursed_at: businessDate },
      { status: 'ACTIVE', schedules_generated: schedules.length, journal_id: journal.id }
    );
    notify(`Disbursed ${target.accountNumber} — ${schedules.length} schedule(s) generated`);
  };

  const handleRecordPayment = (accountId: string, amount: number, reference: string) => {
    if (!guardRole('WRITE')) return;
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;

    const { account: updated, payment, journal } = applyPaymentToAccount(
      target,
      amount,
      businessDate,
      reference
    );
    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    setJournals((prev) => [journal, ...prev]);
    setTransactions((prev) => [
      {
        id: uid('tx').toLowerCase(),
        accountId: target.id,
        accountNumber: target.accountNumber,
        borrowerName: target.borrowerName,
        type: 'REPAYMENT',
        amount: payment.amount,
        currencyCode: 'IDR',
        description: `Repayment ${payment.reference} (FIFO)`,
        createdAt: businessDate,
      },
      ...prev,
    ]);

    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/payments`,
      buildRecordPaymentPayload({ amount, reference }),
      { payment_id: payment.id, allocation: payment.allocation, new_status: updated.status }
    );
    notify(`Payment ${payment.id} (${formatIDR(amount)}) allocated via waterfall`);
  };

  const handleReversePayment = (accountId: string, paymentId: string) => {
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const pay = target.payments.find((p) => p.id === paymentId && !p.reversed);
    if (!pay) return;

    // Unwind schedule allocations in reverse order
    let remPrin = pay.allocation.principal;
    let remInt = pay.allocation.interest;
    let remFee = pay.allocation.fee;
    let remPen = pay.allocation.penalty;

    const schedules = target.schedules
      .slice()
      .reverse()
      .map((s) => {
        const copy = { ...s };
        const uPrin = Math.min(copy.principalPaid, remPrin);
        copy.principalPaid -= uPrin;
        remPrin -= uPrin;

        const uInt = Math.min(copy.interestPaid, remInt);
        copy.interestPaid -= uInt;
        remInt -= uInt;

        const uFee = Math.min(copy.feePaid, remFee);
        copy.feePaid -= uFee;
        remFee -= uFee;

        const uPen = Math.min(copy.penaltyPaid, remPen);
        copy.penaltyPaid -= uPen;
        remPen -= uPen;

        const stillOwed =
          copy.principalDue -
          copy.principalPaid +
          (copy.interestDue - copy.interestPaid) +
          (copy.feeDue - copy.feePaid) +
          (copy.penaltyAccrued - copy.penaltyPaid);
        if (stillOwed > 0) {
          copy.status = copy.dueDate < businessDate ? 'OVERDUE' : 'UPCOMING';
        }
        return copy;
      })
      .reverse();

    const maxReversedDpd = schedules.reduce((max, s) => {
      if (s.status !== 'OVERDUE') return max;
      const ms = new Date(businessDate).getTime() - new Date(s.dueDate).getTime();
      const d = Math.max(0, Math.floor(ms / 86_400_000));
      return Math.max(max, d);
    }, 0);

    const updated: CreditAccount = {
      ...target,
      schedules,
      daysPastDue: maxReversedDpd,
      status:
        maxReversedDpd >= 90
          ? 'DEFAULT'
          : schedules.some((s) => s.status === 'OVERDUE')
          ? 'OVERDUE'
          : 'ACTIVE',
      payments: target.payments.map((p) =>
        p.id === paymentId ? { ...p, reversed: true } : p
      ),
    };

    const reversalLines: JournalEntry['lines'] = [];
    if (pay.allocation.principal > 0) {
      reversalLines.push({
        glAccount: '1200 · Loan Receivable (Principal)',
        debit: pay.allocation.principal,
        credit: 0,
      });
    }
    if (pay.allocation.interest > 0) {
      reversalLines.push({
        glAccount: '4100 · Interest Income',
        debit: pay.allocation.interest,
        credit: 0,
      });
    }
    if (pay.allocation.fee > 0) {
      reversalLines.push({
        glAccount: '4200 · Admin & Origination Fee',
        debit: pay.allocation.fee,
        credit: 0,
      });
    }
    if (pay.allocation.penalty > 0) {
      reversalLines.push({
        glAccount: '1250 · Penalty Receivable',
        debit: pay.allocation.penalty,
        credit: 0,
      });
    }
    if (pay.allocation.overpayment > 0) {
      reversalLines.push({
        glAccount: '2150 · Customer Overpayment Liability',
        debit: pay.allocation.overpayment,
        credit: 0,
      });
    }
    reversalLines.push({
      glAccount: '1010 · Cash / Virtual Account',
      debit: 0,
      credit: pay.amount,
    });

    const reversalJournal: JournalEntry = {
      id: uid('JRN'),
      timestamp: new Date().toISOString(),
      businessDate,
      accountId: target.id,
      eventType: 'PAYMENT_REVERSAL',
      description: `Reversal of payment ${paymentId} (exact GL counter-entry)`,
      lines: reversalLines,
    };

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    setJournals((prev) => [reversalJournal, ...prev]);
    setTransactions((prev) => [
      {
        id: uid('tx').toLowerCase(),
        accountId: target.id,
        accountNumber: target.accountNumber,
        borrowerName: target.borrowerName,
        type: 'REVERSAL',
        amount: pay.amount,
        currencyCode: 'IDR',
        description: `Reversal of payment ${paymentId}`,
        createdAt: businessDate,
      },
      ...prev,
    ]);

    logApiCall(
      'POST',
      `/api/v1/payments/${paymentId}/reverse`,
      { reason: 'Manual reversal / dispute' },
      { reversed: true, journal_id: reversalJournal.id, account_status: updated.status }
    );
    notify(`Payment ${paymentId} reversed & counter-journal posted`);
  };

  const handleToggleFreeze = (accountId: string) => {
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const isFrozen = target.status === 'FROZEN';
    const nextStatus: AccountStatus = isFrozen
      ? target.previousStatusBeforeFreeze || 'ACTIVE'
      : 'FROZEN';

    const updated: CreditAccount = {
      ...target,
      status: nextStatus,
      previousStatusBeforeFreeze: isFrozen ? undefined : target.status,
    };

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    logApiCall(
      'PATCH',
      `/api/v1/credit-accounts/${accountId}/${isFrozen ? 'unfreeze' : 'freeze'}`,
      {},
      { account_id: accountId, status: nextStatus }
    );
    notify(
      isFrozen
        ? `Account ${target.accountNumber} unfrozen (${nextStatus})`
        : `Account ${target.accountNumber} frozen — EOD accruals halted`
    );
  };

  const handleEarlySettle = (accountId: string) => {
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const totals = getAccountTotals(target);
    if (totals.totalOutstanding <= 0) return;

    const { account: updated, journal } = applyPaymentToAccount(
      target,
      totals.totalOutstanding,
      businessDate,
      'EARLY-SETTLE'
    );
    journal.eventType = 'EARLY_SETTLEMENT';
    journal.description = `Early settlement payoff for ${target.accountNumber}`;

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    setJournals((prev) => [journal, ...prev]);
    setTransactions((prev) => [
      {
        id: uid('tx').toLowerCase(),
        accountId: target.id,
        accountNumber: target.accountNumber,
        borrowerName: target.borrowerName,
        type: 'REPAYMENT',
        amount: totals.totalOutstanding,
        currencyCode: 'IDR',
        description: `Early settlement payoff — ${target.accountNumber}`,
        createdAt: businessDate,
      },
      ...prev,
    ]);

    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/early-settle`,
      {
        amount: String(totals.totalOutstanding),
        payment_method: 'BANK_TRANSFER',
        payment_channel: 'CONSOLE',
        external_reference: `SETTLE-${Date.now()}`,
      },
      { status: 'CLOSED', journal_id: journal.id }
    );
    notify(`${target.accountNumber} settled early & CLOSED`);
  };

  const handleRestructure = (
    accountId: string,
    newTenorMonths: number,
    newAnnualRate: number
  ) => {
    if (!guardRole('RISK_ONLY')) return;
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const totals = getAccountTotals(target);
    if (totals.outstandingPrincipal <= 0) return;

    const newSchedules = generateSchedules({
      principal: totals.outstandingPrincipal,
      annualInterestRate: newAnnualRate,
      adminFeeRate: 0,
      tenorMonths: newTenorMonths,
      structure: 'INSTALLMENT',
      interestMethod: target.interestMethod,
      startDate: businessDate,
    });

    const updated: CreditAccount = {
      ...target,
      tenorMonths: newTenorMonths,
      annualInterestRate: newAnnualRate,
      daysPastDue: 0,
      status: 'ACTIVE',
      schedules: newSchedules,
    };

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/restructure`,
      {
        new_tenor: newTenorMonths,
        new_interest_rate: percentToFraction(newAnnualRate),
        reamortization_strategy: 'PROPORTIONAL',
      },
      { status: 'ACTIVE', schedules_generated: newSchedules.length }
    );
    notify(
      `Restructured ${target.accountNumber} -> ${newTenorMonths}m @ ${newAnnualRate}% p.a.`
    );
  };

  const handleRegisterOperator = async (input: {
    name: string;
    email: string;
    passcode: string;
    role: AuthUser['role'];
  }) => {
    if (!guardRole('ADMIN_ONLY')) return;
    logApiCall(
      'POST',
      '/api/v1/auth/register',
      {
        company_id: engineConfig.companyId,
        name: input.name,
        email: input.email,
        password: input.passcode,
        role: input.role,
      },
      { status: 'CREATED', email: input.email, role: input.role }
    );
    notify(`Registered operator ${input.name} (${input.role})`);
  };

  const handleWriteOff = (accountId: string) => {
    if (!guardRole('RISK_ONLY')) return;
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const totals = getAccountTotals(target);
    const writeOffAmount = totals.outstandingPrincipal + totals.outstandingPenalty;
    if (writeOffAmount <= 0) return;

    const updated: CreditAccount = { ...target, status: 'WRITTEN_OFF' };
    const lines: JournalEntry['lines'] = [
      { glAccount: '5100 · Bad Debt Write-Off Expense', debit: writeOffAmount, credit: 0 },
    ];
    if (totals.outstandingPrincipal > 0) {
      lines.push({
        glAccount: '1200 · Loan Receivable (Principal)',
        debit: 0,
        credit: totals.outstandingPrincipal,
      });
    }
    if (totals.outstandingPenalty > 0) {
      lines.push({
        glAccount: '1250 · Penalty Receivable',
        debit: 0,
        credit: totals.outstandingPenalty,
      });
    }
    const journal: JournalEntry = {
      id: uid('JRN'),
      timestamp: new Date().toISOString(),
      businessDate,
      accountId: target.id,
      eventType: 'WRITE_OFF',
      description: `Write-off balance-sheet receivables for ${target.accountNumber}`,
      lines,
    };

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    setJournals((prev) => [journal, ...prev]);

    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/write-off`,
      { written_off_amount: writeOffAmount },
      { status: 'WRITTEN_OFF', journal_id: journal.id }
    );
    notify(`${target.accountNumber} written off (${formatIDR(writeOffAmount)} receivables)`);
  };

  const handleAuthorizeDrawdown = (accountId: string, merchant: string, amount: number) => {
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const drw = {
      id: uid('DRW'),
      accountId,
      merchant,
      amount,
      status: 'AUTHORIZED' as const,
      createdAt: businessDate,
    };
    const updated: CreditAccount = {
      ...target,
      drawdowns: [drw, ...target.drawdowns],
    };
    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/drawdowns/authorize`,
      { merchant, amount },
      drw
    );
    notify(`Authorized ${formatIDR(amount)} at ${merchant}`);
  };

  const handleSettleDrawdown = (accountId: string, drawdownId: string) => {
    const target = accounts.find((a) => a.id === accountId);
    if (!target) return;
    const drw = target.drawdowns.find((d) => d.id === drawdownId);
    if (!drw || drw.status === 'SETTLED') return;

    const newSchedules = generateSchedules({
      principal: drw.amount,
      annualInterestRate: target.annualInterestRate,
      adminFeeRate: 0,
      tenorMonths: 1,
      structure: 'BULLET',
      interestMethod: target.interestMethod,
      startDate: businessDate,
    }).map((s) => ({
      ...s,
      installmentNumber: target.schedules.length + 1,
    }));

    const updated: CreditAccount = {
      ...target,
      principalAmount: target.principalAmount + drw.amount,
      schedules: [...target.schedules, ...newSchedules],
      drawdowns: target.drawdowns.map((d) =>
        d.id === drawdownId ? { ...d, status: 'SETTLED' } : d
      ),
    };

    const journal: JournalEntry = {
      id: uid('JRN'),
      timestamp: new Date().toISOString(),
      businessDate,
      accountId,
      eventType: 'DRAWDOWN_SETTLED',
      description: `VCC Drawdown ${drawdownId} settled for ${drw.merchant}`,
      lines: [
        { glAccount: '1200 · Loan Receivable (Principal)', debit: drw.amount, credit: 0 },
        { glAccount: '1010 · Cash / Settlement Clearing', debit: 0, credit: drw.amount },
      ],
    };

    setAccounts((prev) => prev.map((a) => (a.id === accountId ? updated : a)));
    setJournals((prev) => [journal, ...prev]);
    setTransactions((prev) => [
      {
        id: uid('tx').toLowerCase(),
        accountId: target.id,
        accountNumber: target.accountNumber,
        borrowerName: target.borrowerName,
        type: 'DRAWDOWN',
        amount: drw.amount,
        currencyCode: 'IDR',
        description: `VCC Drawdown settled — ${drw.merchant}`,
        createdAt: businessDate,
      },
      ...prev,
    ]);

    logApiCall(
      'POST',
      `/api/v1/credit-accounts/${accountId}/drawdowns/${drawdownId}/settle`,
      { amount: String(drw.amount) },
      { settled: true, amount: drw.amount, journal_id: journal.id }
    );
    notify(`Drawdown ${drawdownId} settled & added to billing schedule`);
  };

  const handleCreateAccount = (e: React.FormEvent) => {
    e.preventDefault();
    const product = products.find((p) => p.id === newAccProductId) || products[0];
    const principal = Math.min(1_000_000_000_000, Math.max(500_000, Number(newAccPrincipal) || 10_000_000));
    const tenor = Math.max(1, Number(newAccTenor) || product.defaultTenorMonths);

    const acc: CreditAccount = {
      id: `acc-${Math.random().toString(16).slice(2, 8)}`,
      accountNumber: `CRQ-2026-00${accounts.length + 1}`,
      borrowerName: newBorrowerName.trim() || 'PT Fintech Demo Indonesia',
      borrowerEmail: newBorrowerEmail.trim() || 'borrower' + '@' + 'example.com',
      productId: product.id,
      productName: product.name,
      structure: product.structure,
      interestMethod: product.interestMethod,
      principalAmount: principal,
      creditLimit: product.structure === 'STATEMENT_BASED' ? principal * 2 : undefined,
      annualInterestRate: product.annualInterestRate,
      adminFeeRate: product.adminFeeRate,
      dailyPenaltyRate: product.dailyPenaltyRate,
      tenorMonths: tenor,
      ojkCapEnabled: product.ojkCapEnabled,
      status: 'PENDING',
      createdAt: businessDate,
      daysPastDue: 0,
      ojkCapHit: false,
      schedules: [],
      payments: [],
      drawdowns: [],
    };

    setAccounts((prev) => [acc, ...prev]);
    setShowNewAccountModal(false);
    setNewBorrowerName('');
    setNewBorrowerEmail('');
    setSelectedAccountId(acc.id);

    logApiCall(
      'POST',
      '/api/v1/credit-accounts',
      buildOriginateAccountPayload({
        productId: product.id,
        borrowerName: acc.borrowerName,
        borrowerEmail: acc.borrowerEmail,
        principal,
        tenorMonths: tenor,
      }),
      { id: acc.id, account_number: acc.accountNumber, status: 'PENDING' }
    );
    notify(`Originated ${acc.accountNumber} (PENDING) — ready to disburse`);
  };

  const handleCreateProduct = (e: React.FormEvent) => {
    e.preventDefault();
    const p: Product = {
      id: uid('prod').toLowerCase(),
      code: (prodCode.trim() || `PROD-${products.length + 1}`).toUpperCase(),
      name: prodName.trim() || 'Custom Credit Product',
      description: `${prodStructure} credit template with ${prodMethod} interest calculation and OJK 100% cap.`,
      structure: prodStructure,
      interestMethod: prodMethod,
      annualInterestRate: Number(prodRate) || 20,
      adminFeeRate: Number(prodFee) || 1,
      dailyPenaltyRate: Number(prodPenalty) || 0.4,
      defaultTenorMonths: Number(prodTenor) || 6,
      ojkCapEnabled: true,
      gracePeriodDays: 3,
      waterfallOrder: ['PENALTY', 'FEE', 'INTEREST', 'PRINCIPAL'],
    };
    setProducts((prev) => [p, ...prev]);
    setShowNewProductModal(false);
    setProdName('');
    setProdCode('');

    logApiCall('POST', '/api/v1/products', buildCreateProductPayload(p), {
      id: p.id,
      code: p.code,
    });
    notify(`Created product template ${p.code}`);
  };

  const handleCreateFundingSource = (input: {
    name: string;
    type: FundingSource['type'];
    currencyCode: string;
    totalFacilityLimit: number;
  }) => {
    const fs: FundingSource = {
      id: uid('fund').toLowerCase(),
      name: input.name,
      type: input.type,
      currencyCode: input.currencyCode,
      totalFacilityLimit: input.totalFacilityLimit,
      createdAt: businessDate,
    };
    setFundingSources((prev) => [fs, ...prev]);
    logApiCall(
      'POST',
      '/api/v1/funding',
      {
        name: fs.name,
        type: fs.type,
        currency_code: fs.currencyCode,
        total_facility_limit: String(fs.totalFacilityLimit),
      },
      { id: fs.id, status: 'ACTIVE' }
    );
    notify(`Registered funding source ${fs.name}`);
  };

  const handleCreateCompany = (name: string) => {
    if (!guardRole('ADMIN_ONLY')) return;
    const c: CompanyTenant = {
      id: uuidV4(),
      name,
      status: 'ACTIVE',
      createdAt: businessDate,
    };
    setCompanies((prev) => [c, ...prev]);
    setEngineConfig((prev) => ({ ...prev, companyId: c.id }));
    logApiCall('POST', '/api/v1/companies', { name: c.name }, { id: c.id, status: 'ACTIVE' });
    notify(`Created & switched tenant to ${c.name}`);
  };

  const handleRegisterWebhook = (url: string, events: string[]) => {
    const wh: WebhookSubscription = {
      id: uid('wh').toLowerCase(),
      url,
      events,
      active: true,
      createdAt: businessDate,
    };
    setWebhooks((prev) => [wh, ...prev]);
    logApiCall('POST', '/api/v1/webhooks', { url: wh.url, events: wh.events }, { id: wh.id });
    notify(`Registered webhook for ${events.length} event(s)`);
  };

  const handleCreateTransaction = (input: {
    accountId: string;
    type: AccountTransaction['type'];
    amount: number;
    description: string;
  }) => {
    const acc = accounts.find((a) => a.id === input.accountId);
    if (!acc) return;
    const tx: AccountTransaction = {
      id: uid('tx').toLowerCase(),
      accountId: acc.id,
      accountNumber: acc.accountNumber,
      borrowerName: acc.borrowerName,
      type: input.type,
      amount: input.amount,
      currencyCode: 'IDR',
      description: input.description,
      createdAt: businessDate,
    };
    setTransactions((prev) => [tx, ...prev]);
    logApiCall(
      'POST',
      '/api/v1/transactions',
      {
        account_id: acc.id,
        entry_type: 'DEBIT',
        transaction_type: tx.type,
        amount: String(tx.amount),
        currency_code: 'IDR',
        description: tx.description,
      },
      { id: tx.id, status: 'POSTED' }
    );
    notify(`Posted ${tx.type} (${formatIDR(tx.amount)}) on ${acc.accountNumber}`);
  };

  const handleCreateCollectionCase = (accountId: string, assignedAgent: string) => {
    const acc = accounts.find((a) => a.id === accountId);
    if (!acc) return;
    const c: CollectionCase = {
      id: uid('COL'),
      accountId: acc.id,
      accountNumber: acc.accountNumber,
      borrowerName: acc.borrowerName,
      daysPastDue: acc.daysPastDue,
      totalDue: getAccountTotals(acc).totalOutstanding,
      assignedAgent,
      status: 'OPEN',
      createdAt: businessDate,
      actions: [],
    };
    setCollectionCases((prev) => [c, ...prev]);
    logApiCall(
      'POST',
      '/api/v1/collections',
      {
        account_id: acc.id,
        dpd_bucket: Math.max(1, acc.daysPastDue || 1),
        assigned_amount: String(c.totalDue),
        assigned_agent_id: assignedAgent,
      },
      { id: c.id, status: c.status }
    );
    notify(`Opened collection case ${c.id} for ${acc.borrowerName}`);
  };

  const handleAddCollectionAction = (
    caseId: string,
    actionType: CollectionAction['actionType'],
    outcome: CollectionAction['outcome'],
    notes: string
  ) => {
    const act: CollectionAction = {
      id: uid('act').toLowerCase(),
      caseId,
      actionType,
      outcome,
      notes,
      createdAt: businessDate,
    };
    setCollectionCases((prev) =>
      prev.map((c) =>
        c.id === caseId
          ? {
              ...c,
              status: outcome === 'PTP_COMMITTED' ? 'PTP' : 'IN_PROGRESS',
              actions: [act, ...c.actions],
            }
          : c
      )
    );
    logApiCall(
      'POST',
      `/api/v1/collections/${caseId}/actions`,
      { action_type: actionType, outcome, notes },
      { id: act.id }
    );
    notify(`Logged ${actionType} action on ${caseId}`);
  };

  const activeCompanyName =
    companies.find((c) => c.id === engineConfig.companyId)?.name || 'LendingEngine';

  // Always keep collection case DPD & Total Due in sync with live account state (e.g. after EOD or repayment)
  const liveCollectionCases = useMemo(() => {
    return collectionCases.map((c) => {
      const acc = accounts.find((a) => a.id === c.accountId);
      if (!acc) return c;
      const t = getAccountTotals(acc);
      return {
        ...c,
        daysPastDue: acc.daysPastDue,
        totalDue: t.totalOutstanding,
      };
    });
  }, [collectionCases, accounts]);

  if (view === 'landing') {
    return (
      <LandingView
        onLaunchConsole={() => setView('console')}
        darkMode={darkMode}
        onToggleDark={() => setDarkMode((d) => !d)}
      />
    );
  }

  if (!engineConfig.authUser) {
    return (
      <LoginPage
        onLogin={handleLogin}
        onOpenLanding={() => setView('landing')}
      />
    );
  }

  return (
    <div className="min-h-screen flex bg-[#F7F8FA] dark:bg-[#090A0F] text-[#0F172A] dark:text-slate-100">
      <ConsoleSidebar
        activeTab={activeTab}
        onSelectTab={(tab) => {
          setActiveTab(tab);
          if (tab !== 'loans') setSelectedAccountId(null);
        }}
        engineConfig={engineConfig}
        companyName={activeCompanyName}
        overdueCount={portfolio.overdueCount}
        openCasesCount={collectionCases.filter((c) => c.status !== 'RESOLVED').length}
        onOpenLanding={() => setView('landing')}
        onLogout={handleLogout}
      />

      <div className="flex-1 flex flex-col min-w-0">
        <ConsoleTopbar
          activeTab={activeTab}
          selectedAccountNumber={selectedAccount?.accountNumber}
          businessDate={businessDate}
          userRole={engineConfig.authUser?.role}
          searchQuery={searchQuery}
          onSearchChange={(q) => {
            setSearchQuery(q);
            if (q.trim() && activeTab !== 'loans') {
              setSelectedAccountId(null);
              setActiveTab('loans');
            }
          }}
          onAdvanceTime={handleAdvanceTime}
          onOpenNewAccount={() => setShowNewAccountModal(true)}
          darkMode={darkMode}
          onToggleDark={() => setDarkMode((d) => !d)}
        />

        {/* Mobile Nav Strip (6 Core Menus) */}
        <div className="lg:hidden flex items-center gap-1 overflow-x-auto px-4 py-2 bg-white dark:bg-[#0C0E14] border-b border-[#E5E7EB] dark:border-[#1E2230]">
          {(
            [
              ['dashboard', 'Dashboard'],
              ['loans', 'Loans & Servicing'],
              ['collections', 'Collections'],
              ['accounting', 'Accounting & Funding'],
              ['products', 'Products'],
              ['settings', 'Settings & API'],
            ] as Array<[ConsoleTab, string]>
          )
            .filter(([id]) => {
              const role = engineConfig.authUser?.role;
              if (!role) return true;
              const allowed = ROLE_ALLOWED_TABS[role];
              return !allowed || allowed.includes(id);
            })
            .map(([id, label]) => (
            <button
              key={id}
              onClick={() => {
                setActiveTab(id);
                if (id !== 'loans') setSelectedAccountId(null);
              }}
              className={`px-2.5 py-1 rounded-md text-xs font-medium shrink-0 ${
                activeTab === id
                  ? 'bg-[#111827] dark:bg-white text-white dark:text-[#111827]'
                  : 'text-slate-500'
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        <ConsoleWorkspace
          activeTab={activeTab}
          onSelectTab={setActiveTab}
          businessDate={businessDate}
          accounts={accounts}
          filteredAccounts={filteredAccounts}
          delinquentAccounts={delinquentAccounts}
          selectedAccount={selectedAccount}
          onSelectAccount={setSelectedAccountId}
          products={products}
          journals={journals}
          allPayments={allPayments}
          trialBalance={trialBalance}
          transactions={transactions}
          statements={billingStatements}
          collectionCases={liveCollectionCases}
          fundingSources={fundingSources}
          companies={companies}
          webhooks={webhooks}
          apiLogs={apiLogs}
          engineConfig={engineConfig}
          onChangeEngineConfig={setEngineConfig}
          healthStatus={healthStatus}
          onCheckCoreHealth={handleCheckCoreHealth}
          onSyncLiveCore={handleSyncLiveCore}
          onLogin={async (email, pass) => {
            await handleLogin(email, pass);
          }}
          onLogout={handleLogout}
          onRegisterOperator={handleRegisterOperator}
          onClearApiLogs={() => setApiLogs([])}
          portfolio={portfolio}
          agingBuckets={agingBuckets}
          searchQuery={searchQuery}
          onSearchChange={setSearchQuery}
          statusFilter={statusFilter}
          onStatusFilterChange={setStatusFilter}
          onOpenNewAccount={() => setShowNewAccountModal(true)}
          onOpenNewProduct={() => setShowNewProductModal(true)}
          onDisburse={handleDisburse}
          onRecordPayment={handleRecordPayment}
          onReversePayment={handleReversePayment}
          onToggleFreeze={handleToggleFreeze}
          onEarlySettle={handleEarlySettle}
          onRestructure={handleRestructure}
          onWriteOff={handleWriteOff}
          onAuthorizeDrawdown={handleAuthorizeDrawdown}
          onSettleDrawdown={handleSettleDrawdown}
          onCreateTransaction={handleCreateTransaction}
          onCreateCollectionCase={handleCreateCollectionCase}
          onAddCollectionAction={handleAddCollectionAction}
          onCreateFundingSource={handleCreateFundingSource}
          onCreateCompany={handleCreateCompany}
          onRegisterWebhook={handleRegisterWebhook}
          onSimulateLog={(path, req, res) => {
            logApiCall('POST', path, req, res);
            notify(`Logged POST ${path}`);
          }}
        />
      </div>

      {/* New Account Modal */}
      {showNewAccountModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/50 backdrop-blur-sm">
          <form
            onSubmit={handleCreateAccount}
            className="w-full max-w-md rounded-2xl bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 shadow-fintech-lg overflow-hidden"
          >
            <div className="px-5 py-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <CreditCard className="w-4 h-4 text-[#1D4ED8]" />
                <h3 className="font-extrabold text-sm">Originate Credit Account</h3>
              </div>
              <button
                type="button"
                onClick={() => setShowNewAccountModal(false)}
                className="text-slate-400 hover:text-slate-700"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="p-5 space-y-3.5 text-xs">
              <div>
                <label className="block font-semibold text-slate-600 dark:text-slate-300 mb-1">
                  Borrower Name
                </label>
                <input
                  required
                  value={newBorrowerName}
                  onChange={(e) => setNewBorrowerName(e.target.value)}
                  placeholder="e.g. PT Karya Digital Nusantara"
                  className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900"
                />
              </div>
              <div>
                <label className="block font-semibold text-slate-600 dark:text-slate-300 mb-1">
                  Borrower Email
                </label>
                <input
                  type="email"
                  value={newBorrowerEmail}
                  onChange={(e) => setNewBorrowerEmail(e.target.value)}
                  placeholder={'borrower' + '@' + 'company.example.com'}
                  className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900"
                />
              </div>
              <div>
                <label className="block font-semibold text-slate-600 dark:text-slate-300 mb-1">
                  Product Template
                </label>
                <select
                  value={newAccProductId}
                  onChange={(e) => setNewAccProductId(e.target.value)}
                  className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900"
                >
                  {products.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name} ({p.structure} · {p.annualInterestRate}%)
                    </option>
                  ))}
                </select>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block font-semibold text-slate-600 dark:text-slate-300 mb-1">
                    Principal (IDR)
                  </label>
                  <input
                    type="number"
                    value={newAccPrincipal}
                    onChange={(e) => setNewAccPrincipal(e.target.value)}
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono"
                  />
                </div>
                <div>
                  <label className="block font-semibold text-slate-600 dark:text-slate-300 mb-1">
                    Tenor (Months)
                  </label>
                  <input
                    type="number"
                    min={1}
                    max={36}
                    value={newAccTenor}
                    onChange={(e) => setNewAccTenor(e.target.value)}
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono"
                  />
                </div>
              </div>
            </div>

            <div className="px-5 py-3.5 bg-[#F8FAFC] dark:bg-slate-900/70 border-t border-slate-200 dark:border-slate-800 flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setShowNewAccountModal(false)}
                className="px-4 py-2 rounded-xl text-xs font-semibold text-slate-500"
              >
                Cancel
              </button>
              <button
                type="submit"
                className="px-4 py-2 rounded-xl bg-[#0F2942] hover:bg-[#163A5F] dark:bg-[#1D4ED8] dark:hover:bg-[#2563EB] text-white text-xs font-bold shadow-brand-glow"
              >
                Create Account (PENDING)
              </button>
            </div>
          </form>
        </div>
      )}

      {/* New Product Modal */}
      {showNewProductModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/50 backdrop-blur-sm">
          <form
            onSubmit={handleCreateProduct}
            className="w-full max-w-md rounded-2xl bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 shadow-fintech-lg overflow-hidden"
          >
            <div className="px-5 py-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
              <h3 className="font-extrabold text-sm">Create Product Template</h3>
              <button
                type="button"
                onClick={() => setShowNewProductModal(false)}
                className="text-slate-400 hover:text-slate-700"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="p-5 space-y-3.5 text-xs">
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block font-semibold mb-1">Product Name</label>
                  <input
                    required
                    value={prodName}
                    onChange={(e) => setProdName(e.target.value)}
                    placeholder="Invoice Financing 90d"
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900"
                  />
                </div>
                <div>
                  <label className="block font-semibold mb-1">Code</label>
                  <input
                    required
                    value={prodCode}
                    onChange={(e) => setProdCode(e.target.value)}
                    placeholder="INV-90D"
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono uppercase"
                  />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block font-semibold mb-1">Structure</label>
                  <select
                    value={prodStructure}
                    onChange={(e) => setProdStructure(e.target.value as RepaymentStructure)}
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900"
                  >
                    <option value="INSTALLMENT">INSTALLMENT</option>
                    <option value="BULLET">BULLET</option>
                    <option value="STATEMENT_BASED">STATEMENT_BASED (VCC)</option>
                  </select>
                </div>
                <div>
                  <label className="block font-semibold mb-1">Interest Method</label>
                  <select
                    value={prodMethod}
                    onChange={(e) => setProdMethod(e.target.value as InterestMethod)}
                    className="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900"
                  >
                    <option value="DECLINING">DECLINING</option>
                    <option value="FLAT">FLAT</option>
                  </select>
                </div>
              </div>
              <div className="grid grid-cols-4 gap-2">
                <div>
                  <label className="block font-semibold mb-1">Rate %</label>
                  <input
                    type="number"
                    value={prodRate}
                    onChange={(e) => setProdRate(e.target.value)}
                    className="w-full px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono"
                  />
                </div>
                <div>
                  <label className="block font-semibold mb-1">Fee %</label>
                  <input
                    type="number"
                    step="0.1"
                    value={prodFee}
                    onChange={(e) => setProdFee(e.target.value)}
                    className="w-full px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono"
                  />
                </div>
                <div>
                  <label className="block font-semibold mb-1">Pen %/d</label>
                  <input
                    type="number"
                    step="0.1"
                    value={prodPenalty}
                    onChange={(e) => setProdPenalty(e.target.value)}
                    className="w-full px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono"
                  />
                </div>
                <div>
                  <label className="block font-semibold mb-1">Tenor</label>
                  <input
                    type="number"
                    value={prodTenor}
                    onChange={(e) => setProdTenor(e.target.value)}
                    className="w-full px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono"
                  />
                </div>
              </div>
            </div>

            <div className="px-5 py-3.5 bg-[#F8FAFC] dark:bg-slate-900/70 border-t border-slate-200 dark:border-slate-800 flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setShowNewProductModal(false)}
                className="px-4 py-2 rounded-xl text-xs font-semibold text-slate-500"
              >
                Cancel
              </button>
              <button
                type="submit"
                className="px-4 py-2 rounded-xl bg-[#0F2942] hover:bg-[#163A5F] dark:bg-[#1D4ED8] dark:hover:bg-[#2563EB] text-white text-xs font-bold shadow-brand-glow"
              >
                Save Template
              </button>
            </div>
          </form>
        </div>
      )}

      {/* API Inspector Drawer */}
      <ApiInspectorDrawer
        open={inspectorOpen}
        onClose={() => setInspectorOpen(false)}
        config={engineConfig}
        onChangeConfig={setEngineConfig}
        logs={apiLogs}
        onClearLogs={() => setApiLogs([])}
      />

      {/* Toast Notification */}
      {toast && (
        <div className="fixed bottom-5 right-5 z-50 px-3.5 py-2.5 rounded-lg bg-[#0F172A] dark:bg-slate-100 text-white dark:text-slate-900 text-xs font-medium shadow-fintech-md flex items-center gap-2">
          <span className="w-2 h-2 rounded-full bg-emerald-400 dark:bg-emerald-600" />
          {toast}
        </div>
      )}
    </div>
  );
}
