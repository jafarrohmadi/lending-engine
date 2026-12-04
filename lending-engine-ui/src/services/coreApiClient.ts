import {
  AccountStatus,
  CollectionCase,
  CreditAccount,
  EngineConfig,
  InterestMethod,
  JournalEntry,
  Product,
  RepaymentStructure,
} from '../types/lending';
import { uuidV4 } from '../utils/format';
import { percentToFraction } from '../utils/money';

export interface LiveSyncResult {
  products: Product[] | null;
  accounts: CreditAccount[] | null;
  journals: JournalEntry[] | null;
  collections: CollectionCase[] | null;
  errors: string[];
}

function buildHeaders(config: EngineConfig, isMutation = false): Record<string, string> {
  return {
    'Content-Type': 'application/json',
    'X-Company-Id': config.companyId,
    ...(config.authToken ? { Authorization: `Bearer ${config.authToken}` } : {}),
    ...(isMutation ? { 'X-Idempotency-Key': uuidV4() } : {}),
  };
}

async function getJson(config: EngineConfig, path: string): Promise<{ ok: boolean; status: number; data: unknown }> {
  const url = `${config.baseUrl.replace(/\/$/, '')}${path}`;
  const res = await fetch(url, {
    method: 'GET',
    headers: buildHeaders(config, false),
  });
  let body: unknown = null;
  try {
    body = await res.json();
  } catch {
    body = null;
  }
  const envelope = body as { data?: unknown } | null;
  return {
    ok: res.ok,
    status: res.status,
    data: envelope && 'data' in envelope ? envelope.data : body,
  };
}

function mapStructure(raw: string): RepaymentStructure {
  const u = (raw || '').toUpperCase();
  if (u.includes('STATEMENT') || u.includes('VCC') || u.includes('REVOLVING')) return 'STATEMENT_BASED';
  if (u.includes('BULLET')) return 'BULLET';
  return 'INSTALLMENT';
}

function mapInterestMethod(raw: string): InterestMethod {
  return (raw || '').toUpperCase().includes('FLAT') ? 'FLAT' : 'DECLINING';
}

function mapAccountStatus(raw: string): AccountStatus {
  const u = (raw || '').toUpperCase();
  if (u === 'PENDING' || u === 'APPROVED') return 'PENDING';
  if (u === 'ACTIVE' || u === 'DISBURSED') return 'ACTIVE';
  if (u === 'OVERDUE' || u === 'IN_ARREARS') return 'OVERDUE';
  if (u === 'DEFAULT') return 'DEFAULT';
  if (u === 'FROZEN') return 'FROZEN';
  if (u === 'CLOSED' || u === 'PAID_OFF') return 'CLOSED';
  if (u === 'WRITTEN_OFF') return 'WRITTEN_OFF';
  return 'ACTIVE';
}

/** A readable reason for a failed core call, so 401/403/404 are not shown as bare codes. */
export function describeHttpError(resource: string, status: number): string {
  switch (status) {
    case 401:
      return `${resource}: not signed in or the session expired (HTTP 401). Sign in again.`;
    case 403:
      return `${resource}: your role or company may not access this (HTTP 403).`;
    case 404:
      return `${resource}: not found in this company (HTTP 404).`;
    default:
      return `${resource}: HTTP ${status}`;
  }
}

/**
 * The journal API has no event type; the engine writes the transaction type into the description
 * ("Journal entry for transaction X of type DISBURSEMENT", "Reversal of transaction X of type ...").
 * Every live entry used to show as REPAYMENT, including disbursements.
 */
export function journalEventType(description: string, structure?: string): JournalEntry['eventType'] {
  if (/^Reversal of /i.test(description)) return 'PAYMENT_REVERSAL';
  const type = (/of type ([A-Z_]+)/.exec(description)?.[1] || '').toUpperCase();
  if (type === 'DISBURSEMENT') return structure === 'STATEMENT_BASED' ? 'DRAWDOWN_SETTLED' : 'DISBURSEMENT';
  if (type.startsWith('REPAYMENT_')) return 'REPAYMENT';
  if (type.startsWith('OVERPAYMENT')) return 'OVERPAYMENT';
  if (type.startsWith('WRITE_OFF')) return 'WRITE_OFF';
  if (type === 'REVERSAL') return 'PAYMENT_REVERSAL';
  if (type === 'INTEREST_ACCRUAL' || type === 'PENALTY_ACCRUAL' || type === 'FEE_CHARGE') return type;
  return 'REPAYMENT';
}

