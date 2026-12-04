export type RepaymentStructure = 'INSTALLMENT' | 'BULLET' | 'STATEMENT_BASED';
export type InterestMethod = 'DECLINING' | 'FLAT';
export type AccountStatus =
  | 'PENDING'
  | 'ACTIVE'
  | 'OVERDUE'
  | 'DEFAULT'
  | 'FROZEN'
  | 'CLOSED'
  | 'WRITTEN_OFF';

export interface Product {
  id: string;
  code: string;
  name: string;
  description: string;
  structure: RepaymentStructure;
  interestMethod: InterestMethod;
  annualInterestRate: number; // percentage e.g. 24 = 24% p.a.
  adminFeeRate: number; // percentage e.g. 2 = 2%
  dailyPenaltyRate: number; // percentage per day e.g. 0.4 = 0.4%/day
  defaultTenorMonths: number;
  ojkCapEnabled: boolean; // 100% cap on total interest + fee + penalty
  gracePeriodDays: number;
  waterfallOrder: Array<'PENALTY' | 'FEE' | 'INTEREST' | 'PRINCIPAL'>;
}

export interface InstallmentSchedule {
  installmentNumber: number;
  dueDate: string; // YYYY-MM-DD
  principalDue: number;
  interestDue: number;
  feeDue: number;
  penaltyAccrued: number;
  principalPaid: number;
  interestPaid: number;
  feePaid: number;
  penaltyPaid: number;
  status: 'UPCOMING' | 'DUE' | 'PARTIAL' | 'OVERDUE' | 'PAID';
}

export interface WaterfallAllocation {
  penalty: number;
  fee: number;
  interest: number;
  principal: number;
  overpayment: number;
}

export interface Payment {
  id: string;
  accountId: string;
  amount: number;
  paidAt: string;
  reference: string;
  reversed: boolean;
  allocation: WaterfallAllocation;
}

export interface Drawdown {
  id: string;
  accountId: string;
  merchant: string;
  amount: number;
  status: 'AUTHORIZED' | 'SETTLED';
  createdAt: string;
}

export interface JournalEntry {
  id: string;
  timestamp: string;
  businessDate: string;
  accountId: string;
  eventType:
    | 'DISBURSEMENT'
    | 'REPAYMENT'
    | 'INTEREST_ACCRUAL'
    | 'PENALTY_ACCRUAL'
    | 'FEE_CHARGE'
    | 'OVERPAYMENT'
    | 'PAYMENT_REVERSAL'
    | 'EARLY_SETTLEMENT'
    | 'DRAWDOWN_SETTLED'
    | 'WRITE_OFF';
  description: string;
  lines: Array<{
    glAccount: string;
    debit: number;
    credit: number;
  }>;
}

export interface CreditAccount {
  id: string;
  accountNumber: string;
  borrowerName: string;
  borrowerEmail: string;
  productId: string;
  productName: string;
  structure: RepaymentStructure;
  interestMethod: InterestMethod;
  principalAmount: number;
  creditLimit?: number;
  annualInterestRate: number;
  adminFeeRate: number;
  dailyPenaltyRate: number;
  tenorMonths: number;
  ojkCapEnabled: boolean;
  status: AccountStatus;
  previousStatusBeforeFreeze?: AccountStatus;
  createdAt: string;
  disbursedAt?: string;
  daysPastDue: number;
  ojkCapHit: boolean;
  schedules: InstallmentSchedule[];
  payments: Payment[];
  drawdowns: Drawdown[];
  /**
   * Account-level balances from the live engine. Revolving (statement-based) accounts have no
   * installment schedule, so their totals come from here: principal is the drawn balance
   * (eod_balance_principal) and the due amounts are what is still unpaid.
   */
  live?: {
    principalBalance: number;
    paidPrincipal: number;
    dueInterest: number;
    paidInterest: number;
    dueFee: number;
    paidFee: number;
    duePenalty: number;
    paidPenalty: number;
  };
}

export interface ApiLogEntry {
  id: string;
  timestamp: string;
  method: 'GET' | 'POST' | 'PATCH';
  path: string;
  mode: 'SANDBOX' | 'LIVE_API';
  status: number;
  durationMs: number;
  idempotencyKey?: string;
  requestBody?: unknown;
  responsePreview: unknown;
}

export interface AuthUser {
  id: string;
  company_id: string;
  email: string;
  name: string;
  role: 'ADMIN' | 'OPS' | 'RISK' | 'AUDITOR';
}

export interface EngineConfig {
  mode: 'SANDBOX' | 'LIVE_API';
  baseUrl: string;
  companyId: string;
  authToken?: string;
  authUser?: AuthUser | null;
}

export interface FundingSource {
  id: string;
  name: string;
  type: 'OWN_CAPITAL' | 'BANK_FACILITY' | 'INSTITUTIONAL_POOL';
  currencyCode: string;
  totalFacilityLimit: number;
  createdAt: string;
}

export interface CompanyTenant {
  id: string;
  name: string;
  status: 'ACTIVE';
  createdAt: string;
}

export interface WebhookSubscription {
  id: string;
  url: string;
  events: string[];
  active: boolean;
  createdAt: string;
}

export interface AccountTransaction {
  id: string;
  accountId: string;
  accountNumber: string;
  borrowerName: string;
  type: 'DISBURSEMENT' | 'DRAWDOWN' | 'FEE_CHARGE' | 'INTEREST_ACCRUAL' | 'PENALTY_ACCRUAL' | 'REPAYMENT' | 'REVERSAL';
  amount: number;
  currencyCode: string;
  description: string;
  createdAt: string;
}

export interface BillingStatement {
  id: string;
  accountId: string;
  accountNumber: string;
  borrowerName: string;
  cycleStart: string;
  cycleEnd: string;
  dueDate: string;
  statementBalance: number;
  minimumPayment: number;
  paidAmount: number;
  status: 'OPEN' | 'PAID' | 'OVERDUE';
}

export interface CollectionAction {
  id: string;
  caseId: string;
  actionType: 'CALL' | 'WHATSAPP' | 'EMAIL' | 'FIELD_VISIT' | 'PROMISE_TO_PAY';
  outcome: 'CONTACTED' | 'NO_ANSWER' | 'PTP_COMMITTED' | 'ESCALATED';
  notes: string;
  createdAt: string;
}

export interface CollectionCase {
  id: string;
  accountId: string;
  accountNumber: string;
  borrowerName: string;
  daysPastDue: number;
  totalDue: number;
  assignedAgent: string;
  status: 'OPEN' | 'IN_PROGRESS' | 'PTP' | 'RESOLVED';
  createdAt: string;
  actions: CollectionAction[];
}

export interface FundingAllocation {
  id: string;
  fundingSourceId: string;
  fundingSourceName: string;
  accountId: string;
  accountNumber: string;
  allocatedAmount: number;
  allocatedAt: string;
}
