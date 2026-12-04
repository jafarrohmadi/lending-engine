import {
  AccountStatus,
  CreditAccount,
  InstallmentSchedule,
  InterestMethod,
  JournalEntry,
  Payment,
  Product,
  RepaymentStructure,
  WaterfallAllocation,
} from '../types/lending';
import { addDays, addMonths, diffDays, uid } from '../utils/format';
import { applyRate, splitFloor } from '../utils/money';

export const DEFAULT_PRODUCTS: Product[] = [
  {
    id: 'prod-term-01',
    code: 'TERM-DECL-12',
    name: 'SME Working Capital Loan',
    description:
      'Installment term loan with declining balance interest, FIFO payment waterfall, and OJK 100% total-cost cap.',
    structure: 'INSTALLMENT',
    interestMethod: 'DECLINING',
    annualInterestRate: 24,
    adminFeeRate: 2,
    dailyPenaltyRate: 0.4,
    defaultTenorMonths: 6,
    ojkCapEnabled: true,
    gracePeriodDays: 3,
    waterfallOrder: ['PENALTY', 'FEE', 'INTEREST', 'PRINCIPAL'],
  },
  {
    id: 'prod-bnpl-01',
    code: 'BNPL-BULLET-30',
    name: 'PayLater 30-Day Bullet',
    description:
      'Single bullet repayment Buy Now Pay Later with automatic overdue detection and progressive penalty accrual.',
    structure: 'BULLET',
    interestMethod: 'FLAT',
    annualInterestRate: 18,
    adminFeeRate: 1.5,
    dailyPenaltyRate: 0.5,
    defaultTenorMonths: 1,
    ojkCapEnabled: true,
    gracePeriodDays: 2,
    waterfallOrder: ['PENALTY', 'FEE', 'INTEREST', 'PRINCIPAL'],
  },
  {
    id: 'prod-vcc-01',
    code: 'VCC-REV-01',
    name: 'Virtual Credit Card (Revolving)',
    description:
      'Revolving credit line supporting two-phase auth & settle merchant drawdowns with monthly statement billing.',
    structure: 'STATEMENT_BASED',
    interestMethod: 'DECLINING',
    annualInterestRate: 21,
    adminFeeRate: 0,
    dailyPenaltyRate: 0.3,
    defaultTenorMonths: 3,
    ojkCapEnabled: true,
    gracePeriodDays: 5,
    waterfallOrder: ['PENALTY', 'FEE', 'INTEREST', 'PRINCIPAL'],
  },
];

export function generateSchedules(params: {
  principal: number;
  annualInterestRate: number;
  adminFeeRate: number;
  tenorMonths: number;
  structure: RepaymentStructure;
  interestMethod: InterestMethod;
  startDate: string;
}): InstallmentSchedule[] {
  const {
    principal: rawPrincipal,
    annualInterestRate,
    adminFeeRate,
    tenorMonths,
    structure,
    interestMethod,
    startDate,
  } = params;

  // Amounts are whole rupiah; rate products go through applyRate (exact, half-up), not floats.
  const principal = Math.round(rawPrincipal);
  const monthlyRate = annualInterestRate / 100 / 12; // only for the annuity payment target below
  const totalFee = applyRate(principal, adminFeeRate);

  if (structure === 'BULLET' || tenorMonths <= 1) {
    const interest = applyRate(principal, annualInterestRate, 12, Math.max(tenorMonths, 1));
    return [
      {
        installmentNumber: 1,
        dueDate: addDays(startDate, 30 * Math.max(tenorMonths, 1)),
        principalDue: principal,
        interestDue: interest,
        feeDue: totalFee,
        penaltyAccrued: 0,
        principalPaid: 0,
        interestPaid: 0,
        feePaid: 0,
        penaltyPaid: 0,
        status: 'UPCOMING',
      },
    ];
  }

  const schedules: InstallmentSchedule[] = [];

  if (interestMethod === 'FLAT') {
    const principalPerMonth = splitFloor(principal, tenorMonths);
    const interestPerMonth = applyRate(principal, annualInterestRate, 12);
    let remainingPrincipal = principal;

    for (let i = 1; i <= tenorMonths; i++) {
      const pDue = i === tenorMonths ? remainingPrincipal : principalPerMonth;
      remainingPrincipal -= pDue;
      schedules.push({
        installmentNumber: i,
        dueDate: addMonths(startDate, i),
        principalDue: pDue,
        interestDue: interestPerMonth,
        feeDue: i === 1 ? totalFee : 0,
        penaltyAccrued: 0,
        principalPaid: 0,
        interestPaid: 0,
        feePaid: 0,
        penaltyPaid: 0,
        status: 'UPCOMING',
      });
    }
    return schedules;
  }

  // DECLINING (Annuity / PMT). The payment target uses floating point (it needs a power), but every
  // stored amount is a whole rupiah: interest is exact and principal parts sum to the principal.
  const factor = Math.pow(1 + monthlyRate, tenorMonths);
  const pmt =
    monthlyRate === 0
      ? principal / tenorMonths
      : (principal * (monthlyRate * factor)) / (factor - 1);

  let balance = principal;
  for (let i = 1; i <= tenorMonths; i++) {
    const interest = applyRate(balance, annualInterestRate, 12);
    const pDue =
      i === tenorMonths ? balance : Math.min(balance, Math.max(0, Math.round(pmt - interest)));
    balance = Math.max(0, balance - pDue);
    schedules.push({
      installmentNumber: i,
      dueDate: addMonths(startDate, i),
      principalDue: pDue,
      interestDue: interest,
      feeDue: i === 1 ? totalFee : 0,
      penaltyAccrued: 0,
      principalPaid: 0,
      interestPaid: 0,
      feePaid: 0,
      penaltyPaid: 0,
      status: 'UPCOMING',
    });
  }

  return schedules;
}

