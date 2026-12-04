package aggregate

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/oklog/ulid/v2"

	"github.com/crediq/core/internal/pkg/core-engine/domain/base"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/event"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/pkg/util/decimal"
)

var ErrMaxRestructureExceeded = errors.New("lending-engine-core:max restructure exceeded")
var ErrInsufficientLimit = errors.New("lending-engine-core:insufficient available limit")
var ErrDrawdownNotSupported = errors.New("lending-engine-core:drawdowns are only supported on STATEMENT_BASED accounts")
var ErrDrawdownNotFound = errors.New("lending-engine-core:drawdown not found error")
var ErrDrawdownNotAuthorized = errors.New("lending-engine-core:drawdown is not in AUTHORIZED state")
var ErrDrawdownAmountExceeded = errors.New("lending-engine-core:settlement amount exceeds the authorized amount")
var ErrManualTransactionNotAllowed = errors.New("lending-engine-core:manual transaction not allowed")
var ErrSettlementAmountMismatch = errors.New("lending-engine-core:settlement amount does not match the quote")
var ErrInvalidRestructure = errors.New("lending-engine-core:invalid restructure terms")
var ErrPaymentNotReversible = errors.New("lending-engine-core:payment cannot be reversed automatically")
var ErrCurrencyMismatch = errors.New("lending-engine-core:currency mismatch")

// ErrInvalidAccountState is returned when an operation is not permitted in the account's current state.
var ErrInvalidAccountState = errors.New("lending-engine-core:invalid account state")
var ErrSimulationProductOrigination = errors.New("this product is simulation-only and cannot be used for account origination")

const (
	decimalZero             = "0.0000"
	closureReasonWrittenOff = "WRITTEN_OFF"
	txnDescDisbursement     = "Loan Disbursement"
	txnDescDrawdown         = "VCC Drawdown Settlement"
	txnDescEarlySettlement  = "Early Settlement payoff"
	txnDescEarlyInterest    = "Interest earned up to early settlement"
	txnDescManualWriteOff   = "Manual account write-off"
	txnDescAutoWriteOff     = "Delinquent account write-off"
)

// defaultMinimumPaymentShare is the minimum payment used when the account has no percentage (an
// unset or zero product setting): 10% of the statement's closing balance.
var defaultMinimumPaymentShare = decimal.MustParse("0.1")

// minimumPaymentShare is the share of a statement's closing balance due as minimum payment,
// snapshotted from the product's minimum_payment_percentage (F-42).
func (c *CreditAccount) minimumPaymentShare() decimal.Money {
	share, err := decimal.Parse(c.MinimumPaymentPercentage)
	if err != nil || !share.IsPositive() {
		return defaultMinimumPaymentShare
	}
	return share
}

// snapshotMinimumPayment is the value stored on a new account: the product's percentage, or the
// 10% default when the product leaves it unset or zero.
func snapshotMinimumPayment(productValue string) string {
	share, err := decimal.Parse(productValue)
	if err != nil || !share.IsPositive() {
		share = defaultMinimumPaymentShare
	}
	return decimal.Format(share)
}

// billSettledTolerance is the residue at or below which a statement counts as paid (rows written
// by the old float code could keep 0.0001).
var billSettledTolerance = decimal.MustParse("0.0001")