export async function syncLiveCoreData(config: EngineConfig): Promise<LiveSyncResult> {
  const result: LiveSyncResult = {
    products: null,
    accounts: null,
    journals: null,
    collections: null,
    errors: [],
  };

  const [prodRes, accRes, journalRes, colRes] = await Promise.allSettled([
    getJson(config, '/api/v1/products'),
    getJson(config, '/api/v1/credit-accounts'),
    // The core takes the company from the signed-in tenant (X-Company-Id); no query parameter.
    getJson(config, '/api/v1/journal-entries'),
    getJson(config, '/api/v1/collections'),
  ]);

  if (prodRes.status === 'fulfilled' && prodRes.value.ok && Array.isArray(prodRes.value.data)) {
    result.products = (prodRes.value.data as Array<Record<string, unknown>>).map((p) => {
      const rate = Number(p.interest_rate || 0);
      const displayRate = rate > 0 && rate <= 1 ? Number((rate * 100).toFixed(2)) : rate;
      const pen = Number(p.penalty_rate || 0);
      const displayPen = pen > 0 && pen <= 1 ? Number((pen * 100).toFixed(2)) : pen;
      return {
        id: String(p.id || ''),
        code: String(p.id || '').toUpperCase().slice(0, 12),
        name: String(p.name || 'Credit Product'),
        description: `${String(p.repayment_structure || 'INSTALLMENT')} · ${String(p.interest_type || 'DECLINING')}`,
        structure: mapStructure(String(p.repayment_structure || '')),
        interestMethod: mapInterestMethod(String(p.interest_type || '')),
        annualInterestRate: displayRate,
        adminFeeRate: Number(p.processing_fee_value || 0),
        dailyPenaltyRate: displayPen,
        defaultTenorMonths: Number(p.repayment_number_of_installments || p.max_tenor || 6),
        ojkCapEnabled: Boolean(p.enable_interest_penalty_cap ?? true),
        gracePeriodDays: Number(p.arrears_tolerance_period || 0),
        waterfallOrder: ['PENALTY', 'FEE', 'INTEREST', 'PRINCIPAL'],
      };
    });
  } else if (prodRes.status === 'fulfilled' && !prodRes.value.ok) {
    result.errors.push(describeHttpError('products', prodRes.value.status));
  }

  // Account rows carry only the product id; show the product's name.
  const productNames = new Map<string, string>(
    (result.products || []).map((p) => [p.id, p.name] as [string, string])
  );
  const rawAccountStructure = new Map<string, string>();
  if (accRes.status === 'fulfilled' && accRes.value.ok && Array.isArray(accRes.value.data)) {
    const rawAccounts = accRes.value.data as Array<Record<string, unknown>>;
    for (const a of rawAccounts) rawAccountStructure.set(String(a.id || ''), String(a.repayment_structure || ''));
    const scheduleResults = await Promise.allSettled(
      rawAccounts.map((a) =>
        getJson(config, `/api/v1/credit-accounts/${String(a.id || '')}/schedule`)
      )
    );
    result.accounts = rawAccounts.map((a, idx) => {
      const principal = Number(a.original_principal || a.credit_limit || 0);
      const rate = Number(a.interest_rate || 0);
      const displayRate = rate > 0 && rate <= 1 ? Number((rate * 100).toFixed(2)) : rate;
      const schRes = scheduleResults[idx];
      const rawSchedules =
        schRes && schRes.status === 'fulfilled' && schRes.value.ok && Array.isArray(schRes.value.data)
          ? (schRes.value.data as Array<Record<string, unknown>>)
          : [];
      const schedules: CreditAccount['schedules'] = rawSchedules.map((s) => {
        const st = String(s.state || 'PENDING').toUpperCase();
        const status: CreditAccount['schedules'][number]['status'] =
          st === 'PAID'
            ? 'PAID'
            : st === 'LATE' || st === 'OVERDUE'
            ? 'OVERDUE'
            : st === 'PARTIAL'
            ? 'PARTIAL'
            : 'UPCOMING';
        return {
          installmentNumber: Number(s.installment_number || 1),
          dueDate: String(s.due_date || '').slice(0, 10),
          principalDue: Number(s.expected_principal_amount ?? s.due_principal_amount ?? 0),
          interestDue: Number(s.expected_interest_amount ?? s.due_interest_amount ?? 0),
          feeDue: Number(s.due_fee_amount ?? 0),
          penaltyAccrued: Number(s.due_penalty_amount ?? 0),
          principalPaid: Number(s.paid_principal_amount ?? 0),
          interestPaid: Number(s.paid_interest_amount ?? 0),
          feePaid: Number(s.paid_fee_amount ?? 0),
          penaltyPaid: Number(s.paid_penalty_amount ?? 0),
          status,
        };
      });
      return {
        id: String(a.id || ''),
        accountNumber: String(a.id || '').toUpperCase().slice(0, 14),
        borrowerName: String(a.user_id || 'Borrower'),
        borrowerEmail: String(a.user_id || 'borrower').includes('@')
          ? String(a.user_id)
          : `${String(a.user_id || 'borrower')}@crediq.id`,
        productId: String(a.product_version_id || ''),
        productName: productNames.get(String(a.product_version_id || '')) || 'Credit Product',
        structure: mapStructure(String(a.repayment_structure || '')),
        interestMethod: mapInterestMethod(String(a.interest_type || '')),
        principalAmount: principal,
        creditLimit: Number(a.credit_limit || principal),
        annualInterestRate: displayRate,
        adminFeeRate: 0,
        dailyPenaltyRate: 0,
        tenorMonths: schedules.length || 6,
        ojkCapEnabled: Boolean(a.enable_interest_penalty_cap),
        status: mapAccountStatus(String(a.state || '')),
        createdAt: String(a.created_at || '').slice(0, 10) || new Date().toISOString().slice(0, 10),
        daysPastDue: Number(a.days_past_due || 0),
        ojkCapHit: false,
        schedules,
        payments: [],
        drawdowns: [],
        live: {
          principalBalance: Number(a.eod_balance_principal ?? 0),
          paidPrincipal: Number(a.paid_principal ?? 0),
          dueInterest: Number(a.due_interest ?? 0),
          paidInterest: Number(a.paid_interest ?? 0),
          dueFee: Number(a.due_fee ?? 0),
          paidFee: Number(a.paid_fee ?? 0),
          duePenalty: Number(a.due_penalty ?? 0),
          paidPenalty: Number(a.paid_penalty ?? 0),
        },
      };
    });
  } else if (accRes.status === 'fulfilled' && !accRes.value.ok) {
    result.errors.push(describeHttpError('credit-accounts', accRes.value.status));
  }

  if (journalRes.status === 'fulfilled' && journalRes.value.ok && Array.isArray(journalRes.value.data)) {
    result.journals = (journalRes.value.data as Array<Record<string, unknown>>).map((j) => ({
      id: String(j.id || ''),
      timestamp: String(j.created_at || new Date().toISOString()),
      businessDate: String(j.entry_date || j.created_at || '').slice(0, 10),
      accountId: String(j.account_id || j.credit_account_id || j.reference_id || ''),
      eventType: journalEventType(String(j.description || ''), rawAccountStructure.get(String(j.account_id || ''))),
      description: String(j.description || 'Core GL Journal Entry'),
      lines: Array.isArray(j.lines)
        ? (j.lines as Array<Record<string, unknown>>).map((l) => {
            const entryType = String(l.entry_type || '').toUpperCase();
            const amt = Number(l.amount ?? 0);
            const debit = l.debit !== undefined ? Number(l.debit || 0) : entryType === 'DEBIT' ? amt : 0;
            const credit = l.credit !== undefined ? Number(l.credit || 0) : entryType === 'CREDIT' ? amt : 0;
            return {
              glAccount: String(l.gl_account_code || l.account_code || l.gl_account || 'GL'),
              debit,
              credit,
            };
          })
        : [],
    }));
  } else if (journalRes.status === 'fulfilled' && !journalRes.value.ok) {
    result.errors.push(describeHttpError('journal-entries', journalRes.value.status));
  }

  if (colRes.status === 'fulfilled' && colRes.value.ok && Array.isArray(colRes.value.data)) {
    result.collections = (colRes.value.data as Array<Record<string, unknown>>).map((c) => {
      const accId = String(c.account_id || c.credit_account_id || '');
      return {
        id: String(c.id || ''),
        accountId: accId,
        accountNumber: accId.slice(0, 14),
        borrowerName: String(c.borrower_name || accId || 'Account'),
        daysPastDue: Number(c.dpd_bucket ?? c.days_past_due ?? 0),
        totalDue: Number(c.assigned_amount ?? c.total_due ?? 0),
        assignedAgent: String(c.assigned_agent_id || 'Unassigned'),
        status: (String(c.status || 'OPEN').toUpperCase() as CollectionCase['status']),
        createdAt: String(c.created_at || '').slice(0, 10),
        actions: [],
      };
    });
  } else if (colRes.status === 'fulfilled' && !colRes.value.ok) {
    result.errors.push(describeHttpError('collections', colRes.value.status));
  }

  return result;
}