export function previewWaterfall(
  account: CreditAccount,
  amount: number
): WaterfallAllocation {
  let remaining = Math.max(0, Math.round(amount));
  const alloc: WaterfallAllocation = {
    penalty: 0,
    fee: 0,
    interest: 0,
    principal: 0,
    overpayment: 0,
  };

  // FIFO across unpaid schedules: Penalty -> Fee -> Interest -> Principal
  for (const s of account.schedules) {
    if (remaining <= 0) break;
    if (s.status === 'PAID') continue;

    const penLeft = Math.max(0, s.penaltyAccrued - s.penaltyPaid);
    const takePen = Math.min(remaining, penLeft);
    alloc.penalty += takePen;
    remaining -= takePen;

    const feeLeft = Math.max(0, s.feeDue - s.feePaid);
    const takeFee = Math.min(remaining, feeLeft);
    alloc.fee += takeFee;
    remaining -= takeFee;

    const intLeft = Math.max(0, s.interestDue - s.interestPaid);
    const takeInt = Math.min(remaining, intLeft);
    alloc.interest += takeInt;
    remaining -= takeInt;

    const prinLeft = Math.max(0, s.principalDue - s.principalPaid);
    const takePrin = Math.min(remaining, prinLeft);
    alloc.principal += takePrin;
    remaining -= takePrin;
  }

  alloc.overpayment = remaining;
  return alloc;
}

export function getAccountTotals(account: CreditAccount) {
  let principalDue = 0;
  let principalPaid = 0;
  let interestDue = 0;
  let interestPaid = 0;
  let feeDue = 0;
  let feePaid = 0;
  let penaltyAccrued = 0;
  let penaltyPaid = 0;

  for (const s of account.schedules) {
    principalDue += s.principalDue;
    principalPaid += s.principalPaid;
    interestDue += s.interestDue;
    interestPaid += s.interestPaid;
    feeDue += s.feeDue;
    feePaid += s.feePaid;
    penaltyAccrued += s.penaltyAccrued;
    penaltyPaid += s.penaltyPaid;
  }

  // A live revolving account has no schedule: use the engine's account balances. Its due amounts
  // are what is still unpaid, so the totals billed are due + paid.
  if (account.schedules.length === 0 && account.live) {
    const l = account.live;
    principalPaid = l.paidPrincipal;
    principalDue = Math.max(0, l.principalBalance) + l.paidPrincipal;
    interestPaid = l.paidInterest;
    interestDue = l.dueInterest + l.paidInterest;
    feePaid = l.paidFee;
    feeDue = l.dueFee + l.paidFee;
    penaltyPaid = l.paidPenalty;
    penaltyAccrued = l.duePenalty + l.paidPenalty;
  }

  const outstandingPrincipal = Math.max(0, principalDue - principalPaid);
  const outstandingInterest = Math.max(0, interestDue - interestPaid);
  const outstandingFee = Math.max(0, feeDue - feePaid);
  const outstandingPenalty = Math.max(0, penaltyAccrued - penaltyPaid);
  const totalOutstanding =
    outstandingPrincipal + outstandingInterest + outstandingFee + outstandingPenalty;
  const totalPaid = principalPaid + interestPaid + feePaid + penaltyPaid;
  const totalBilled = principalDue + interestDue + feeDue + penaltyAccrued;
  const nonPrincipalCost = interestDue + feeDue + penaltyAccrued;

  return {
    principalDue,
    principalPaid,
    outstandingPrincipal,
    interestDue,
    interestPaid,
    outstandingInterest,
    feeDue,
    feePaid,
    outstandingFee,
    penaltyAccrued,
    penaltyPaid,
    outstandingPenalty,
    totalOutstanding,
    totalPaid,
    totalBilled,
    nonPrincipalCost,
  };
}