type CreditAccount struct {
	base.AggregateRoot    `db:"-" json:"-"`
	ID                    string                   `db:"id" json:"id"`
	CompanyID             string                   `db:"company_id" json:"company_id"`
	ProductVersionID      string                   `db:"product_version_id" json:"product_version_id"`
	UserID                string                   `db:"user_id" json:"user_id"`
	State                 valueobject.AccountState `db:"state" json:"state"`
	CurrencyCode          string                   `db:"currency_code" json:"currency_code"`
	CreditLimit           string                   `db:"credit_limit" json:"credit_limit"`
	OriginalPrincipal     string                   `db:"original_principal" json:"original_principal"`
	EodBalancePrincipal   string                   `db:"eod_balance_principal" json:"eod_balance_principal"`
	ReservedAmount        string                   `db:"reserved_amount" json:"reserved_amount"`
	AdvancePaymentBalance string                   `db:"advance_payment_balance" json:"advance_payment_balance"`
	DaysPastDue           int                      `db:"days_past_due" json:"days_past_due"`
	DaysPastDueMax        int                      `db:"days_past_due_max" json:"days_past_due_max"`
	DaysInArrears         int                      `db:"days_in_arrears" json:"days_in_arrears"`
	DaysInArrearsMax      int                      `db:"days_in_arrears_max" json:"days_in_arrears_max"`
	RestructureCount      int                      `db:"restructure_count" json:"restructure_count"`
	NextDueDate           *time.Time               `db:"next_due_date" json:"next_due_date,omitempty"`

	LastUpdateEodBalancePrincipal               *time.Time `db:"last_update_eod_balance_principal" json:"last_update_eod_balance_principal,omitempty"`
	EodBalancePrincipalLastProcessedTransaction *time.Time `db:"eod_balance_principal_last_processed_transaction" json:"eod_balance_principal_last_processed_transaction,omitempty"`
	LastSetToArrearsDate                        *time.Time `db:"last_set_to_arrears_date" json:"last_set_to_arrears_date,omitempty"`
	LastInterestAppliedDate                     *time.Time `db:"last_interest_applied_date" json:"last_interest_applied_date,omitempty"`
	LastPenaltyAppliedDate                      *time.Time `db:"last_penalty_applied_date" json:"last_penalty_applied_date,omitempty"`
	LastAccountAppraisalDate                    *time.Time `db:"last_account_appraisal_date" json:"last_account_appraisal_date,omitempty"`

	DuePrincipal  string `db:"due_principal" json:"due_principal"`
	DueInterest   string `db:"due_interest" json:"due_interest"`
	DuePenalty    string `db:"due_penalty" json:"due_penalty"`
	DueFee        string `db:"due_fee" json:"due_fee"`
	PaidPrincipal string `db:"paid_principal" json:"paid_principal"`
	PaidInterest  string `db:"paid_interest" json:"paid_interest"`
	PaidPenalty   string `db:"paid_penalty" json:"paid_penalty"`
	PaidFee       string `db:"paid_fee" json:"paid_fee"`

	// Extension Data
	Metadata []byte `db:"metadata" json:"metadata,omitempty"`

	// Snapshotted product config fields
	RepaymentStructure            string `db:"repayment_structure" json:"repayment_structure"`
	RepaymentNumberOfInstallments int    `db:"repayment_number_of_installments" json:"repayment_number_of_installments"`
	RepaymentPeriodUnit           string `db:"repayment_period_unit" json:"repayment_period_unit"`
	InterestRate                  string `db:"interest_rate" json:"interest_rate"`
	InterestType                  string `db:"interest_type" json:"interest_type"`
	DaysInYear                    string `db:"days_in_year" json:"days_in_year"`
	PenaltyRate                   string `db:"penalty_rate" json:"penalty_rate"`
	RepaymentAllocationOrder      string `db:"repayment_allocation_order" json:"repayment_allocation_order"`
	OverpaymentHandling           string `db:"overpayment_handling" json:"overpayment_handling"`
	BillingCycleDate              int    `db:"billing_cycle_date" json:"billing_cycle_date"`
	MaxRestructureCount           int    `db:"max_restructure_count" json:"max_restructure_count"`
	ReamortizationStrategy        string `db:"reamortization_strategy" json:"reamortization_strategy"`
	RestructureFeeHandling        string `db:"restructure_fee_handling" json:"restructure_fee_handling"`
	EnableInterestPenaltyCap      bool   `db:"enable_interest_penalty_cap" json:"enable_interest_penalty_cap"`
	InterestPenaltyCapPercentage  string `db:"interest_penalty_cap_percentage" json:"interest_penalty_cap_percentage"`
	MinimumPaymentPercentage      string `db:"minimum_payment_percentage" json:"minimum_payment_percentage"`
	ArrearsTolerancePeriod        int    `db:"arrears_tolerance_period" json:"arrears_tolerance_period"`
	DefaultDPDThreshold           int    `db:"default_dpd_threshold" json:"default_dpd_threshold"`
	StatementDueDays              int    `db:"statement_due_days" json:"statement_due_days"`
	EnableJournalEntries          bool   `db:"enable_journal_entries" json:"enable_journal_entries"`
	AccountDirection              string `db:"account_direction" json:"account_direction"`
	PenaltyBookingType            string `db:"penalty_booking_type" json:"penalty_booking_type"`
	GLCashAccountCode             string `db:"gl_cash_account_code" json:"gl_cash_account_code"`
	GLPrincipalPortfolioCode      string `db:"gl_principal_portfolio_code" json:"gl_principal_portfolio_code"`
	GLInterestReceivableCode      string `db:"gl_interest_receivable_code" json:"gl_interest_receivable_code"`
	GLInterestIncomeCode          string `db:"gl_interest_income_code" json:"gl_interest_income_code"`
	GLPenaltyIncomeCode           string `db:"gl_penalty_income_code" json:"gl_penalty_income_code"`
	GLFeeIncomeCode               string `db:"gl_fee_income_code" json:"gl_fee_income_code"`
	GLBadDebtExpenseCode          string `db:"gl_bad_debt_expense_code" json:"gl_bad_debt_expense_code"`
	GLAdvancePaymentCode          string `db:"gl_advance_payment_code" json:"gl_advance_payment_code"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

func (CreditAccount) TableName() string {
	return "credit_accounts"
}

type BuildCreditAccountParams struct {
	CompanyID                     string
	ProductVersionID              string
	UserID                        string
	CurrencyCode                  string
	CreditLimit                   string
	RepaymentStructure            string
	RepaymentNumberOfInstallments int
	RepaymentPeriodUnit           string
	InterestRate                  string
	InterestType                  string
	DaysInYear                    string
	PenaltyRate                   string
	RepaymentAllocationOrder      string
	OverpaymentHandling           string
	BillingCycleDate              int
	MaxRestructureCount           int
	ReamortizationStrategy        string
	RestructureFeeHandling        string
	EnableInterestPenaltyCap      bool
	InterestPenaltyCapPercentage  string
	MinimumPaymentPercentage      string
	ArrearsTolerancePeriod        int
	DefaultDPDThreshold           int
	StatementDueDays              int
	EnableJournalEntries          bool
	AccountDirection              string
	PenaltyBookingType            string
	GLCashAccountCode             string
	GLPrincipalPortfolioCode      string
	GLInterestReceivableCode      string
	GLInterestIncomeCode          string
	GLPenaltyIncomeCode           string
	GLFeeIncomeCode               string
	GLBadDebtExpenseCode          string
	GLAdvancePaymentCode          string
	Metadata                      map[string]interface{}
}

func BuildCreditAccount(params BuildCreditAccountParams) *CreditAccount {
	metaBytes, _ := json.Marshal(params.Metadata)
	if len(metaBytes) == 0 || string(metaBytes) == "null" {
		metaBytes = []byte("{}")
	}

	return &CreditAccount{
		ID:                    ulid.Make().String(),
		CompanyID:             params.CompanyID,
		ProductVersionID:      params.ProductVersionID,
		UserID:                params.UserID,
		State:                 valueobject.AccountStatePending,
		CurrencyCode:          params.CurrencyCode,
		CreditLimit:           params.CreditLimit,
		OriginalPrincipal:     decimalZero,
		EodBalancePrincipal:   decimalZero,
		ReservedAmount:        decimalZero,
		AdvancePaymentBalance: decimalZero,
		DuePrincipal:          decimalZero,
		DueInterest:           decimalZero,
		DuePenalty:            decimalZero,
		DueFee:                decimalZero,
		PaidPrincipal:         decimalZero,
		PaidInterest:          decimalZero,
		PaidPenalty:           decimalZero,
		PaidFee:               decimalZero,

		// Snapshot configurations
		RepaymentStructure:            params.RepaymentStructure,
		RepaymentNumberOfInstallments: params.RepaymentNumberOfInstallments,
		RepaymentPeriodUnit:           params.RepaymentPeriodUnit,
		InterestRate:                  params.InterestRate,
		InterestType:                  params.InterestType,
		DaysInYear:                    params.DaysInYear,
		PenaltyRate:                   params.PenaltyRate,
		RepaymentAllocationOrder:      params.RepaymentAllocationOrder,
		OverpaymentHandling:           params.OverpaymentHandling,
		BillingCycleDate:              params.BillingCycleDate,
		MaxRestructureCount:           params.MaxRestructureCount,
		ReamortizationStrategy:        params.ReamortizationStrategy,
		RestructureFeeHandling:        params.RestructureFeeHandling,
		EnableInterestPenaltyCap:      params.EnableInterestPenaltyCap,
		InterestPenaltyCapPercentage:  params.InterestPenaltyCapPercentage,
		MinimumPaymentPercentage:      snapshotMinimumPayment(params.MinimumPaymentPercentage),
		ArrearsTolerancePeriod:        params.ArrearsTolerancePeriod,
		DefaultDPDThreshold:           params.DefaultDPDThreshold,
		StatementDueDays:              params.StatementDueDays,
		EnableJournalEntries:          params.EnableJournalEntries,
		AccountDirection:              params.AccountDirection,
		PenaltyBookingType:            params.PenaltyBookingType,
		GLCashAccountCode:             params.GLCashAccountCode,
		GLPrincipalPortfolioCode:      params.GLPrincipalPortfolioCode,
		GLInterestReceivableCode:      params.GLInterestReceivableCode,
		GLInterestIncomeCode:          params.GLInterestIncomeCode,
		GLPenaltyIncomeCode:           params.GLPenaltyIncomeCode,
		GLFeeIncomeCode:               params.GLFeeIncomeCode,
		GLBadDebtExpenseCode:          params.GLBadDebtExpenseCode,
		GLAdvancePaymentCode:          params.GLAdvancePaymentCode,

		Metadata:  metaBytes,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Disburse transitions the account from PENDING to ACTIVE and generates schedules and a disbursement transaction.
func (c *CreditAccount) Disburse(now time.Time, author string) (*entity.CreditTransaction, []entity.InstallmentSchedule, error) {
	if c.State != valueobject.AccountStatePending {
		return nil, nil, fmt.Errorf("cannot disburse: account is in state %s", c.State)
	}

	c.State = valueobject.AccountStateActive
	if c.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
		// Revolving VCC starts ACTIVE with full credit limit available until drawdowns settle
		c.OriginalPrincipal = decimalZero
		c.EodBalancePrincipal = decimalZero
	} else {
		c.OriginalPrincipal = c.CreditLimit // Assuming full limit is disbursed
		c.EodBalancePrincipal = c.CreditLimit
	}
	c.UpdatedAt = now

	// Interest runs from the day the money goes out, not from when the account row was created.
	disbursedAt := now
	c.LastInterestAppliedDate = &disbursedAt

	// A term loan or bullet loan pays out the whole amount now, so it gets a disbursement
	// ledger transaction. A revolving (statement-based) account lends nothing on activation:
	// money moves per drawdown settlement, which writes its own transaction.
	var transaction *entity.CreditTransaction
	if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
		transaction = entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, c.CreditLimit, c.CurrencyCode, txnDescDisbursement)
	}

	// Generate expected schedules based on product structure
	schedules := c.GenerateSchedules(now)
	c.capNewScheduleInterest(schedules)

	c.RaiseEvent(event.NewLoanDisbursed(
		c.ID,
		c.CompanyID,
		c.ProductVersionID,
		c.UserID,
		string(c.State),
		c.CreditLimit,
		c.CurrencyCode,
		c.RepaymentStructure,
		now,
	))

	return transaction, schedules, nil
}

// service.GenerateSchedules creates the installment schedules based on the repayment
// structure.  The actual calculation is delegated to the pure domain function
// [service.GenerateSchedules] in schedule_generator.go so that it can be tested and
// reused without a CreditAccount receiver.
func (c *CreditAccount) GenerateSchedules(startDate time.Time) []entity.InstallmentSchedule {
	return service.GenerateSchedules(service.ScheduleParams{
		CompanyID:          c.CompanyID,
		AccountID:          c.ID,
		Principal:          decimal.ParseOrZero(c.OriginalPrincipal),
		InterestRate:       decimal.ParseOrZero(c.InterestRate),
		InterestType:       c.InterestType,
		Installments:       c.RepaymentNumberOfInstallments,
		PeriodUnit:         c.RepaymentPeriodUnit,
		DaysInYear:         c.DaysInYear,
		RepaymentStructure: c.RepaymentStructure,
		StartDate:          startDate,
	})
}

// capNewScheduleInterest keeps the interest of newly generated installment schedules within the
// OJK cap (interest and penalties together at most InterestPenaltyCapPercentage x
// OriginalPrincipal), counting what the account has already accrued. No-op with the cap off.
func (c *CreditAccount) capNewScheduleInterest(schedules []entity.InstallmentSchedule) {
	if !c.EnableInterestPenaltyCap {
		return
	}
	cap := service.NewCapPolicyConfig(
		true,
		c.OriginalPrincipal, c.InterestPenaltyCapPercentage,
		c.PaidInterest, c.DueInterest, c.PaidPenalty, c.DuePenalty,
	)
	service.CapScheduledInterest(schedules, cap.CapHeadroom())
}

// ProcessInstallmentPayment allocates paymentAmt across the given schedules
// in the order defined by RepaymentAllocationOrder.
// Returns the unallocated remainder and the ledger transactions generated.
func (c *CreditAccount) ProcessInstallmentPayment(schedules []entity.InstallmentSchedule, paymentAmt decimal.Money, author string, description string) (decimal.Money, []entity.CreditTransaction) {
	remaining := decimal.Round4(paymentAmt)
	order := service.ParseAllocationOrder(c.RepaymentAllocationOrder)

	var transactions []entity.CreditTransaction
	totalPrincipalAlloc, totalIntAlloc, totalFeeAlloc, totalPenAlloc := decimal.Zero(), decimal.Zero(), decimal.Zero(), decimal.Zero()

	for i := range schedules {
		if !remaining.IsPositive() {
			break
		}
		sched := &schedules[i]
		if sched.State == valueobject.ScheduleStatePaid || sched.State == valueobject.ScheduleStateRestructured || sched.State == valueobject.ScheduleStateWrittenOff {
			continue
		}

		alloc := service.AllocateComponents(remaining, service.DueAmounts{
			Principal: decimal.ParseOrZero(sched.DuePrincipalAmt),
			Interest:  decimal.ParseOrZero(sched.DueInterestAmt),
			Fee:       decimal.ParseOrZero(sched.DueFeeAmt),
			Penalty:   decimal.ParseOrZero(sched.DuePenaltyAmt),
		}, order)
		remaining = alloc.Remaining

		sched.RecordAllocation(alloc.Principal, alloc.Interest, alloc.Fee, alloc.Penalty)

		totalPrincipalAlloc = totalPrincipalAlloc.Add(alloc.Principal)
		totalIntAlloc = totalIntAlloc.Add(alloc.Interest)
		totalFeeAlloc = totalFeeAlloc.Add(alloc.Fee)
		totalPenAlloc = totalPenAlloc.Add(alloc.Penalty)

		// Each allocation transaction records the schedule it was applied to, so that a
		// payment reversal can find and unwind exactly what this payment changed.
		scheduleID := sched.ID
		repayment := func(txnType valueobject.TransactionType, amount decimal.Money) entity.CreditTransaction {
			txn := *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, txnType, decimal.Format(amount), c.CurrencyCode, description)
			txn.ScheduleID = &scheduleID
			return txn
		}
		if alloc.Penalty.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPenalty, alloc.Penalty))
		}
		if alloc.Fee.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentFee, alloc.Fee))
		}
		if alloc.Interest.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentInterest, alloc.Interest))
		}
		if alloc.Principal.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPrincipal, alloc.Principal))
		}
	}

	c.RecordAllocation(totalPrincipalAlloc, totalIntAlloc, totalFeeAlloc, totalPenAlloc)

	// The principal balance moves at the moment of payment. The EOD no longer derives it
	// from transactions (that double counted disbursements and statement repayments).
	if totalPrincipalAlloc.IsPositive() {
		c.reducePrincipalBalance(totalPrincipalAlloc)
	}

	return remaining, transactions
}

// reducePrincipalBalance lowers the outstanding principal, never below zero.
func (c *CreditAccount) reducePrincipalBalance(amount decimal.Money) {
	c.EodBalancePrincipal = decimal.Format(decimal.NonNegative(decimal.ParseOrZero(c.EodBalancePrincipal).Sub(amount)))
}

// moveToPaid adds amount to paid and subtracts it from due (amount may be negative to undo).
func moveToPaid(paid, due *string, amount decimal.Money) {
	if amount.IsZero() {
		return
	}
	*paid = decimal.Format(decimal.ParseOrZero(*paid).Add(amount))
	*due = decimal.Format(decimal.ParseOrZero(*due).Sub(amount))
}

// RecordAllocation applies allocated amounts to the aggregate account level fields
func (c *CreditAccount) RecordAllocation(principal, interest, fee, penalty decimal.Money) {
	moveToPaid(&c.PaidPenalty, &c.DuePenalty, decimal.NonNegative(penalty))
	moveToPaid(&c.PaidFee, &c.DueFee, decimal.NonNegative(fee))
	moveToPaid(&c.PaidInterest, &c.DueInterest, decimal.NonNegative(interest))
	moveToPaid(&c.PaidPrincipal, &c.DuePrincipal, decimal.NonNegative(principal))
	c.UpdatedAt = time.Now()
}

func (c *CreditAccount) RecordRepaymentApplied(
	paymentID string,
	amount string,
	currency string,
	paymentDate time.Time,
	paymentMethod string,
	principalApplied, interestApplied, penaltyApplied, feeApplied string,
	externalReference string,
	closureReason string,
) {
	c.RaiseEvent(event.NewPaymentReceived(
		paymentID,
		c.ID,
		c.CompanyID,
		amount,
		currency,
		paymentDate,
		paymentMethod,
		principalApplied,
		interestApplied,
		penaltyApplied,
		feeApplied,
		string(c.State),
		externalReference,
	))
	if c.State == valueobject.AccountStateClosed {
		c.RaiseEvent(event.NewAccountClosed(c.ID, c.CompanyID, paymentDate, closureReason, c.PaidPrincipal, c.PaidInterest, c.PaidPenalty, c.PaidFee))
	}
}

func (c *CreditAccount) RecordPaymentReversed(
	paymentID string,
	reversalPaymentID string,
	reversalReference string,
	amountReversed string,
	currency string,
	reversalReason string,
	principalReversed, interestReversed, penaltyReversed string,
	reversedAt time.Time,
) {
	c.RaiseEvent(event.NewPaymentReversed(
		paymentID,
		c.ID,
		c.CompanyID,
		reversalPaymentID,
		reversalReference,
		amountReversed,
		currency,
		reversalReason,
		principalReversed,
		interestReversed,
		penaltyReversed,
		reversedAt,
	))
}

// UnwindAllocation removes allocated amounts from the aggregate account level fields
func (c *CreditAccount) UnwindAllocation(principal, interest, fee, penalty decimal.Money) {
	moveToPaid(&c.PaidPenalty, &c.DuePenalty, decimal.NonNegative(penalty).Neg())
	moveToPaid(&c.PaidFee, &c.DueFee, decimal.NonNegative(fee).Neg())
	moveToPaid(&c.PaidInterest, &c.DueInterest, decimal.NonNegative(interest).Neg())
	moveToPaid(&c.PaidPrincipal, &c.DuePrincipal, decimal.NonNegative(principal).Neg())
	c.UpdatedAt = time.Now()
}

// ProcessOverpayment handles excess payment amounts. An empty or unknown handling mode is
// treated as ADVANCE_PAYMENT so that money received is never silently dropped.
func (c *CreditAccount) ProcessOverpayment(unallocated decimal.Money) error {
	_, _ = c.processOverpayment(unallocated)
	return nil
}

// processOverpayment applies an overpayment and returns how much reduced principal and how much is
// held as an advance. With PRINCIPAL_REDUCTION an installment or bullet loan can only reduce what is
// still owed; the rest is held as an advance (owed to the borrower) instead of disappearing.
// Revolving statement-based accounts (like VCC) may go to a negative principal (a credit balance).
func (c *CreditAccount) processOverpayment(unallocated decimal.Money) (toPrincipal, toAdvance decimal.Money) {
	toPrincipal, toAdvance = decimal.Zero(), decimal.Zero()
	if !unallocated.IsPositive() {
		return toPrincipal, toAdvance
	}
	if c.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
		toPrincipal = unallocated
		if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
			toPrincipal = decimal.Min(unallocated, decimal.NonNegative(decimal.ParseOrZero(c.EodBalancePrincipal)))
		}
		toAdvance = unallocated.Sub(toPrincipal)
	} else {
		toAdvance = unallocated
	}
	c.EodBalancePrincipal = decimal.Format(decimal.ParseOrZero(c.EodBalancePrincipal).Sub(toPrincipal))
	c.AdvancePaymentBalance = decimal.Format(decimal.ParseOrZero(c.AdvancePaymentBalance).Add(toAdvance))
	c.UpdatedAt = time.Now()
	return toPrincipal, toAdvance
}

// ApplyOverpayment applies the unallocated part of a payment to the account and returns the ledger
// transactions that record it (none when there is nothing to apply). OVERPAYMENT is the part handled
// as the product says (principal reduction, or an advance under ADVANCE_PAYMENT);
// OVERPAYMENT_ADVANCE is the excess of a principal reduction beyond the principal owed, held as an
// advance. It is the single place where an overpayment changes balances.
func (c *CreditAccount) ApplyOverpayment(unallocated decimal.Money, description string) ([]entity.CreditTransaction, error) {
	unallocated = decimal.Round4(unallocated)
	if !unallocated.IsPositive() {
		return nil, nil
	}
	toPrincipal, toAdvance := c.processOverpayment(unallocated)
	var txns []entity.CreditTransaction
	if c.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
		if toPrincipal.IsPositive() {
			txns = append(txns, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeOverpayment, decimal.Format(toPrincipal), c.CurrencyCode, description+" - Overpayment"))
		}
		if toAdvance.IsPositive() {
			txns = append(txns, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeOverpaymentAdvance, decimal.Format(toAdvance), c.CurrencyCode, description+" - Overpayment held as advance"))
		}
		return txns, nil
	}
	return append(txns, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeOverpayment, decimal.Format(toAdvance), c.CurrencyCode, description+" - Overpayment")), nil
}

// CheckForClosure checks if all schedules are paid and closes the account if so
func (c *CreditAccount) CheckForClosure(schedules []entity.InstallmentSchedule) {
	// Revolving accounts never auto-close when schedules/statements are paid
	if c.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
		return
	}

	allPaid := true
	for _, s := range schedules {
		if s.State != valueobject.ScheduleStatePaid && s.State != valueobject.ScheduleStateRestructured {
			allPaid = false
			break
		}
	}
	if allPaid && c.State != valueobject.AccountStateClosed {
		c.State = valueobject.AccountStateClosed
		c.UpdatedAt = time.Now()
	}
}

// BeginEOD records the business day an end-of-day run processes (LastAccountAppraisalDate) and
// reports whether the run should go ahead. A day earlier than one already processed is skipped: a
// delayed or replayed queue message must not wind days past due and lateness back. A rerun on the
// same day goes ahead; interest, penalty and statements have their own same-day guards.
func (c *CreditAccount) BeginEOD(now time.Time) bool {
	nowUTC := now.UTC()
	day := time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day(), 0, 0, 0, 0, time.UTC)
	if c.LastAccountAppraisalDate != nil {
		lastUTC := c.LastAccountAppraisalDate.UTC()
		lastDay := time.Date(lastUTC.Year(), lastUTC.Month(), lastUTC.Day(), 0, 0, 0, 0, time.UTC)
		if day.Before(lastDay) {
			return false
		}
	}
	c.LastAccountAppraisalDate = &day
	return true
}

// UpdateEodBalance updates the principal balance using the transaction watermark to prevent double counting
func (c *CreditAccount) UpdateEodBalance(netPrincipalDelta decimal.Money, latestTxnDate time.Time) {
	c.EodBalancePrincipal = decimal.Format(decimal.ParseOrZero(c.EodBalancePrincipal).Add(netPrincipalDelta))

	c.EodBalancePrincipalLastProcessedTransaction = &latestTxnDate
	now := time.Now()
	c.LastUpdateEodBalancePrincipal = &now
	c.UpdatedAt = now
}

// ---------------------------------------------------------
// EOD & Reconciliation Methods
// ---------------------------------------------------------

// LateDetection scans schedules and sets account to IN_ARREARS if there are late schedules
func (c *CreditAccount) LateDetection(schedules []entity.InstallmentSchedule, now time.Time) {
	if c.State == valueobject.AccountStateClosed || c.State == valueobject.AccountStatePending {
		return
	}

	maxDaysPastDue := 0
	for i := range schedules {
		sched := &schedules[i]
		sched.CalculateDue(now)
		if sched.State == valueobject.ScheduleStateLate {
			if sched.DaysPastDue > maxDaysPastDue {
				maxDaysPastDue = sched.DaysPastDue
			}
		}
	}

	dpdChanged := (c.DaysPastDue != maxDaysPastDue)
	c.DaysPastDue = maxDaysPastDue
	if c.DaysPastDue > c.DaysPastDueMax {
		c.DaysPastDueMax = c.DaysPastDue
		dpdChanged = true
	}
	c.DaysInArrears = maxDaysPastDue
	if c.DaysInArrears > c.DaysInArrearsMax {
		c.DaysInArrearsMax = c.DaysInArrears
		dpdChanged = true
	}

	if dpdChanged {
		c.UpdatedAt = now
	}

	c.recalculateAccountState(now)
}

// earnedInterest is the interest of the installment schedules earned by now. Restructured
// installments are closed; only the interest that was paid on them counts.
func earnedInterest(schedules []entity.InstallmentSchedule, now time.Time) decimal.Money {
	total := decimal.Zero()
	for _, s := range schedules {
		if s.State == valueobject.ScheduleStateRestructured {
			total = total.Add(decimal.ParseOrZero(s.PaidInterestAmt))
			continue
		}
		total = total.Add(service.EarnedScheduleInterest(s, now))
	}
	return total
}

// RecognizeEarnedInterest records in the ledger the schedule interest earned since the last run
// (INTEREST_ACCRUAL: DR interest receivable, CR interest income) for installment and bullet
// accounts. recognizedSoFar is the sum of the account's earlier INTEREST_ACCRUAL transactions.
//
// It does not change what the borrower owes: that is the interest on the schedule, fixed when the
// schedule is made (F-17). It used to add daily interest on the balance on top of the scheduled
// interest for DECLINING_BALANCE, charging interest twice, and FLAT interest was never recognised
// as income at all. Nothing is recognised in DEFAULT or FROZEN (non-accrual).
func (c *CreditAccount) RecognizeEarnedInterest(schedules []entity.InstallmentSchedule, recognizedSoFar decimal.Money, now time.Time, description string) []entity.CreditTransaction {
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return nil
	}
	if c.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
		return nil // revolving interest accrues on statements, see AccrueInterestStatement
	}
	delta := decimal.Round4(earnedInterest(schedules, now).Sub(recognizedSoFar))
	if !delta.IsPositive() {
		return nil
	}
	c.LastInterestAppliedDate = &now
	c.UpdatedAt = now
	txn := entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, decimal.Format(delta), c.CurrencyCode, description)
	return []entity.CreditTransaction{*txn}
}

// AccruePenalty accrues penalties across all schedules.
// No penalty is accrued when the account is FROZEN or DEFAULT.
func (c *CreditAccount) AccruePenalty(schedules []entity.InstallmentSchedule, now time.Time, author string, description string) []entity.CreditTransaction {
	var transactions []entity.CreditTransaction
	// Accruals are frozen in DEFAULT and FROZEN states.
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return transactions
	}
	penaltyRate := decimal.ParseOrZero(c.PenaltyRate)
	if !penaltyRate.IsPositive() {
		return transactions
	}

	// The interest side of the cap is what the schedule commits the borrower to over the loan, not
	// only what is billed so far; otherwise penalties take the room future interest needs.
	interestCommitted := decimal.Max(
		decimal.ParseOrZero(c.PaidInterest).Add(decimal.ParseOrZero(c.DueInterest)),
		service.ScheduledInterestCommitment(schedules),
	)
	cap := service.NewCapPolicyConfig(
		c.EnableInterestPenaltyCap,
		c.OriginalPrincipal, c.InterestPenaltyCapPercentage,
		"0", decimal.Format(interestCommitted), c.PaidPenalty, c.DuePenalty,
	)
	if cap.IsCapped() {
		return transactions // Already capped
	}

	totalPenaltyAccrued := decimal.Zero()
	for i := range schedules {
		sched := &schedules[i]
		var amt decimal.Money
		if c.EnableInterestPenaltyCap {
			amt = sched.AccruePenaltyCapped(penaltyRate, now, cap.CapHeadroom().Sub(totalPenaltyAccrued))
		} else {
			amt = sched.AccruePenalty(penaltyRate, now)
		}
		totalPenaltyAccrued = totalPenaltyAccrued.Add(amt)
	}

	if totalPenaltyAccrued.IsPositive() {
		c.DuePenalty = decimal.Format(decimal.ParseOrZero(c.DuePenalty).Add(totalPenaltyAccrued))
		c.UpdatedAt = now

		// Ledger entry for penalty accrual
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypePenaltyAccrual, decimal.Format(totalPenaltyAccrued), c.CurrencyCode, description))
	}
	return transactions
}

// componentTotals sums the due and paid amounts of bills.
type componentTotals struct {
	duePrincipal, dueInterest, dueFee, duePenalty     decimal.Money
	paidPrincipal, paidInterest, paidFee, paidPenalty decimal.Money
}

func (t *componentTotals) add(dp, di, df, dpe, pp, pi, pf, ppe string) {
	t.duePrincipal = t.duePrincipal.Add(decimal.ParseOrZero(dp))
	t.dueInterest = t.dueInterest.Add(decimal.ParseOrZero(di))
	t.dueFee = t.dueFee.Add(decimal.ParseOrZero(df))
	t.duePenalty = t.duePenalty.Add(decimal.ParseOrZero(dpe))
	t.paidPrincipal = t.paidPrincipal.Add(decimal.ParseOrZero(pp))
	t.paidInterest = t.paidInterest.Add(decimal.ParseOrZero(pi))
	t.paidFee = t.paidFee.Add(decimal.ParseOrZero(pf))
	t.paidPenalty = t.paidPenalty.Add(decimal.ParseOrZero(ppe))
}

func (c *CreditAccount) setTotals(t componentTotals) {
	c.DuePrincipal, c.DueInterest = decimal.Format(t.duePrincipal), decimal.Format(t.dueInterest)
	c.DueFee, c.DuePenalty = decimal.Format(t.dueFee), decimal.Format(t.duePenalty)
	c.PaidPrincipal, c.PaidInterest = decimal.Format(t.paidPrincipal), decimal.Format(t.paidInterest)
	c.PaidFee, c.PaidPenalty = decimal.Format(t.paidFee), decimal.Format(t.paidPenalty)
}

// UpdateDueAmounts reconciles total due amounts from all active (non-restructured) schedules
func (c *CreditAccount) UpdateDueAmounts(schedules []entity.InstallmentSchedule) {
	var t componentTotals
	for _, s := range schedules {
		if s.State == valueobject.ScheduleStateRestructured {
			continue
		}
		t.add(s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt, s.PaidPrincipalAmt, s.PaidInterestAmt, s.PaidFeeAmt, s.PaidPenaltyAmt)
	}
	c.setTotals(t)
}

// ---------------------------------------------------------
// STATEMENT-BASED (Revolving) Methods
// ---------------------------------------------------------

// GenerateBillingStatement generates a new billing statement if today is the billing cycle date
func (c *CreditAccount) GenerateBillingStatement(now time.Time, unbilledTxns []entity.CreditTransaction) *entity.BillingStatement {
	if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) || c.BillingCycleDate <= 0 {
		return nil
	}

	// Check if today is the billing day. A cycle day that does not exist this month (the 31st in
	// April, the 29th to 31st in February) falls on the last day of the month, so the statement
	// is not skipped.
	if !IsBillingDay(now, c.BillingCycleDate) {
		return nil
	}

	totalPrincipal, totalInterest, totalFees, totalPenalties, totalPayments := decimal.Zero(), decimal.Zero(), decimal.Zero(), decimal.Zero(), decimal.Zero()

	// Aggregate unbilled transactions
	for _, txn := range unbilledTxns {
		amt := decimal.ParseOrZero(txn.Amount)
		if txn.EntryType == valueobject.EntryTypeDebit {
			switch txn.TransactionType {
			case valueobject.TransactionTypeDisbursement:
				totalPrincipal = totalPrincipal.Add(amt)
			case valueobject.TransactionTypeFeeCharge:
				totalFees = totalFees.Add(amt)
			case valueobject.TransactionTypeInterestAccrual:
				totalInterest = totalInterest.Add(amt)
			case valueobject.TransactionTypePenaltyAccrual:
				totalPenalties = totalPenalties.Add(amt)
			}
		} else { // Credit
			totalPayments = totalPayments.Add(amt)
		}
	}

	principalStr := decimal.Format(totalPrincipal)
	interestStr := decimal.Format(totalInterest)
	feesStr := decimal.Format(totalFees)
	penaltiesStr := decimal.Format(totalPenalties)
	paymentsStr := decimal.Format(totalPayments)

	// Due date is driven by the product's statement_due_days config (default 15 if not set).
	dueDays := c.StatementDueDays
	if dueDays <= 0 {
		dueDays = 15
	}
	dueDate := now.AddDate(0, 0, dueDays)

	totalDue := decimal.NonNegative(decimal.Sum(totalPrincipal, totalInterest, totalFees, totalPenalties).Sub(totalPayments))

	// Deduct in-cycle payments from Due*Amt in waterfall order (penalty -> fee -> interest -> principal)
	// so cycle payments are not double-billed when the statement is issued.
	remPay := totalPayments
	deduct := func(due decimal.Money) decimal.Money {
		if !remPay.IsPositive() || !due.IsPositive() {
			return due
		}
		applied := decimal.Min(due, remPay)
		remPay = remPay.Sub(applied)
		return due.Sub(applied)
	}
	duePenalties := deduct(totalPenalties)
	dueFees := deduct(totalFees)
	dueInterest := deduct(totalInterest)
	duePrincipal := deduct(totalPrincipal)

	statement := &entity.BillingStatement{
		ID:                ulid.Make().String(),
		CompanyID:         c.CompanyID,
		AccountID:         c.ID,
		StatementDate:     now,
		DueDate:           dueDate,
		State:             valueobject.StatementStateIssued,
		PreviousBalance:   decimalZero,
		TotalTransactions: principalStr,
		TotalPayments:     paymentsStr,
		TotalFees:         feesStr,
		TotalInterest:     interestStr,
		TotalPenalties:    penaltiesStr,
		ClosingBalance:    decimal.Format(totalDue),
		MinimumPaymentDue: decimal.Format(decimal.Round4(totalDue.Mul(c.minimumPaymentShare()))),
		DuePrincipalAmt:   decimal.Format(duePrincipal),
		DueInterestAmt:    decimal.Format(dueInterest),
		DueFeeAmt:         decimal.Format(dueFees),
		DuePenaltyAmt:     decimal.Format(duePenalties),
		PaidPrincipalAmt:  decimalZero,
		PaidInterestAmt:   decimalZero,
		PaidFeeAmt:        decimalZero,
		PaidPenaltyAmt:    decimalZero,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	c.RaiseEvent(event.NewStatementIssued(statement.ID, c.ID, c.CompanyID, statement.StatementDate, statement.DueDate))

	return statement
}

// LateDetectionStatement scans statements and sets account to IN_ARREARS if there are late statements
func (c *CreditAccount) LateDetectionStatement(statements []entity.BillingStatement, now time.Time) {
	if c.State == valueobject.AccountStateClosed || c.State == valueobject.AccountStatePending {
		return
	}

	maxDaysPastDue := 0
	for i := range statements {
		stmt := &statements[i]
		stmt.CalculateDue(now)
		if stmt.State == valueobject.StatementStateOverdue {
			if stmt.DaysPastDue > maxDaysPastDue {
				maxDaysPastDue = stmt.DaysPastDue
			}
		}
	}

	dpdChanged := (c.DaysPastDue != maxDaysPastDue)
	c.DaysPastDue = maxDaysPastDue
	if c.DaysPastDue > c.DaysPastDueMax {
		c.DaysPastDueMax = c.DaysPastDue
		dpdChanged = true
	}
	c.DaysInArrears = maxDaysPastDue
	if c.DaysInArrears > c.DaysInArrearsMax {
		c.DaysInArrearsMax = c.DaysInArrears
		dpdChanged = true
	}

	if dpdChanged {
		c.UpdatedAt = now
	}

	c.recalculateAccountState(now)
}

// AccrueInterestStatement calculates daily interest for STATEMENT_BASED DECLINING_BALANCE accounts.
// No interest is accrued when the account is FROZEN or DEFAULT.
func (c *CreditAccount) AccrueInterestStatement(statements []entity.BillingStatement, now time.Time, author string, description string) []entity.CreditTransaction {
	var transactions []entity.CreditTransaction
	// Accruals are frozen in DEFAULT and FROZEN states.
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return transactions
	}
	if c.InterestType != string(valueobject.InterestTypeDecliningBalance) {
		return transactions
	}

	rate := decimal.ParseOrZero(c.InterestRate)
	if !rate.IsPositive() {
		return transactions
	}

	daysInYear := service.DaysInYear(c.DaysInYear, now)

	lastDate := c.CreatedAt
	if c.LastInterestAppliedDate != nil {
		lastDate = *c.LastInterestAppliedDate
	}

	calc := service.ComputeDailyInterest(decimal.ParseOrZero(c.EodBalancePrincipal), rate, daysInYear, lastDate, now)
	interestAccrued := calc.Amount
	if !interestAccrued.IsPositive() {
		return transactions
	}

	cap := service.NewCapPolicyConfig(
		c.EnableInterestPenaltyCap,
		c.OriginalPrincipal, c.InterestPenaltyCapPercentage,
		c.PaidInterest, c.DueInterest, c.PaidPenalty, c.DuePenalty,
	)
	if cap.IsCapped() {
		return transactions // Already capped
	}
	interestAccrued = cap.ApplyCap(interestAccrued)
	if !interestAccrued.IsPositive() {
		return transactions
	}

	// Distribute to the latest UNPAID statement if any
	for i := len(statements) - 1; i >= 0; i-- {
		stmt := &statements[i]
		if stmt.State != valueobject.StatementStatePaid && stmt.State != valueobject.StatementStateWrittenOff {
			stmt.DueInterestAmt = decimal.Format(decimal.ParseOrZero(stmt.DueInterestAmt).Add(interestAccrued))
			stmt.TotalInterest = decimal.Format(decimal.ParseOrZero(stmt.TotalInterest).Add(interestAccrued))
			stmt.UpdatedAt = now
			break
		}
	}

	c.DueInterest = decimal.Format(decimal.ParseOrZero(c.DueInterest).Add(interestAccrued))
	c.LastInterestAppliedDate = &now
	c.UpdatedAt = now

	txn := entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, decimal.Format(interestAccrued), c.CurrencyCode, description)
	return append(transactions, *txn)
}

// AccruePenaltyStatement accrues penalties based on the total overdue principal across all statements.
// No penalty is accrued when the account is FROZEN or DEFAULT.
func (c *CreditAccount) AccruePenaltyStatement(statements []entity.BillingStatement, now time.Time, author string, description string) []entity.CreditTransaction {
	var transactions []entity.CreditTransaction
	// Accruals are frozen in DEFAULT and FROZEN states.
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return transactions
	}
	penaltyRate := decimal.ParseOrZero(c.PenaltyRate)
	if !penaltyRate.IsPositive() {
		return transactions
	}

	// Ensure we only accrue once per day
	currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if c.LastPenaltyAppliedDate != nil {
		lastAppliedDay := time.Date(c.LastPenaltyAppliedDate.Year(), c.LastPenaltyAppliedDate.Month(), c.LastPenaltyAppliedDate.Day(), 0, 0, 0, 0, c.LastPenaltyAppliedDate.Location())
		if !currentDay.After(lastAppliedDay) {
			return transactions // Already applied today
		}
	}

	cap := service.NewCapPolicyConfig(
		c.EnableInterestPenaltyCap,
		c.OriginalPrincipal, c.InterestPenaltyCapPercentage,
		c.PaidInterest, c.DueInterest, c.PaidPenalty, c.DuePenalty,
	)
	if cap.IsCapped() {
		return transactions // Already capped
	}
	totalPenaltyAccrued := decimal.Zero()

	for i := range statements {
		stmt := &statements[i]
		if stmt.State != valueobject.StatementStateOverdue || stmt.DaysPastDue <= 0 {
			continue
		}

		duePrincipal := decimal.ParseOrZero(stmt.DuePrincipalAmt)
		if !duePrincipal.IsPositive() {
			continue
		}
		penaltyAmt := service.ComputePenaltyForPrincipal(duePrincipal, penaltyRate, cap.CapHeadroom().Sub(totalPenaltyAccrued))
		if penaltyAmt.IsPositive() {
			totalPenaltyAccrued = totalPenaltyAccrued.Add(penaltyAmt)

			// Update statement snapshot for reporting
			stmt.DuePenaltyAmt = decimal.Format(decimal.ParseOrZero(stmt.DuePenaltyAmt).Add(penaltyAmt))
			stmt.TotalPenalties = decimal.Format(decimal.ParseOrZero(stmt.TotalPenalties).Add(penaltyAmt))
			stmt.LastPenaltyAppliedDate = &now
		}
	}

	if totalPenaltyAccrued.IsPositive() {
		c.DuePenalty = decimal.Format(decimal.ParseOrZero(c.DuePenalty).Add(totalPenaltyAccrued))
		c.LastPenaltyAppliedDate = &now
		c.UpdatedAt = now

		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypePenaltyAccrual, decimal.Format(totalPenaltyAccrued), c.CurrencyCode, description))
	}

	return transactions
}

// UpdateDueAmountsStatement reconciles total due amounts from all statements
func (c *CreditAccount) UpdateDueAmountsStatement(statements []entity.BillingStatement) {
	var t componentTotals
	for _, s := range statements {
		if s.State == valueobject.StatementStateUnbilled {
			continue
		}
		t.add(s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt, s.PaidPrincipalAmt, s.PaidInterestAmt, s.PaidFeeAmt, s.PaidPenaltyAmt)
	}
	c.setTotals(t)
}

// ProcessStatementPayment allocates paymentAmt to billing statements in
// the order defined by RepaymentAllocationOrder.
// Returns the unallocated remainder and the ledger transactions generated.
func (c *CreditAccount) ProcessStatementPayment(statements []entity.BillingStatement, paymentAmt decimal.Money, author string, description string) (decimal.Money, []entity.CreditTransaction) {
	remaining := decimal.Round4(paymentAmt)
	order := service.ParseAllocationOrder(c.RepaymentAllocationOrder)

	var transactions []entity.CreditTransaction
	totalPrincipalAlloc := decimal.Zero()

	for i := range statements {
		if !remaining.IsPositive() {
			break
		}
		stmt := &statements[i]
		if stmt.State == valueobject.StatementStatePaid || stmt.State == valueobject.StatementStateUnbilled || stmt.State == valueobject.StatementStateWrittenOff {
			continue
		}

		alloc := service.AllocateComponents(remaining, service.DueAmounts{
			Principal: decimal.ParseOrZero(stmt.DuePrincipalAmt),
			Interest:  decimal.ParseOrZero(stmt.DueInterestAmt),
			Fee:       decimal.ParseOrZero(stmt.DueFeeAmt),
			Penalty:   decimal.ParseOrZero(stmt.DuePenaltyAmt),
		}, order)
		remaining = alloc.Remaining

		// Apply allocations to the statement fields
		moveToPaid(&stmt.PaidPenaltyAmt, &stmt.DuePenaltyAmt, alloc.Penalty)
		moveToPaid(&stmt.PaidFeeAmt, &stmt.DueFeeAmt, alloc.Fee)
		moveToPaid(&stmt.PaidInterestAmt, &stmt.DueInterestAmt, alloc.Interest)
		moveToPaid(&stmt.PaidPrincipalAmt, &stmt.DuePrincipalAmt, alloc.Principal)
		totalPrincipalAlloc = totalPrincipalAlloc.Add(alloc.Principal)

		// One transaction per component per statement, each linked to the statement, so a
		// reversal can unwind this payment statement by statement.
		statementID := stmt.ID
		repayment := func(txnType valueobject.TransactionType, amount decimal.Money) entity.CreditTransaction {
			txn := *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, txnType, decimal.Format(amount), c.CurrencyCode, description)
			txn.StatementID = &statementID
			return txn
		}
		if alloc.Penalty.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPenalty, alloc.Penalty))
		}
		if alloc.Fee.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentFee, alloc.Fee))
		}
		if alloc.Interest.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentInterest, alloc.Interest))
		}
		if alloc.Principal.IsPositive() {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPrincipal, alloc.Principal))
		}

		// Update statement totals
		stmt.TotalPayments = decimal.Format(decimal.ParseOrZero(stmt.TotalPayments).Add(alloc.Total()))

		// Transition statement state
		remainingDue := decimal.Sum(decimal.ParseOrZero(stmt.DuePrincipalAmt), decimal.ParseOrZero(stmt.DueInterestAmt), decimal.ParseOrZero(stmt.DueFeeAmt), decimal.ParseOrZero(stmt.DuePenaltyAmt))
		if remainingDue.LessThanOrEqual(billSettledTolerance) {
			stmt.State = valueobject.StatementStatePaid
		} else if stmt.State == valueobject.StatementStateIssued || stmt.State == valueobject.StatementStateOverdue {
			stmt.State = valueobject.StatementStatePartiallyPaid
		}
		stmt.UpdatedAt = time.Now()
	}

	if totalPrincipalAlloc.IsPositive() {
		c.reducePrincipalBalance(totalPrincipalAlloc)
	}

	c.UpdateDueAmountsStatement(statements)
	c.UpdatedAt = time.Now()

	// Overpayment is applied once, by ApplyOverpayment, called by the use case for both
	// repayment structures. It is deliberately not handled here.
	return remaining, transactions
}

// ReverseInstallmentPayment reverses allocations made by a payment across schedules
func (c *CreditAccount) ReverseInstallmentPayment(schedules []entity.InstallmentSchedule, reversedTxns []entity.CreditTransaction) {
	for _, txn := range reversedTxns {
		if txn.ScheduleID == nil {
			continue
		}
		var targetSched *entity.InstallmentSchedule
		for i := range schedules {
			if schedules[i].ID == *txn.ScheduleID {
				targetSched = &schedules[i]
				break
			}
		}
		if targetSched == nil {
			continue
		}
		amt := decimal.ParseOrZero(txn.Amount)
		z := decimal.Zero()

		switch txn.TransactionType {
		case valueobject.TransactionTypeRepaymentPrincipal:
			targetSched.UnwindAllocation(amt, z, z, z)
			c.UnwindAllocation(amt, z, z, z)
			c.EodBalancePrincipal = decimal.Format(decimal.ParseOrZero(c.EodBalancePrincipal).Add(amt))
		case valueobject.TransactionTypeRepaymentInterest:
			targetSched.UnwindAllocation(z, amt, z, z)
			c.UnwindAllocation(z, amt, z, z)
		case valueobject.TransactionTypeRepaymentFee:
			targetSched.UnwindAllocation(z, z, amt, z)
			c.UnwindAllocation(z, z, amt, z)
		case valueobject.TransactionTypeRepaymentPenalty:
			targetSched.UnwindAllocation(z, z, z, amt)
			c.UnwindAllocation(z, z, z, amt)
		}
	}

	c.unwindOverpayments(reversedTxns)

	c.UpdateDueAmounts(schedules)
	c.UpdatedAt = time.Now()
}

// ReverseStatementPayment reverses allocations made by a payment across billing statements
func (c *CreditAccount) ReverseStatementPayment(statements []entity.BillingStatement, reversedTxns []entity.CreditTransaction) {
	for _, txn := range reversedTxns {
		if txn.StatementID == nil {
			continue
		}
		var targetStmt *entity.BillingStatement
		for i := range statements {
			if statements[i].ID == *txn.StatementID {
				targetStmt = &statements[i]
				break
			}
		}
		if targetStmt == nil {
			continue
		}
		amt := decimal.ParseOrZero(txn.Amount)
		z := decimal.Zero()

		switch txn.TransactionType {
		case valueobject.TransactionTypeRepaymentPrincipal:
			targetStmt.UnwindAllocation(amt, z, z, z)
			c.UnwindAllocation(amt, z, z, z)
			c.EodBalancePrincipal = decimal.Format(decimal.ParseOrZero(c.EodBalancePrincipal).Add(amt))
		case valueobject.TransactionTypeRepaymentInterest:
			targetStmt.UnwindAllocation(z, amt, z, z)
			c.UnwindAllocation(z, amt, z, z)
		case valueobject.TransactionTypeRepaymentFee:
			targetStmt.UnwindAllocation(z, z, amt, z)
			c.UnwindAllocation(z, z, amt, z)
		case valueobject.TransactionTypeRepaymentPenalty:
			targetStmt.UnwindAllocation(z, z, z, amt)
			c.UnwindAllocation(z, z, z, amt)
		}
	}

	c.unwindOverpayments(reversedTxns)

	c.UpdateDueAmountsStatement(statements)
	c.UpdatedAt = time.Now()
}

// unwindOverpayments undoes the OVERPAYMENT transactions of a reversed payment.
func (c *CreditAccount) unwindOverpayments(reversedTxns []entity.CreditTransaction) {
	for _, txn := range reversedTxns {
		amt := decimal.ParseOrZero(txn.Amount)
		if txn.TransactionType == valueobject.TransactionTypeOverpaymentAdvance {
			c.AdvancePaymentBalance = decimal.Format(decimal.NonNegative(decimal.ParseOrZero(c.AdvancePaymentBalance).Sub(amt)))
			continue
		}
		if txn.TransactionType != valueobject.TransactionTypeOverpayment {
			continue
		}
		if c.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
			c.EodBalancePrincipal = decimal.Format(decimal.ParseOrZero(c.EodBalancePrincipal).Add(amt))
		} else {
			// ADVANCE_PAYMENT, and the default applied by ProcessOverpayment.
			c.AdvancePaymentBalance = decimal.Format(decimal.NonNegative(decimal.ParseOrZero(c.AdvancePaymentBalance).Sub(amt)))
		}
	}
}

// CheckForDefault checks if the account's DPD exceeds the threshold and marks it as DEFAULT
func (c *CreditAccount) CheckForDefault(now time.Time) bool {
	if QualifiesForDefault(c.State, c.DaysPastDue, c.DefaultDPDThreshold) {
		c.State = valueobject.AccountStateDefault
		c.UpdatedAt = now
		c.RaiseEvent(event.NewAccountDefaulted(
			c.ID,
			c.CompanyID,
			c.DaysPastDue,
			c.DefaultDPDThreshold,
			c.DuePrincipal,
			c.DueInterest,
			c.DuePenalty,
			now,
		))
		return true
	}
	return false
}

// CheckForWriteOff checks if the account qualifies for automatic write-off.
// Trigger condition (both must be true):
//   - State must already be DEFAULT (set by CheckForDefault)
//   - DaysInArrears >= default_dpd_threshold + 180
//
// Note: DaysInArrears is a mirror of DaysPastDue (max DPD across all LATE/OVERDUE
// obligations). It is NOT a separate counter of how many days the account has spent
// in the DEFAULT state. The 180-day extension is measured from the first overdue day,
// not from when the account entered DEFAULT.
//
// When it applies, everything outstanding is written off as in WriteOff, and the returned
// transactions must be saved and journaled.
func (c *CreditAccount) CheckForWriteOff(schedules []entity.InstallmentSchedule, statements []entity.BillingStatement, recognizedInterest decimal.Money, now time.Time) ([]entity.CreditTransaction, bool) {
	if !CanWriteOffAutomatic(c.State, c.DaysInArrears, c.DefaultDPDThreshold) {
		return nil, false
	}
	return c.writeOffOutstanding(schedules, statements, recognizedInterest, now, txnDescAutoWriteOff), true
}

// writeOffOutstanding clears everything the borrower still owes and closes the account (F-22).
//   - Principal: the outstanding balance (EodBalancePrincipal). WRITE_OFF, DR bad debt / CR portfolio.
//   - Interest: what the ledger recognised and was not paid (recognizedInterest - paid interest).
//     WRITE_OFF_INTEREST, DR bad debt / CR interest receivable. Scheduled interest not yet earned
//     was never booked and is simply cleared.
//   - Penalty and fee: the unpaid amounts. WRITE_OFF_PENALTY and WRITE_OFF_FEE, not journaled,
//     because penalty and fee income is only recognised when paid (cash basis).
//
// Unpaid schedules and statements are zeroed and marked WRITTEN_OFF; the account's due amounts
// and principal balance become 0.
func (c *CreditAccount) writeOffOutstanding(schedules []entity.InstallmentSchedule, statements []entity.BillingStatement, recognizedInterest decimal.Money, now time.Time, description string) []entity.CreditTransaction {
	if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) && len(schedules) > 0 {
		c.UpdateDueAmounts(schedules)
	}

	principal := decimal.Round4(decimal.ParseOrZero(c.EodBalancePrincipal))
	interest := decimal.Round4(recognizedInterest.Sub(decimal.ParseOrZero(c.PaidInterest)))
	penalty := decimal.Round4(decimal.ParseOrZero(c.DuePenalty))
	fee := decimal.Round4(decimal.ParseOrZero(c.DueFee))

	var txns []entity.CreditTransaction
	add := func(typ valueobject.TransactionType, amount decimal.Money) string {
		if !amount.IsPositive() {
			return decimalZero
		}
		s := decimal.Format(amount)
		txns = append(txns, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, typ, s, c.CurrencyCode, description))
		return s
	}
	principalStr := add(valueobject.TransactionTypeWriteOff, principal)
	interestStr := add(valueobject.TransactionTypeWriteOffInterest, interest)
	penaltyStr := add(valueobject.TransactionTypeWriteOffPenalty, penalty)
	feeStr := add(valueobject.TransactionTypeWriteOffFee, fee)

	for i := range schedules {
		s := &schedules[i]
		if s.State == valueobject.ScheduleStatePaid || s.State == valueobject.ScheduleStateRestructured {
			continue
		}
		s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt = decimalZero, decimalZero, decimalZero, decimalZero
		s.State = valueobject.ScheduleStateWrittenOff
		s.UpdatedAt = now
	}
	for i := range statements {
		st := &statements[i]
		if st.State == valueobject.StatementStatePaid {
			continue
		}
		st.DuePrincipalAmt, st.DueInterestAmt, st.DueFeeAmt, st.DuePenaltyAmt = decimalZero, decimalZero, decimalZero, decimalZero
		st.State = valueobject.StatementStateWrittenOff
		st.UpdatedAt = now
	}

	c.EodBalancePrincipal = decimalZero
	c.DuePrincipal, c.DueInterest, c.DueFee, c.DuePenalty = decimalZero, decimalZero, decimalZero, decimalZero
	c.State = valueobject.AccountStateWriteOff
	c.UpdatedAt = now

	c.RaiseEvent(event.NewAccountWrittenOff(c.ID, c.CompanyID, c.DaysPastDue, principalStr, interestStr, penaltyStr, feeStr, now))
	c.RaiseEvent(event.NewAccountClosed(c.ID, c.CompanyID, now, closureReasonWrittenOff, c.PaidPrincipal, c.PaidInterest, c.PaidPenalty, c.PaidFee))
	return txns
}

// Freeze suspends account activities (no penalty accrual).
func (c *CreditAccount) Freeze(now time.Time) error {
	if err := CanFreeze(c.State); err != nil {
		return err
	}

	c.State = valueobject.AccountStateFrozen
	c.UpdatedAt = now
	return nil
}

// Unfreeze resumes account activities. State is recalculated based on DPD.
func (c *CreditAccount) Unfreeze(now time.Time) error {
	if err := CanUnfreeze(c.State); err != nil {
		return err
	}

	if c.DaysPastDue > c.DefaultDPDThreshold {
		c.State = valueobject.AccountStateDefault
	} else if IsPastArrearsTolerance(c.DaysPastDue, c.ArrearsTolerancePeriod) {
		c.State = valueobject.AccountStateInArrears
		if c.LastSetToArrearsDate == nil {
			c.LastSetToArrearsDate = &now
		}
	} else {
		c.State = valueobject.AccountStateActive
		c.LastSetToArrearsDate = nil
	}

	c.UpdatedAt = now
	return nil
}

// WriteOff writes off a defaulted account: every outstanding amount is cleared and the account is
// closed (see writeOffOutstanding). recognizedInterest is the sum of the account's INTEREST_ACCRUAL
// transactions. The returned transactions must be saved and journaled.
func (c *CreditAccount) WriteOff(schedules []entity.InstallmentSchedule, statements []entity.BillingStatement, recognizedInterest decimal.Money, now time.Time) ([]entity.CreditTransaction, error) {
	if err := CanWriteOffManual(c.State); err != nil {
		return nil, err
	}
	return c.writeOffOutstanding(schedules, statements, recognizedInterest, now, txnDescManualWriteOff), nil
}

// AuthorizeDrawdown reserves part of the available limit and returns the authorization hold.
// The hold is closed by exactly one SettleDrawdown call.
func (c *CreditAccount) AuthorizeDrawdown(amount decimal.Money) (*entity.Drawdown, error) {
	if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
		return nil, ErrDrawdownNotSupported
	}
	if c.State != valueobject.AccountStateActive {
		return nil, fmt.Errorf("account is not active")
	}
	amount = decimal.Round4(amount)
	if !amount.IsPositive() {
		return nil, fmt.Errorf("drawdown amount must be positive")
	}

	limit := decimal.ParseOrZero(c.CreditLimit)
	balance := decimal.ParseOrZero(c.EodBalancePrincipal)
	reserved := decimal.ParseOrZero(c.ReservedAmount)

	available := limit.Sub(balance).Sub(reserved)
	if amount.GreaterThan(available) {
		return nil, fmt.Errorf("%w: available %s, requested %s", ErrInsufficientLimit, decimal.Format(available), decimal.Format(amount))
	}

	c.ReservedAmount = decimal.Format(reserved.Add(amount))
	c.UpdatedAt = time.Now()

	drawdown := entity.BuildDrawdown(c.CompanyID, c.ID, decimal.Format(amount))
	c.RaiseEvent(event.NewDrawdownAuthorized(drawdown.ID, c.ID, c.CompanyID, amount, c.CurrencyCode))

	return drawdown, nil
}

// SettleDrawdown closes an authorization hold and books the amount actually charged.
// The drawdown must belong to this account and still be AUTHORIZED, and the amount may not
// exceed what was authorized. The whole hold is released, so settling for less frees the rest.
func (c *CreditAccount) SettleDrawdown(drawdown *entity.Drawdown, amount decimal.Money) (*entity.CreditTransaction, error) {
	if drawdown == nil || drawdown.AccountID != c.ID || drawdown.CompanyID != c.CompanyID {
		return nil, ErrDrawdownNotFound
	}
	if c.State != valueobject.AccountStateActive {
		return nil, fmt.Errorf("account is not active")
	}
	if drawdown.Status != valueobject.DrawdownStatusAuthorized {
		return nil, fmt.Errorf("%w: current status %s", ErrDrawdownNotAuthorized, drawdown.Status)
	}
	amount = decimal.Round4(amount)
	if !amount.IsPositive() {
		return nil, fmt.Errorf("settlement amount must be positive")
	}
	authorized := decimal.ParseOrZero(drawdown.Amount)
	if amount.GreaterThan(authorized) {
		return nil, fmt.Errorf("%w: settling %s against an authorization of %s", ErrDrawdownAmountExceeded, decimal.Format(amount), decimal.Format(authorized))
	}

	c.ReservedAmount = decimal.Format(decimal.NonNegative(decimal.ParseOrZero(c.ReservedAmount).Sub(authorized)))
	c.EodBalancePrincipal = decimal.Format(decimal.ParseOrZero(c.EodBalancePrincipal).Add(amount))
	c.OriginalPrincipal = decimal.Format(decimal.ParseOrZero(c.OriginalPrincipal).Add(amount))

	now := time.Now()
	c.UpdatedAt = now

	amtStr := decimal.Format(amount)
	transaction := entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, amtStr, c.CurrencyCode, txnDescDrawdown)
	transaction.DrawdownID = &drawdown.ID

	drawdown.Status = valueobject.DrawdownStatusSettled
	drawdown.SettledAmount = &amtStr
	drawdown.TransactionID = &transaction.ID
	drawdown.SettledAt = &now
	drawdown.UpdatedAt = now

	c.RaiseEvent(event.NewDrawdownSettled(
		drawdown.ID,
		transaction.ID,
		c.ID,
		c.CompanyID,
		amount,
		c.CurrencyCode,
		c.UpdatedAt,
	))

	return transaction, nil
}

// GenerateEarlySettlementQuote calculates outstanding amounts and waivers for early payoff
func (c *CreditAccount) GenerateEarlySettlementQuote(schedules []entity.InstallmentSchedule, now time.Time) (principal, interest, fees, penalties, waiver, total decimal.Money) {
	q := c.earlySettlementTerms(schedules, now)
	return q.principal, q.interest, q.fees, q.penalties, q.waiver, q.total()
}

// settlementTerms is what an early payoff costs today. owedInterest holds, per schedule index,
// the interest charged for that installment.
type settlementTerms struct {
	principal, interest, fees, penalties, waiver decimal.Money
	owedInterest                                 map[int]decimal.Money
	paidInterest                                 decimal.Money
}

func (q settlementTerms) total() decimal.Money {
	return decimal.Round4(decimal.Sum(q.principal, q.interest, q.fees, q.penalties))
}

// earlySettlementTerms prices an early payoff (F-16): the outstanding principal, unpaid fees and
// penalties, and only the interest earned up to today and not yet paid. Scheduled interest for
// days that have not passed is waived. Revolving accounts accrue interest daily on their
// statements, so what is due there is already earned.
func (c *CreditAccount) earlySettlementTerms(schedules []entity.InstallmentSchedule, now time.Time) settlementTerms {
	q := settlementTerms{
		principal:    decimal.Round4(decimal.ParseOrZero(c.EodBalancePrincipal)),
		interest:     decimal.Zero(),
		fees:         decimal.Zero(),
		penalties:    decimal.Zero(),
		waiver:       decimal.Zero(),
		paidInterest: decimal.Zero(),
		owedInterest: map[int]decimal.Money{},
	}
	if c.RepaymentStructure == string(valueobject.RepaymentStructureStatement) || len(schedules) == 0 {
		q.interest = decimal.Round4(decimal.ParseOrZero(c.DueInterest))
		q.fees = decimal.Round4(decimal.ParseOrZero(c.DueFee))
		q.penalties = decimal.Round4(decimal.ParseOrZero(c.DuePenalty))
		q.paidInterest = decimal.ParseOrZero(c.PaidInterest)
		return q
	}
	for i, s := range schedules {
		paid := decimal.ParseOrZero(s.PaidInterestAmt)
		q.paidInterest = q.paidInterest.Add(paid)
		if s.State == valueobject.ScheduleStatePaid || s.State == valueobject.ScheduleStateRestructured || s.State == valueobject.ScheduleStateWrittenOff {
			continue
		}
		due := decimal.ParseOrZero(s.DueInterestAmt)
		owed := decimal.Min(due, decimal.NonNegative(service.EarnedScheduleInterest(s, now).Sub(paid)))
		q.owedInterest[i] = owed
		q.interest = q.interest.Add(owed)
		q.waiver = q.waiver.Add(due.Sub(owed))
		q.fees = q.fees.Add(decimal.ParseOrZero(s.DueFeeAmt))
		q.penalties = q.penalties.Add(decimal.ParseOrZero(s.DuePenaltyAmt))
	}
	return q
}

// ExecuteEarlySettlement settles the account for today's quote and closes it. recognizedInterest
// is the sum of the account's INTEREST_ACCRUAL transactions: interest earned since the last EOD
// run is recognised first, so the interest repaid is all booked as income.
func (c *CreditAccount) ExecuteEarlySettlement(schedules []entity.InstallmentSchedule, now time.Time, recognizedInterest decimal.Money, author string) ([]entity.CreditTransaction, error) {
	if c.State != valueobject.AccountStateActive && c.State != valueobject.AccountStateInArrears {
		return nil, fmt.Errorf("cannot early settle account in state %s", c.State)
	}

	q := c.earlySettlementTerms(schedules, now)
	principalAmt, interestAmt, feesAmt, penaltiesAmt := q.principal, q.interest, q.fees, q.penalties

	var transactions []entity.CreditTransaction
	description := txnDescEarlySettlement

	if catchUp := decimal.Round4(q.paidInterest.Add(interestAmt).Sub(recognizedInterest)); catchUp.IsPositive() {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, decimal.Format(catchUp), c.CurrencyCode, txnDescEarlyInterest))
	}

	if principalAmt.IsPositive() {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPrincipal, decimal.Format(principalAmt), c.CurrencyCode, description))
	}
	if interestAmt.IsPositive() {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentInterest, decimal.Format(interestAmt), c.CurrencyCode, description))
	}
	if feesAmt.IsPositive() {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentFee, decimal.Format(feesAmt), c.CurrencyCode, description))
	}
	if penaltiesAmt.IsPositive() {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPenalty, decimal.Format(penaltiesAmt), c.CurrencyCode, description))
	}

	// Settle each open installment: its principal, fees, penalties and the interest charged for it
	// are paid; the rest of its scheduled interest is waived. The projected interest
	// (ExpectedInterestAmt) is kept as the record of what was scheduled.
	for i := range schedules {
		s := &schedules[i]
		owed, open := q.owedInterest[i]
		if !open {
			continue
		}
		s.RecordAllocation(decimal.ParseOrZero(s.DuePrincipalAmt), owed, decimal.ParseOrZero(s.DueFeeAmt), decimal.ParseOrZero(s.DuePenaltyAmt))
		s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt = decimalZero, decimalZero, decimalZero, decimalZero
		s.State = valueobject.ScheduleStatePaid
		repaid := now
		s.RepaidDate = &repaid
		s.UpdatedAt = now
	}
	if len(schedules) > 0 && c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
		c.UpdateDueAmounts(schedules) // refreshes the paid totals
	}

	// Zero out account balances
	c.DuePrincipal = decimalZero
	c.DueInterest = decimalZero
	c.DueFee = decimalZero
	c.DuePenalty = decimalZero
	c.EodBalancePrincipal = decimalZero
	c.State = valueobject.AccountStateClosed
	c.UpdatedAt = now

	return transactions, nil
}

// Restructure marks unpaid schedules as restructured and generates new schedules based on new rate and tenure
func (c *CreditAccount) Restructure(schedules []entity.InstallmentSchedule, now time.Time, newRate string, newInstallments int, restructureFee string) ([]entity.InstallmentSchedule, error) {
	if c.State != valueobject.AccountStateActive && c.State != valueobject.AccountStateInArrears {
		return nil, fmt.Errorf("cannot restructure account in state %s", c.State)
	}

	if c.RestructureCount >= c.MaxRestructureCount {
		return nil, fmt.Errorf(
			"%w: account has reached the maximum allowed restructure count (current=%d, limit=%d)",
			ErrMaxRestructureExceeded,
			c.RestructureCount,
			c.MaxRestructureCount,
		)
	}

	if err := validateRestructureTerms(newRate, newInstallments, restructureFee); err != nil {
		return nil, err
	}

	oldRate := c.InterestRate
	oldInstallments := c.RepaymentNumberOfInstallments
	oldSchedulesCount := len(schedules)

	principalVal := decimal.Round4(decimal.ParseOrZero(c.EodBalancePrincipal))
	if !principalVal.IsPositive() {
		return nil, fmt.Errorf("cannot restructure: outstanding principal is 0")
	}

	// Handle restructure fee if provided
	separateBillingFee := decimal.Zero()
	if feeVal := decimal.Round4(decimal.ParseOrZero(restructureFee)); feeVal.IsPositive() {
		if c.RestructureFeeHandling == string(valueobject.RestructureFeeHandlingCapitalize) {
			principalVal = principalVal.Add(feeVal)
			c.EodBalancePrincipal = decimal.Format(principalVal)
		} else if c.RestructureFeeHandling == string(valueobject.RestructureFeeHandlingSeparateBilling) {
			separateBillingFee = feeVal
		}
	}

	// Capture the earliest unpaid schedule BEFORE marking old unpaid schedules RESTRUCTURED
	// so ReamortizationStrategyLastInstallment can preserve the previous installment amount.
	var firstUnpaid *entity.InstallmentSchedule
	maxInstallmentNum := 0
	for i := range schedules {
		if schedules[i].InstallmentNumber > maxInstallmentNum {
			maxInstallmentNum = schedules[i].InstallmentNumber
		}
		if schedules[i].State != valueobject.ScheduleStatePaid && schedules[i].State != valueobject.ScheduleStateRestructured {
			if firstUnpaid == nil || schedules[i].InstallmentNumber < firstUnpaid.InstallmentNumber {
				cp := schedules[i]
				firstUnpaid = &cp
			}
			schedules[i].State = valueobject.ScheduleStateRestructured
			schedules[i].DuePrincipalAmt = "0.0000"
			schedules[i].DueInterestAmt = "0.0000"
			schedules[i].DueFeeAmt = "0.0000"
			schedules[i].DuePenaltyAmt = "0.0000"
			schedules[i].DaysPastDue = 0
			schedules[i].UpdatedAt = now
		}
	}

	// Recompute Due* totals excluding the now-replaced schedules so capNewScheduleInterest
	// does not double-count replaced schedules' unpaid interest against the OJK cap.
	c.UpdateDueAmounts(schedules)

	c.InterestRate = newRate
	c.RepaymentNumberOfInstallments = newInstallments
	c.RestructureCount++
	c.UpdatedAt = now

	var newSchedules []entity.InstallmentSchedule
	if c.ReamortizationStrategy == string(valueobject.ReamortizationStrategyLastInstallment) {
		prevPMT := decimal.Zero()
		if firstUnpaid != nil {
			prevPMT = decimal.ParseOrZero(firstUnpaid.ExpectedPrincipalAmt).Add(decimal.ParseOrZero(firstUnpaid.ExpectedInterestAmt))
		}

		// Keep the previous installment amount; the last installment repays whatever is left.
		// The period rate follows the repayment period unit (monthly by default).
		periodRate := service.PeriodRate(decimal.ParseOrZero(newRate), c.RepaymentPeriodUnit, service.DaysInYear(c.DaysInYear, now))

		principals := make([]decimal.Money, newInstallments)
		interests := make([]decimal.Money, newInstallments)
		outstanding := principalVal
		for i := 0; i < newInstallments; i++ {
			interest := decimal.Round4(outstanding.Mul(periodRate))
			part := outstanding
			if i < newInstallments-1 && prevPMT.IsPositive() {
				part = decimal.Min(decimal.NonNegative(prevPMT.Sub(interest)), outstanding)
			}
			principals[i], interests[i] = part, interest
			outstanding = outstanding.Sub(part)
		}
		newSchedules = service.BuildSchedules(c.CompanyID, c.ID, principals, interests, c.RepaymentPeriodUnit, now)
	} else {
		// Generate new schedules reusing the existing schedule generation logic so that
		// FLAT and DECLINING_BALANCE interest is correctly projected using the new rate.
		// Temporarily swap OriginalPrincipal to the current outstanding balance so that
		// service.GenerateSchedules uses the correct base amount.
		savedOriginalPrincipal := c.OriginalPrincipal
		c.OriginalPrincipal = c.EodBalancePrincipal
		newSchedules = c.GenerateSchedules(now)
		c.OriginalPrincipal = savedOriginalPrincipal
	}

	c.capNewScheduleInterest(newSchedules)

	// Attach SEPARATE_BILLING restructure fee to the first new schedule so it is payable
	// via ProcessInstallmentPayment and preserved across EOD UpdateDueAmounts.
	if separateBillingFee.IsPositive() && len(newSchedules) > 0 {
		newSchedules[0].DueFeeAmt = decimal.Format(decimal.ParseOrZero(newSchedules[0].DueFeeAmt).Add(separateBillingFee))
	}

	// Offset installment numbers to avoid conflicts with the old (now RESTRUCTURED) schedules.
	for i := range newSchedules {
		newSchedules[i].InstallmentNumber = maxInstallmentNum + newSchedules[i].InstallmentNumber
	}

	// Reconcile account Due* totals with the active (old paid + new) schedules.
	combined := make([]entity.InstallmentSchedule, 0, len(schedules)+len(newSchedules))
	combined = append(combined, schedules...)
	combined = append(combined, newSchedules...)
	c.UpdateDueAmounts(combined)

	c.RaiseEvent(event.NewAccountRestructured(
		c.ID,
		c.CompanyID,
		oldInstallments,
		c.RepaymentNumberOfInstallments,
		oldRate,
		c.InterestRate,
		c.ReamortizationStrategy,
		oldSchedulesCount,
		len(newSchedules),
		now,
	))

	return newSchedules, nil
}

func timePtrEqual(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Equal(*b)
}

func (c *CreditAccount) recalculateAccountState(now time.Time) {
	// Only transition ACTIVE or IN_ARREARS states. Default, frozen, closed, pending, write_off are excluded.
	if c.State != valueobject.AccountStateActive && c.State != valueobject.AccountStateInArrears {
		return
	}

	var newState valueobject.AccountState
	var newArrearsDate *time.Time = c.LastSetToArrearsDate

	if IsPastArrearsTolerance(c.DaysPastDue, c.ArrearsTolerancePeriod) {
		newState = valueobject.AccountStateInArrears
		if c.LastSetToArrearsDate == nil {
			newArrearsDate = &now
		}
	} else {
		newState = valueobject.AccountStateActive
		newArrearsDate = nil
	}

	if newState != c.State || !timePtrEqual(newArrearsDate, c.LastSetToArrearsDate) {
		oldState := c.State
		c.State = newState
		c.LastSetToArrearsDate = newArrearsDate
		c.UpdatedAt = now

		if oldState != valueobject.AccountStateInArrears && c.State == valueobject.AccountStateInArrears {
			totalOverdue := decimal.Sum(decimal.ParseOrZero(c.DuePrincipal), decimal.ParseOrZero(c.DueInterest), decimal.ParseOrZero(c.DuePenalty), decimal.ParseOrZero(c.DueFee))

			var overdueDate time.Time
			if c.LastSetToArrearsDate != nil {
				overdueDate = *c.LastSetToArrearsDate
			} else {
				overdueDate = now
			}

			c.RaiseEvent(event.NewAccountInArrears(
				c.ID,
				c.CompanyID,
				c.DaysPastDue,
				overdueDate,
				decimal.FormatScale(totalOverdue, 2),
			))
		}
	}
}

// manualTransactionTypes are the ledger transaction types that may be created by hand. Every
// other type changes balances (disbursement, repayments, accruals, overpayment, reversal,
// write-off) and must go through its dedicated operation, which updates the account and
// schedules together with the ledger. A hand-written row of those types would leave the
// ledger and the account totals disagreeing.
var manualTransactionTypes = map[valueobject.TransactionType]bool{
	valueobject.TransactionTypeFeeCharge: true,
}

// ValidateManualTransaction checks a manually requested ledger transaction against this account.
func (c *CreditAccount) ValidateManualTransaction(entryType valueobject.EntryType, txnType valueobject.TransactionType, amount, currencyCode string) error {
	if entryType != valueobject.EntryTypeDebit && entryType != valueobject.EntryTypeCredit {
		return fmt.Errorf("%w: entry_type must be DEBIT or CREDIT", ErrManualTransactionNotAllowed)
	}
	if !txnType.Valid() {
		return fmt.Errorf("%w: unknown transaction_type %q", ErrManualTransactionNotAllowed, txnType)
	}
	if !manualTransactionTypes[txnType] {
		return fmt.Errorf("%w: %s changes balances and must be created through its own operation", ErrManualTransactionNotAllowed, txnType)
	}
	if amt, err := decimal.Parse(amount); err != nil || !amt.IsPositive() {
		return fmt.Errorf("%w: amount must be a positive number", ErrManualTransactionNotAllowed)
	}
	if currencyCode != c.CurrencyCode {
		return fmt.Errorf("%w: transaction is in %q but the account is in %q", ErrCurrencyMismatch, currencyCode, c.CurrencyCode)
	}
	return nil
}

// validateRestructureTerms rejects terms that would corrupt the account: a non-numeric or negative
// rate, no installments (which would mark every unpaid schedule restructured and create none, so
// the next payment closed the account), or a negative fee.
func validateRestructureTerms(newRate string, newInstallments int, restructureFee string) error {
	rate, err := decimal.Parse(newRate)
	if err != nil || rate.IsNegative() {
		return fmt.Errorf("%w: interest rate %q must be a non-negative number", ErrInvalidRestructure, newRate)
	}
	if newInstallments <= 0 {
		return fmt.Errorf("%w: installments must be at least 1", ErrInvalidRestructure)
	}
	if restructureFee != "" {
		fee, err := decimal.Parse(restructureFee)
		if err != nil || fee.IsNegative() {
			return fmt.Errorf("%w: restructure fee %q must be a non-negative number", ErrInvalidRestructure, restructureFee)
		}
	}
	return nil
}

// ValidateRestructureOverrides checks the strategy and fee handling a caller asks for. Empty means
// "keep the account's current value". PROPORTIONAL is accepted because existing products and seed
// data use that name for the default (non last-installment) behaviour.
func ValidateRestructureOverrides(strategy, feeHandling string) error {
	switch strategy {
	case "", string(valueobject.ReamortizationStrategyLastInstallment), string(valueobject.ReamortizationStrategyProRata), "PROPORTIONAL":
	default:
		return fmt.Errorf("%w: unknown reamortization strategy %q", ErrInvalidRestructure, strategy)
	}
	switch feeHandling {
	case "", string(valueobject.RestructureFeeHandlingCapitalize), string(valueobject.RestructureFeeHandlingSeparateBilling):
	default:
		return fmt.Errorf("%w: unknown restructure fee handling %q", ErrInvalidRestructure, feeHandling)
	}
	return nil
}

// IsBillingDay reports whether now is the statement day for the given cycle day. When the month is
// shorter than the cycle day, the last day of the month is the billing day.
func IsBillingDay(now time.Time, cycleDay int) bool {
	if cycleDay <= 0 {
		return false
	}
	lastDay := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, now.Location()).Day()
	billingDay := cycleDay
	if billingDay > lastDay {
		billingDay = lastDay
	}
	return now.Day() == billingDay
}

// HasStatementOnDay reports whether a statement was already issued on the same calendar day as now.
// EOD can run more than once on a day (manual trigger, queue redelivery); a second run must not
// issue a second statement.
func HasStatementOnDay(statements []entity.BillingStatement, now time.Time) bool {
	y, m, d := now.Date()
	for _, st := range statements {
		sy, sm, sd := st.StatementDate.In(now.Location()).Date()
		if sy == y && sm == m && sd == d {
			return true
		}
	}
	return false
}

// CheckPaymentReversible refuses to reverse a payment whose allocations cannot be found. A payment
// recorded before allocation records were linked to it, or an early settlement (whose transactions
// carry no schedule), would otherwise be marked REVERSED while the schedules and balances stayed
// as they were, which is worse than refusing.
func CheckPaymentReversible(txns []entity.CreditTransaction) error {
	if len(txns) == 0 {
		return fmt.Errorf("%w: no allocation records are linked to this payment", ErrPaymentNotReversible)
	}
	for _, txn := range txns {
		switch txn.TransactionType {
		case valueobject.TransactionTypeRepaymentPrincipal, valueobject.TransactionTypeRepaymentInterest,
			valueobject.TransactionTypeRepaymentFee, valueobject.TransactionTypeRepaymentPenalty:
			if txn.ScheduleID == nil && txn.StatementID == nil {
				return fmt.Errorf("%w: %s %s is not linked to a schedule or statement", ErrPaymentNotReversible, txn.TransactionType, txn.Amount)
			}
		}
	}
	return nil
}