/* ==================== EXACT GO DTO PAYLOAD BUILDERS ==================== */

export function buildOriginateAccountPayload(input: {
  productId: string;
  borrowerName: string;
  borrowerEmail: string;
  principal: number;
  tenorMonths: number;
}) {
  return {
    credit_product_id: input.productId,
    user_id: input.borrowerEmail || input.borrowerName.toLowerCase().replace(/\s+/g, '.'),
    currency_code: 'IDR',
    credit_limit: String(input.principal),
    billing_cycle_date: 1,
    metadata: {
      borrower_name: input.borrowerName,
      borrower_email: input.borrowerEmail,
      tenor_months: input.tenorMonths,
    },
  };
}

export function buildRecordPaymentPayload(input: {
  amount: number;
  reference: string;
}) {
  return {
    amount: String(input.amount),
    currency_code: 'IDR',
    payment_method: 'BANK_TRANSFER',
    payment_channel: 'VIRTUAL_ACCOUNT',
    external_reference: input.reference,
  };
}

export function buildCreateProductPayload(p: Product) {
  return {
    name: p.name,
    repayment_structure:
      p.structure === 'INSTALLMENT'
        ? 'INSTALLMENT_BASED'
        : p.structure === 'STATEMENT_BASED'
        ? 'STATEMENT_BASED'
        : 'BULLET_REPAYMENT',
    currency_code: 'IDR',
    min_loan_amount: '1000000',
    max_loan_amount: '500000000',
    min_tenor: 1,
    max_tenor: Math.max(1, p.defaultTenorMonths),
    max_restructure_count: 2,
    interest_rate: percentToFraction(p.annualInterestRate),
    interest_type: p.interestMethod === 'DECLINING' ? 'DECLINING_BALANCE' : 'FLAT',
    repayment_number_of_installments: p.defaultTenorMonths,
    repayment_period_unit: 'MONTHS',
    penalty_rate: percentToFraction(p.dailyPenaltyRate),
    repayment_allocation_order: 'PENALTY,FEE,INTEREST,PRINCIPAL',
    processing_fee_value: String(p.adminFeeRate),
    processing_fee_type: 'PERCENTAGE',
    processing_fee_frequency: 'ONE_TIME',
    minimum_payment_percentage: '0.10', // fraction: 10% of the statement balance
    overpayment_handling: 'ADVANCE_PAYMENT',
    reamortization_strategy: 'PROPORTIONAL',
    restructure_fee_handling: 'SEPARATE_BILLING',
    arrears_tolerance_period: p.gracePeriodDays,
    default_dpd_threshold: 90,
    statement_due_days: 15,
    days_in_year: '365',
    enable_interest_penalty_cap: p.ojkCapEnabled,
    interest_penalty_cap_percentage: '1.0', // fraction: 100% of principal (OJK)
    enable_journal_entries: true,
  };
}