export function applyPaymentToAccount(
  account: CreditAccount,
  amount: number,
  businessDate: string,
  reference?: string
): { account: CreditAccount; payment: Payment; journal: JournalEntry } {
  const schedules = account.schedules.map((s) => ({ ...s }));
  let remaining = Math.max(0, Math.round(amount));
  const alloc: WaterfallAllocation = {
    penalty: 0,
    fee: 0,
    interest: 0,
    principal: 0,
    overpayment: 0,
  };

  for (const s of schedules) {
    if (remaining <= 0) break;
    if (s.status === 'PAID') continue;

    const penLeft = Math.max(0, s.penaltyAccrued - s.penaltyPaid);
    const takePen = Math.min(remaining, penLeft);
    s.penaltyPaid += takePen;
    alloc.penalty += takePen;
    remaining -= takePen;

    const feeLeft = Math.max(0, s.feeDue - s.feePaid);
    const takeFee = Math.min(remaining, feeLeft);
    s.feePaid += takeFee;
    alloc.fee += takeFee;
    remaining -= takeFee;

    const intLeft = Math.max(0, s.interestDue - s.interestPaid);
    const takeInt = Math.min(remaining, intLeft);
    s.interestPaid += takeInt;
    alloc.interest += takeInt;
    remaining -= takeInt;

    const prinLeft = Math.max(0, s.principalDue - s.principalPaid);
    const takePrin = Math.min(remaining, prinLeft);
    s.principalPaid += takePrin;
    alloc.principal += takePrin;
    remaining -= takePrin;

    const stillOwed =
      s.penaltyAccrued -
      s.penaltyPaid +
      (s.feeDue - s.feePaid) +
      (s.interestDue - s.interestPaid) +
      (s.principalDue - s.principalPaid);

    if (stillOwed <= 0) {
      s.status = 'PAID';
    } else if (
      s.penaltyPaid + s.feePaid + s.interestPaid + s.principalPaid >
      0
    ) {
      s.status = diffDays(s.dueDate, businessDate) > 0 ? 'OVERDUE' : 'PARTIAL';
    }
  }

  alloc.overpayment = remaining;

  const payment: Payment = {
    id: uid('PAY'),
    accountId: account.id,
    amount: Math.round(amount),
    paidAt: businessDate,
    reference: reference || `VA-${Math.floor(100000 + Math.random() * 900000)}`,
    reversed: false,
    allocation: alloc,
  };

  const allPaid = schedules.length > 0 && schedules.every((s) => s.status === 'PAID');
  const hasOverdue = schedules.some((s) => s.status === 'OVERDUE');

  const updatedAccount: CreditAccount = {
    ...account,
    schedules,
    payments: [payment, ...account.payments],
    status: allPaid
      ? 'CLOSED'
      : hasOverdue
        ? account.daysPastDue >= 90
          ? 'DEFAULT'
          : 'OVERDUE'
        : 'ACTIVE',
    daysPastDue: allPaid || !hasOverdue ? 0 : account.daysPastDue,
  };

  const lines: JournalEntry['lines'] = [
    { glAccount: '1010 · Cash / Virtual Account', debit: payment.amount, credit: 0 },
  ];
  if (alloc.principal > 0) {
    lines.push({
      glAccount: '1200 · Loan Receivable (Principal)',
      debit: 0,
      credit: alloc.principal,
    });
  }
  if (alloc.interest > 0) {
    lines.push({
      glAccount: '4100 · Interest Income',
      debit: 0,
      credit: alloc.interest,
    });
  }
  if (alloc.fee > 0) {
    lines.push({
      glAccount: '4200 · Admin & Origination Fee',
      debit: 0,
      credit: alloc.fee,
    });
  }
  if (alloc.penalty > 0) {
    lines.push({
      glAccount: '1250 · Penalty Receivable',
      debit: 0,
      credit: alloc.penalty,
    });
  }
  if (alloc.overpayment > 0) {
    lines.push({
      glAccount: '2150 · Customer Overpayment Liability',
      debit: 0,
      credit: alloc.overpayment,
    });
  }

  const journal: JournalEntry = {
    id: uid('JRN'),
    timestamp: new Date().toISOString(),
    businessDate,
    accountId: account.id,
    eventType: 'REPAYMENT',
    description: `Repayment ${payment.id} (${payment.reference}) allocated via FIFO waterfall`,
    lines,
  };

  return { account: updatedAccount, payment, journal };
}

export function runEodForAccounts(
  accounts: CreditAccount[],
  targetDate: string,
  daysAdvanced: number
): { accounts: CreditAccount[]; newJournals: JournalEntry[] } {
  const newJournals: JournalEntry[] = [];

  const updated = accounts.map((acc) => {
    if (
      acc.status === 'PENDING' ||
      acc.status === 'CLOSED' ||
      acc.status === 'FROZEN' ||
      acc.status === 'WRITTEN_OFF'
    ) {
      return acc;
    }

    const schedules = acc.schedules.map((s) => ({ ...s }));
    let maxDpd = 0;
    let totalNewPenalty = 0;
    let ojkCapHit = acc.ojkCapHit;

    // Calculate current total non-principal cost for OJK 100% cap
    let currentNonPrincipal = schedules.reduce(
      (sum, s) => sum + s.interestDue + s.feeDue + s.penaltyAccrued,
      0
    );
    const maxAllowedNonPrincipal = acc.principalAmount; // 100% of principal

    for (const s of schedules) {
      if (s.status === 'PAID') continue;
      const dpd = diffDays(s.dueDate, targetDate);
      if (dpd > 0) {
        maxDpd = Math.max(maxDpd, dpd);
        s.status = 'OVERDUE';

        const overdueBase =
          Math.max(0, s.principalDue - s.principalPaid) +
          Math.max(0, s.interestDue - s.interestPaid);

        const product = DEFAULT_PRODUCTS.find((p) => p.id === acc.productId);
        const graceDays = product?.gracePeriodDays ?? 0;
        const effectiveDpd = Math.max(0, dpd - graceDays);

        if (overdueBase > 0 && daysAdvanced > 0 && effectiveDpd > 0) {
          const chargeableDays = Math.min(daysAdvanced, effectiveDpd);
          let rawPenalty = applyRate(overdueBase, acc.dailyPenaltyRate, 1, chargeableDays);

          if (acc.ojkCapEnabled) {
            const headroom = Math.max(0, maxAllowedNonPrincipal - currentNonPrincipal);
            if (rawPenalty >= headroom) {
              rawPenalty = headroom;
              ojkCapHit = true;
            }
          }

          if (rawPenalty > 0) {
            s.penaltyAccrued += rawPenalty;
            currentNonPrincipal += rawPenalty;
            totalNewPenalty += rawPenalty;
          }
        }
      } else if (dpd === 0) {
        s.status = 'DUE';
      }
    }

    if (totalNewPenalty > 0) {
      newJournals.push({
        id: uid('JRN'),
        timestamp: new Date().toISOString(),
        businessDate: targetDate,
        accountId: acc.id,
        eventType: 'PENALTY_ACCRUAL',
        description: `EOD Penalty Accrual (+${daysAdvanced}d, DPD ${maxDpd})${ojkCapHit ? ' [OJK 100% Cap Enforced]' : ''}`,
        lines: [
          {
            glAccount: '1250 · Penalty Receivable',
            debit: totalNewPenalty,
            credit: 0,
          },
          {
            glAccount: '4300 · Late Penalty Income',
            debit: 0,
            credit: totalNewPenalty,
          },
        ],
      });
    }

    const nextStatus: AccountStatus =
      maxDpd >= 90 ? 'DEFAULT' : maxDpd > 0 ? 'OVERDUE' : 'ACTIVE';

    return {
      ...acc,
      schedules,
      daysPastDue: maxDpd,
      ojkCapHit,
      status: nextStatus,
    };
  });

  return { accounts: updated, newJournals };
}

export function createInitialSeed(businessDate: string): {
  products: Product[];
  accounts: CreditAccount[];
  journals: JournalEntry[];
} {
  const prodTerm = DEFAULT_PRODUCTS[0];
  const prodBnpl = DEFAULT_PRODUCTS[1];
  const prodVcc = DEFAULT_PRODUCTS[2];

  // Account 1: Active Term Loan with 1 payment already made
  const acc1Start = addDays(businessDate, -40);
  const acc1Schedules = generateSchedules({
    principal: 25_000_000,
    annualInterestRate: prodTerm.annualInterestRate,
    adminFeeRate: prodTerm.adminFeeRate,
    tenorMonths: 6,
    structure: prodTerm.structure,
    interestMethod: prodTerm.interestMethod,
    startDate: acc1Start,
  });

  let acc1: CreditAccount = {
    id: 'acc-9f21a0',
    accountNumber: 'CRQ-2026-0001',
    borrowerName: 'PT Nusantara Kopi Mandiri',
    borrowerEmail: 'finance' + '@' + 'nusantarakopi.example.com',
    productId: prodTerm.id,
    productName: prodTerm.name,
    structure: prodTerm.structure,
    interestMethod: prodTerm.interestMethod,
    principalAmount: 25_000_000,
    annualInterestRate: prodTerm.annualInterestRate,
    adminFeeRate: prodTerm.adminFeeRate,
    dailyPenaltyRate: prodTerm.dailyPenaltyRate,
    tenorMonths: 6,
    ojkCapEnabled: true,
    status: 'ACTIVE',
    createdAt: acc1Start,
    disbursedAt: acc1Start,
    daysPastDue: 0,
    ojkCapHit: false,
    schedules: acc1Schedules,
    payments: [],
    drawdowns: [],
  };

  const firstInstTotal =
    acc1Schedules[0].principalDue +
    acc1Schedules[0].interestDue +
    acc1Schedules[0].feeDue;
  const acc1Paid = applyPaymentToAccount(
    acc1,
    firstInstTotal,
    addDays(acc1Start, 28),
    'BCA-VA-881204'
  );
  acc1 = acc1Paid.account;

  // Account 2: Overdue BNPL showing Penalty & Waterfall immediately
  const acc2Start = addDays(businessDate, -44);
  const acc2Schedules = generateSchedules({
    principal: 4_500_000,
    annualInterestRate: prodBnpl.annualInterestRate,
    adminFeeRate: prodBnpl.adminFeeRate,
    tenorMonths: 1,
    structure: prodBnpl.structure,
    interestMethod: prodBnpl.interestMethod,
    startDate: acc2Start,
  });

  const acc2Base: CreditAccount = {
    id: 'acc-4c88b2',
    accountNumber: 'CRQ-2026-0002',
    borrowerName: 'Raka Pratama',
    borrowerEmail: 'raka.pratama' + '@' + 'example.com',
    productId: prodBnpl.id,
    productName: prodBnpl.name,
    structure: prodBnpl.structure,
    interestMethod: prodBnpl.interestMethod,
    principalAmount: 4_500_000,
    annualInterestRate: prodBnpl.annualInterestRate,
    adminFeeRate: prodBnpl.adminFeeRate,
    dailyPenaltyRate: prodBnpl.dailyPenaltyRate,
    tenorMonths: 1,
    ojkCapEnabled: true,
    status: 'ACTIVE',
    createdAt: acc2Start,
    disbursedAt: acc2Start,
    daysPastDue: 0,
    ojkCapHit: false,
    schedules: acc2Schedules,
    payments: [],
    drawdowns: [],
  };

  const eodAcc2 = runEodForAccounts([acc2Base], businessDate, 14);
  const acc2 = eodAcc2.accounts[0];

  // Account 3: Virtual Credit Card with 1 Settled + 1 Authorized Drawdown
  const acc3Start = addDays(businessDate, -12);
  const acc3Schedules = generateSchedules({
    principal: 6_000_000,
    annualInterestRate: prodVcc.annualInterestRate,
    adminFeeRate: prodVcc.adminFeeRate,
    tenorMonths: 3,
    structure: prodVcc.structure,
    interestMethod: prodVcc.interestMethod,
    startDate: acc3Start,
  });

  const acc3: CreditAccount = {
    id: 'acc-7d19e5',
    accountNumber: 'CRQ-2026-0003',
    borrowerName: 'Siti Rahmawati',
    borrowerEmail: 'siti.rahmawati' + '@' + 'example.com',
    productId: prodVcc.id,
    productName: prodVcc.name,
    structure: prodVcc.structure,
    interestMethod: prodVcc.interestMethod,
    principalAmount: 6_000_000,
    creditLimit: 20_000_000,
    annualInterestRate: prodVcc.annualInterestRate,
    adminFeeRate: prodVcc.adminFeeRate,
    dailyPenaltyRate: prodVcc.dailyPenaltyRate,
    tenorMonths: 3,
    ojkCapEnabled: true,
    status: 'ACTIVE',
    createdAt: acc3Start,
    disbursedAt: acc3Start,
    daysPastDue: 0,
    ojkCapHit: false,
    schedules: acc3Schedules,
    payments: [],
    drawdowns: [
      {
        id: 'DRW-81A2',
        accountId: 'acc-7d19e5',
        merchant: 'AWS Cloud Billing',
        amount: 6_000_000,
        status: 'SETTLED',
        createdAt: acc3Start,
      },
      {
        id: 'DRW-94C7',
        accountId: 'acc-7d19e5',
        merchant: 'Garuda Indonesia Ticketing',
        amount: 2_850_000,
        status: 'AUTHORIZED',
        createdAt: addDays(businessDate, -1),
      },
    ],
  };

  // Account 4: Pending Disbursement (ready for 1-click Disburse demo!)
  const acc4: CreditAccount = {
    id: 'acc-1b52f9',
    accountNumber: 'CRQ-2026-0004',
    borrowerName: 'CV Bintang Logistik',
    borrowerEmail: 'billing' + '@' + 'bintanglogistik.example.com',
    productId: prodTerm.id,
    productName: prodTerm.name,
    structure: prodTerm.structure,
    interestMethod: prodTerm.interestMethod,
    principalAmount: 15_000_000,
    annualInterestRate: prodTerm.annualInterestRate,
    adminFeeRate: prodTerm.adminFeeRate,
    dailyPenaltyRate: prodTerm.dailyPenaltyRate,
    tenorMonths: 6,
    ojkCapEnabled: true,
    status: 'PENDING',
    createdAt: businessDate,
    daysPastDue: 0,
    ojkCapHit: false,
    schedules: [],
    payments: [],
    drawdowns: [],
  };

  const journals: JournalEntry[] = [
    ...eodAcc2.newJournals,
    acc1Paid.journal,
    {
      id: 'JRN-SEED03',
      timestamp: new Date().toISOString(),
      businessDate: acc3Start,
      accountId: acc3.id,
      eventType: 'DRAWDOWN_SETTLED',
      description: 'VCC Drawdown DRW-81A2 settled for AWS Cloud Billing',
      lines: [
        { glAccount: '1200 · Loan Receivable (Principal)', debit: 6_000_000, credit: 0 },
        { glAccount: '1010 · Cash / Virtual Account', debit: 0, credit: 6_000_000 },
      ],
    },
    {
      id: 'JRN-SEED02',
      timestamp: new Date().toISOString(),
      businessDate: acc2Start,
      accountId: acc2.id,
      eventType: 'DISBURSEMENT',
      description: 'Disbursement of CRQ-2026-0002 (PayLater 30-Day Bullet)',
      lines: [
        { glAccount: '1200 · Loan Receivable (Principal)', debit: 4_500_000, credit: 0 },
        { glAccount: '1010 · Cash / Virtual Account', debit: 0, credit: 4_500_000 },
      ],
    },
    {
      id: 'JRN-SEED01',
      timestamp: new Date().toISOString(),
      businessDate: acc1Start,
      accountId: acc1.id,
      eventType: 'DISBURSEMENT',
      description: 'Disbursement of CRQ-2026-0001 (SME Working Capital Loan)',
      lines: [
        { glAccount: '1200 · Loan Receivable (Principal)', debit: 25_000_000, credit: 0 },
        { glAccount: '1010 · Cash / Virtual Account', debit: 0, credit: 25_000_000 },
      ],
    },
  ];

  return {
    products: DEFAULT_PRODUCTS,
    accounts: [acc1, acc2, acc3, acc4],
    journals,
  };
}
