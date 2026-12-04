package aggregate

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/oklog/ulid/v2"

	"github.com/crediq/core/internal/pkg/core-engine/domain/base"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/event"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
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
	rate, _ := strconv.ParseFloat(c.InterestRate, 64)
	principal, _ := strconv.ParseFloat(c.OriginalPrincipal, 64)
	return service.GenerateSchedules(service.ScheduleParams{
		CompanyID:          c.CompanyID,
		AccountID:          c.ID,
		Principal:          principal,
		InterestRate:       rate,
		InterestType:       c.InterestType,
		Installments:       c.RepaymentNumberOfInstallments,
		PeriodUnit:         c.RepaymentPeriodUnit,
		DaysInYear:         c.DaysInYear,
		RepaymentStructure: c.RepaymentStructure,
		StartDate:          startDate,
	})
}

// ProcessInstallmentPayment allocates paymentAmt across the given schedules
// in the order defined by RepaymentAllocationOrder.
// Returns the unallocated remainder and the ledger transactions generated.
func (c *CreditAccount) ProcessInstallmentPayment(schedules []entity.InstallmentSchedule, paymentAmt float64, author string, description string) (float64, []entity.CreditTransaction) {
	remaining := paymentAmt
	order := service.ParseAllocationOrder(c.RepaymentAllocationOrder)

	var transactions []entity.CreditTransaction
	var totalPrincipalAlloc, totalIntAlloc, totalFeeAlloc, totalPenAlloc float64

	for i := range schedules {
		if remaining <= 0 {
			break
		}
		sched := &schedules[i]
		if sched.State == valueobject.ScheduleStatePaid || sched.State == valueobject.ScheduleStateRestructured {
			continue
		}

		duePrincipal, _ := strconv.ParseFloat(sched.DuePrincipalAmt, 64)
		dueInterest, _ := strconv.ParseFloat(sched.DueInterestAmt, 64)
		dueFee, _ := strconv.ParseFloat(sched.DueFeeAmt, 64)
		duePenalty, _ := strconv.ParseFloat(sched.DuePenaltyAmt, 64)

		alloc := service.AllocateComponents(remaining, service.DueAmounts{
			Principal: duePrincipal,
			Interest:  dueInterest,
			Fee:       dueFee,
			Penalty:   duePenalty,
		}, order)
		remaining = alloc.Remaining

		sched.RecordAllocation(alloc.Principal, alloc.Interest, alloc.Fee, alloc.Penalty)

		totalPrincipalAlloc += alloc.Principal
		totalIntAlloc += alloc.Interest
		totalFeeAlloc += alloc.Fee
		totalPenAlloc += alloc.Penalty

		// Each allocation transaction records the schedule it was applied to, so that a
		// payment reversal can find and unwind exactly what this payment changed.
		scheduleID := sched.ID
		repayment := func(txnType valueobject.TransactionType, amount float64) entity.CreditTransaction {
			txn := *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, txnType, strconv.FormatFloat(amount, 'f', 4, 64), c.CurrencyCode, description)
			txn.ScheduleID = &scheduleID
			return txn
		}
		if alloc.Penalty > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPenalty, alloc.Penalty))
		}
		if alloc.Fee > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentFee, alloc.Fee))
		}
		if alloc.Interest > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentInterest, alloc.Interest))
		}
		if alloc.Principal > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPrincipal, alloc.Principal))
		}
	}

	c.RecordAllocation(totalPrincipalAlloc, totalIntAlloc, totalFeeAlloc, totalPenAlloc)

	// The principal balance moves at the moment of payment. The EOD no longer derives it
	// from transactions (that double counted disbursements and statement repayments).
	if totalPrincipalAlloc > 0 {
		c.reducePrincipalBalance(totalPrincipalAlloc)
	}

	return remaining, transactions
}

// reducePrincipalBalance lowers the outstanding principal, never below zero.
func (c *CreditAccount) reducePrincipalBalance(amount float64) {
	bal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
	bal -= amount
	if bal < 0 {
		bal = 0
	}
	c.EodBalancePrincipal = strconv.FormatFloat(bal, 'f', 4, 64)
}

// RecordAllocation applies allocated amounts to the aggregate account level fields
func (c *CreditAccount) RecordAllocation(principal, interest, fee, penalty float64) {
	if penalty > 0 {
		paid, _ := strconv.ParseFloat(c.PaidPenalty, 64)
		c.PaidPenalty = strconv.FormatFloat(paid+penalty, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DuePenalty, 64)
		c.DuePenalty = strconv.FormatFloat(due-penalty, 'f', 4, 64)
	}
	if fee > 0 {
		paid, _ := strconv.ParseFloat(c.PaidFee, 64)
		c.PaidFee = strconv.FormatFloat(paid+fee, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DueFee, 64)
		c.DueFee = strconv.FormatFloat(due-fee, 'f', 4, 64)
	}
	if interest > 0 {
		paid, _ := strconv.ParseFloat(c.PaidInterest, 64)
		c.PaidInterest = strconv.FormatFloat(paid+interest, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DueInterest, 64)
		c.DueInterest = strconv.FormatFloat(due-interest, 'f', 4, 64)
	}
	if principal > 0 {
		paid, _ := strconv.ParseFloat(c.PaidPrincipal, 64)
		c.PaidPrincipal = strconv.FormatFloat(paid+principal, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DuePrincipal, 64)
		c.DuePrincipal = strconv.FormatFloat(due-principal, 'f', 4, 64)
	}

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
func (c *CreditAccount) UnwindAllocation(principal, interest, fee, penalty float64) {
	if penalty > 0 {
		paid, _ := strconv.ParseFloat(c.PaidPenalty, 64)
		c.PaidPenalty = strconv.FormatFloat(paid-penalty, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DuePenalty, 64)
		c.DuePenalty = strconv.FormatFloat(due+penalty, 'f', 4, 64)
	}
	if fee > 0 {
		paid, _ := strconv.ParseFloat(c.PaidFee, 64)
		c.PaidFee = strconv.FormatFloat(paid-fee, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DueFee, 64)
		c.DueFee = strconv.FormatFloat(due+fee, 'f', 4, 64)
	}
	if interest > 0 {
		paid, _ := strconv.ParseFloat(c.PaidInterest, 64)
		c.PaidInterest = strconv.FormatFloat(paid-interest, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DueInterest, 64)
		c.DueInterest = strconv.FormatFloat(due+interest, 'f', 4, 64)
	}
	if principal > 0 {
		paid, _ := strconv.ParseFloat(c.PaidPrincipal, 64)
		c.PaidPrincipal = strconv.FormatFloat(paid-principal, 'f', 4, 64)
		due, _ := strconv.ParseFloat(c.DuePrincipal, 64)
		c.DuePrincipal = strconv.FormatFloat(due+principal, 'f', 4, 64)
	}

	c.UpdatedAt = time.Now()
}

// ProcessOverpayment handles excess payment amounts. An empty or unknown handling mode is
// treated as ADVANCE_PAYMENT so that money received is never silently dropped.
func (c *CreditAccount) ProcessOverpayment(unallocated float64) error {
	if unallocated <= 0 {
		return nil
	}

	if c.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
		principal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
		newPrincipal := principal - unallocated

		// Only floor at 0 if it's an installment/bullet loan.
		// Revolving statement-based accounts (like VCC) can have negative principal (credit balances).
		if newPrincipal < 0 && c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
			newPrincipal = 0
		}
		c.EodBalancePrincipal = strconv.FormatFloat(newPrincipal, 'f', 4, 64)
	} else {
		bal, _ := strconv.ParseFloat(c.AdvancePaymentBalance, 64)
		c.AdvancePaymentBalance = strconv.FormatFloat(bal+unallocated, 'f', 4, 64)
	}
	c.UpdatedAt = time.Now()
	return nil
}

// ApplyOverpayment applies the unallocated part of a payment to the account and returns the
// OVERPAYMENT ledger transaction that records it (nil when there is nothing to apply).
// It is the single place where an overpayment changes balances.
func (c *CreditAccount) ApplyOverpayment(unallocated float64, description string) (*entity.CreditTransaction, error) {
	if unallocated <= 0 {
		return nil, nil
	}
	if err := c.ProcessOverpayment(unallocated); err != nil {
		return nil, err
	}
	return entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeOverpayment, strconv.FormatFloat(unallocated, 'f', 4, 64), c.CurrencyCode, description+" - Overpayment"), nil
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

// UpdateEodBalance updates the principal balance using the transaction watermark to prevent double counting
func (c *CreditAccount) UpdateEodBalance(netPrincipalDelta float64, latestTxnDate time.Time) {
	principal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
	newPrincipal := principal + netPrincipalDelta
	c.EodBalancePrincipal = strconv.FormatFloat(newPrincipal, 'f', 4, 64)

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
func earnedInterest(schedules []entity.InstallmentSchedule, now time.Time) float64 {
	total := 0.0
	for _, s := range schedules {
		if s.State == valueobject.ScheduleStateRestructured {
			paid, _ := strconv.ParseFloat(s.PaidInterestAmt, 64)
			total += paid
			continue
		}
		total += service.EarnedScheduleInterest(s, now)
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
func (c *CreditAccount) RecognizeEarnedInterest(schedules []entity.InstallmentSchedule, recognizedSoFar float64, now time.Time, description string) []entity.CreditTransaction {
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return nil
	}
	if c.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
		return nil // revolving interest accrues on statements, see AccrueInterestStatement
	}
	delta := roundMoney(earnedInterest(schedules, now) - recognizedSoFar)
	if delta <= 0 {
		return nil
	}
	c.LastInterestAppliedDate = &now
	c.UpdatedAt = now
	txn := entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, strconv.FormatFloat(delta, 'f', 4, 64), c.CurrencyCode, description)
	return []entity.CreditTransaction{*txn}
}

// roundMoney rounds to the 4 decimals money is stored with.
func roundMoney(v float64) float64 {
	return math.Round(v*10000) / 10000
}

// AccruePenalty accrues penalties across all schedules.
// No penalty is accrued when the account is FROZEN or DEFAULT.
func (c *CreditAccount) AccruePenalty(schedules []entity.InstallmentSchedule, now time.Time, author string, description string) []entity.CreditTransaction {
	var transactions []entity.CreditTransaction
	// Accruals are frozen in DEFAULT and FROZEN states.
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return transactions
	}
	penaltyRate, _ := strconv.ParseFloat(c.PenaltyRate, 64)
	if penaltyRate <= 0 {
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

	totalPenaltyAccrued := 0.0
	for i := range schedules {
		sched := &schedules[i]
		var amt float64
		if c.EnableInterestPenaltyCap {
			amt = sched.AccruePenaltyCapped(penaltyRate, now, cap.CapHeadroom()-totalPenaltyAccrued)
		} else {
			amt = sched.AccruePenalty(penaltyRate, now)
		}
		totalPenaltyAccrued += amt
	}

	if totalPenaltyAccrued > 0 {
		currentDuePenalty, _ := strconv.ParseFloat(c.DuePenalty, 64)
		c.DuePenalty = strconv.FormatFloat(currentDuePenalty+totalPenaltyAccrued, 'f', 4, 64)
		c.UpdatedAt = now

		// Ledger entry for penalty accrual
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypePenaltyAccrual, strconv.FormatFloat(totalPenaltyAccrued, 'f', 4, 64), c.CurrencyCode, description))
	}
	return transactions
}

// UpdateDueAmounts reconciles total due amounts from all schedules
func (c *CreditAccount) UpdateDueAmounts(schedules []entity.InstallmentSchedule) {
	var totalDuePrincipal, totalDueInterest, totalDueFee, totalDuePenalty float64
	var totalPaidPrincipal, totalPaidInterest, totalPaidFee, totalPaidPenalty float64

	for _, s := range schedules {
		dp, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
		di, _ := strconv.ParseFloat(s.DueInterestAmt, 64)
		df, _ := strconv.ParseFloat(s.DueFeeAmt, 64)
		dpe, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)

		pp, _ := strconv.ParseFloat(s.PaidPrincipalAmt, 64)
		pi, _ := strconv.ParseFloat(s.PaidInterestAmt, 64)
		pf, _ := strconv.ParseFloat(s.PaidFeeAmt, 64)
		ppe, _ := strconv.ParseFloat(s.PaidPenaltyAmt, 64)

		totalDuePrincipal += dp
		totalDueInterest += di
		totalDueFee += df
		totalDuePenalty += dpe

		totalPaidPrincipal += pp
		totalPaidInterest += pi
		totalPaidFee += pf
		totalPaidPenalty += ppe
	}

	c.DuePrincipal = strconv.FormatFloat(totalDuePrincipal, 'f', 4, 64)
	c.DueInterest = strconv.FormatFloat(totalDueInterest, 'f', 4, 64)
	c.DueFee = strconv.FormatFloat(totalDueFee, 'f', 4, 64)
	c.DuePenalty = strconv.FormatFloat(totalDuePenalty, 'f', 4, 64)

	c.PaidPrincipal = strconv.FormatFloat(totalPaidPrincipal, 'f', 4, 64)
	c.PaidInterest = strconv.FormatFloat(totalPaidInterest, 'f', 4, 64)
	c.PaidFee = strconv.FormatFloat(totalPaidFee, 'f', 4, 64)
	c.PaidPenalty = strconv.FormatFloat(totalPaidPenalty, 'f', 4, 64)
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

	totalPrincipal := 0.0
	totalInterest := 0.0
	totalFees := 0.0
	totalPenalties := 0.0
	totalPayments := 0.0

	// Aggregate unbilled transactions
	for _, txn := range unbilledTxns {
		amt, _ := strconv.ParseFloat(txn.Amount, 64)
		if txn.EntryType == valueobject.EntryTypeDebit {
			switch txn.TransactionType {
			case valueobject.TransactionTypeDisbursement:
				totalPrincipal += amt
			case valueobject.TransactionTypeFeeCharge:
				totalFees += amt
			case valueobject.TransactionTypeInterestAccrual:
				totalInterest += amt
			case valueobject.TransactionTypePenaltyAccrual:
				totalPenalties += amt
			}
		} else { // Credit
			totalPayments += amt
		}
	}

	principalStr := strconv.FormatFloat(totalPrincipal, 'f', 4, 64)
	interestStr := strconv.FormatFloat(totalInterest, 'f', 4, 64)
	feesStr := strconv.FormatFloat(totalFees, 'f', 4, 64)
	penaltiesStr := strconv.FormatFloat(totalPenalties, 'f', 4, 64)
	paymentsStr := strconv.FormatFloat(totalPayments, 'f', 4, 64)

	// Due date is driven by the product's statement_due_days config (default 15 if not set).
	dueDays := c.StatementDueDays
	if dueDays <= 0 {
		dueDays = 15
	}
	dueDate := now.AddDate(0, 0, dueDays)

	totalDue := totalPrincipal + totalInterest + totalFees + totalPenalties - totalPayments
	if totalDue < 0 {
		totalDue = 0
	}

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
		ClosingBalance:    strconv.FormatFloat(totalDue, 'f', 4, 64),
		MinimumPaymentDue: strconv.FormatFloat(totalDue*0.1, 'f', 4, 64), // e.g. 10%
		DuePrincipalAmt:   principalStr,
		DueInterestAmt:    interestStr,
		DueFeeAmt:         feesStr,
		DuePenaltyAmt:     penaltiesStr,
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

	rate, _ := strconv.ParseFloat(c.InterestRate, 64)
	if rate <= 0 {
		return transactions
	}

	daysInYear := service.ResolveDaysInYear(c.DaysInYear, now)

	lastDate := c.CreatedAt
	if c.LastInterestAppliedDate != nil {
		lastDate = *c.LastInterestAppliedDate
	}

	principal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
	calc := service.ComputeDailyInterest(
		principal,
		rate,
		daysInYear,
		lastDate,
		now,
	)
	interestAccrued := calc.Amount
	if interestAccrued <= 0 {
		return transactions
	}

	cap := service.NewCapPolicyConfig(
		c.EnableInterestPenaltyCap,
		c.OriginalPrincipal, c.InterestPenaltyCapPercentage,
		c.PaidInterest, c.DueInterest, c.PaidPenalty, c.DuePenalty,
	)
	if interestAccrued > 0 {
		if cap.IsCapped() {
			return transactions // Already capped
		}
		interestAccrued = cap.ApplyCap(interestAccrued)

		if interestAccrued > 0 {
			// Distribute to the latest UNPAID statement if any
			if len(statements) > 0 {
				for i := len(statements) - 1; i >= 0; i-- {
					stmt := &statements[i]
					if stmt.State != valueobject.StatementStatePaid {
						dueInt, _ := strconv.ParseFloat(stmt.DueInterestAmt, 64)
						stmt.DueInterestAmt = strconv.FormatFloat(dueInt+interestAccrued, 'f', 4, 64)
						totInt, _ := strconv.ParseFloat(stmt.TotalInterest, 64)
						stmt.TotalInterest = strconv.FormatFloat(totInt+interestAccrued, 'f', 4, 64)
						stmt.UpdatedAt = now
						break
					}
				}
			}

			currentDueInterest, _ := strconv.ParseFloat(c.DueInterest, 64)
			c.DueInterest = strconv.FormatFloat(currentDueInterest+interestAccrued, 'f', 4, 64)
			c.LastInterestAppliedDate = &now
			c.UpdatedAt = now

			txn := entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, strconv.FormatFloat(interestAccrued, 'f', 4, 64), c.CurrencyCode, description)
			transactions = append(transactions, *txn)
		}
	}
	return transactions
}

// AccruePenaltyStatement accrues penalties based on the total overdue principal across all statements.
// No penalty is accrued when the account is FROZEN or DEFAULT.
func (c *CreditAccount) AccruePenaltyStatement(statements []entity.BillingStatement, now time.Time, author string, description string) []entity.CreditTransaction {
	var transactions []entity.CreditTransaction
	// Accruals are frozen in DEFAULT and FROZEN states.
	if c.State == valueobject.AccountStateDefault || c.State == valueobject.AccountStateFrozen {
		return transactions
	}
	penaltyRate, _ := strconv.ParseFloat(c.PenaltyRate, 64)
	if penaltyRate <= 0 {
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
	totalPenaltyAccrued := 0.0

	for i := range statements {
		stmt := &statements[i]
		if stmt.State != valueobject.StatementStateOverdue || stmt.DaysPastDue <= 0 {
			continue
		}

		duePrincipal, _ := strconv.ParseFloat(stmt.DuePrincipalAmt, 64)
		if duePrincipal > 0 {
			headroom := cap.CapHeadroom() - totalPenaltyAccrued
			penaltyAmt := service.ComputePenaltyForPrincipal(duePrincipal, penaltyRate, headroom)

			if penaltyAmt > 0 {
				totalPenaltyAccrued += penaltyAmt

				// Update statement snapshot for reporting
				currentDuePenalty, _ := strconv.ParseFloat(stmt.DuePenaltyAmt, 64)
				stmt.DuePenaltyAmt = strconv.FormatFloat(currentDuePenalty+penaltyAmt, 'f', 4, 64)
				totalPenalties, _ := strconv.ParseFloat(stmt.TotalPenalties, 64)
				stmt.TotalPenalties = strconv.FormatFloat(totalPenalties+penaltyAmt, 'f', 4, 64)
				stmt.LastPenaltyAppliedDate = &now
			}
		}
	}

	if totalPenaltyAccrued > 0 {
		currentDuePenalty, _ := strconv.ParseFloat(c.DuePenalty, 64)
		c.DuePenalty = strconv.FormatFloat(currentDuePenalty+totalPenaltyAccrued, 'f', 4, 64)
		c.LastPenaltyAppliedDate = &now
		c.UpdatedAt = now

		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypePenaltyAccrual, strconv.FormatFloat(totalPenaltyAccrued, 'f', 4, 64), c.CurrencyCode, description))
	}

	return transactions
}

// UpdateDueAmountsStatement reconciles total due amounts from all statements
func (c *CreditAccount) UpdateDueAmountsStatement(statements []entity.BillingStatement) {
	var totalDuePrincipal, totalDueInterest, totalDueFee, totalDuePenalty float64
	var totalPaidPrincipal, totalPaidInterest, totalPaidFee, totalPaidPenalty float64

	for _, s := range statements {
		if s.State == valueobject.StatementStateUnbilled {
			continue
		}

		dp, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
		di, _ := strconv.ParseFloat(s.DueInterestAmt, 64)
		df, _ := strconv.ParseFloat(s.DueFeeAmt, 64)
		dpe, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)

		pp, _ := strconv.ParseFloat(s.PaidPrincipalAmt, 64)
		pi, _ := strconv.ParseFloat(s.PaidInterestAmt, 64)
		pf, _ := strconv.ParseFloat(s.PaidFeeAmt, 64)
		ppe, _ := strconv.ParseFloat(s.PaidPenaltyAmt, 64)

		totalDuePrincipal += dp
		totalDueInterest += di
		totalDueFee += df
		totalDuePenalty += dpe

		totalPaidPrincipal += pp
		totalPaidInterest += pi
		totalPaidFee += pf
		totalPaidPenalty += ppe
	}

	c.DuePrincipal = strconv.FormatFloat(totalDuePrincipal, 'f', 4, 64)
	c.DueInterest = strconv.FormatFloat(totalDueInterest, 'f', 4, 64)
	c.DueFee = strconv.FormatFloat(totalDueFee, 'f', 4, 64)
	c.DuePenalty = strconv.FormatFloat(totalDuePenalty, 'f', 4, 64)

	c.PaidPrincipal = strconv.FormatFloat(totalPaidPrincipal, 'f', 4, 64)
	c.PaidInterest = strconv.FormatFloat(totalPaidInterest, 'f', 4, 64)
	c.PaidFee = strconv.FormatFloat(totalPaidFee, 'f', 4, 64)
	c.PaidPenalty = strconv.FormatFloat(totalPaidPenalty, 'f', 4, 64)
}

// ProcessStatementPayment allocates paymentAmt to billing statements in
// the order defined by RepaymentAllocationOrder.
// Returns the unallocated remainder and the ledger transactions generated.
func (c *CreditAccount) ProcessStatementPayment(statements []entity.BillingStatement, paymentAmt float64, author string, description string) (float64, []entity.CreditTransaction) {
	remaining := paymentAmt
	order := service.ParseAllocationOrder(c.RepaymentAllocationOrder)

	var transactions []entity.CreditTransaction
	var totalPrincipalAlloc, totalIntAlloc, totalFeeAlloc, totalPenAlloc float64

	for i := range statements {
		if remaining <= 0 {
			break
		}
		stmt := &statements[i]
		if stmt.State == valueobject.StatementStatePaid || stmt.State == valueobject.StatementStateUnbilled {
			continue
		}

		duePrincipal, _ := strconv.ParseFloat(stmt.DuePrincipalAmt, 64)
		dueInterest, _ := strconv.ParseFloat(stmt.DueInterestAmt, 64)
		dueFee, _ := strconv.ParseFloat(stmt.DueFeeAmt, 64)
		duePenalty, _ := strconv.ParseFloat(stmt.DuePenaltyAmt, 64)

		alloc := service.AllocateComponents(remaining, service.DueAmounts{
			Principal: duePrincipal,
			Interest:  dueInterest,
			Fee:       dueFee,
			Penalty:   duePenalty,
		}, order)
		remaining = alloc.Remaining

		// Apply allocations to the statement fields
		if alloc.Penalty > 0 {
			paid, _ := strconv.ParseFloat(stmt.PaidPenaltyAmt, 64)
			stmt.PaidPenaltyAmt = strconv.FormatFloat(paid+alloc.Penalty, 'f', 4, 64)
			stmt.DuePenaltyAmt = strconv.FormatFloat(duePenalty-alloc.Penalty, 'f', 4, 64)
			totalPenAlloc += alloc.Penalty
		}
		if alloc.Fee > 0 {
			paid, _ := strconv.ParseFloat(stmt.PaidFeeAmt, 64)
			stmt.PaidFeeAmt = strconv.FormatFloat(paid+alloc.Fee, 'f', 4, 64)
			stmt.DueFeeAmt = strconv.FormatFloat(dueFee-alloc.Fee, 'f', 4, 64)
			totalFeeAlloc += alloc.Fee
		}
		if alloc.Interest > 0 {
			paid, _ := strconv.ParseFloat(stmt.PaidInterestAmt, 64)
			stmt.PaidInterestAmt = strconv.FormatFloat(paid+alloc.Interest, 'f', 4, 64)
			stmt.DueInterestAmt = strconv.FormatFloat(dueInterest-alloc.Interest, 'f', 4, 64)
			totalIntAlloc += alloc.Interest
		}
		if alloc.Principal > 0 {
			paid, _ := strconv.ParseFloat(stmt.PaidPrincipalAmt, 64)
			stmt.PaidPrincipalAmt = strconv.FormatFloat(paid+alloc.Principal, 'f', 4, 64)
			stmt.DuePrincipalAmt = strconv.FormatFloat(duePrincipal-alloc.Principal, 'f', 4, 64)
			totalPrincipalAlloc += alloc.Principal
		}

		// One transaction per component per statement, each linked to the statement, so a
		// reversal can unwind this payment statement by statement.
		statementID := stmt.ID
		repayment := func(txnType valueobject.TransactionType, amount float64) entity.CreditTransaction {
			txn := *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, txnType, strconv.FormatFloat(amount, 'f', 4, 64), c.CurrencyCode, description)
			txn.StatementID = &statementID
			return txn
		}
		if alloc.Penalty > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPenalty, alloc.Penalty))
		}
		if alloc.Fee > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentFee, alloc.Fee))
		}
		if alloc.Interest > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentInterest, alloc.Interest))
		}
		if alloc.Principal > 0 {
			transactions = append(transactions, repayment(valueobject.TransactionTypeRepaymentPrincipal, alloc.Principal))
		}

		// Update statement totals
		totalPaid, _ := strconv.ParseFloat(stmt.TotalPayments, 64)
		stmt.TotalPayments = strconv.FormatFloat(totalPaid+alloc.Total(), 'f', 4, 64)

		// Transition statement state
		remainingDue := (duePrincipal - alloc.Principal) + (dueInterest - alloc.Interest) + (dueFee - alloc.Fee) + (duePenalty - alloc.Penalty)
		if remainingDue <= 0.0001 {
			stmt.State = valueobject.StatementStatePaid
		} else if stmt.State == valueobject.StatementStateIssued || stmt.State == valueobject.StatementStateOverdue {
			stmt.State = valueobject.StatementStatePartiallyPaid
		}
		stmt.UpdatedAt = time.Now()
	}

	if totalPrincipalAlloc > 0 {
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
		amt, _ := strconv.ParseFloat(txn.Amount, 64)

		switch txn.TransactionType {
		case valueobject.TransactionTypeRepaymentPrincipal:
			targetSched.UnwindAllocation(amt, 0, 0, 0)
			c.UnwindAllocation(amt, 0, 0, 0)
			eodBal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
			c.EodBalancePrincipal = strconv.FormatFloat(eodBal+amt, 'f', 4, 64)
		case valueobject.TransactionTypeRepaymentInterest:
			targetSched.UnwindAllocation(0, amt, 0, 0)
			c.UnwindAllocation(0, amt, 0, 0)
		case valueobject.TransactionTypeRepaymentFee:
			targetSched.UnwindAllocation(0, 0, amt, 0)
			c.UnwindAllocation(0, 0, amt, 0)
		case valueobject.TransactionTypeRepaymentPenalty:
			targetSched.UnwindAllocation(0, 0, 0, amt)
			c.UnwindAllocation(0, 0, 0, amt)
		}
	}

	// Unwind overpayment if any
	for _, txn := range reversedTxns {
		if txn.TransactionType == valueobject.TransactionTypeOverpayment {
			amt, _ := strconv.ParseFloat(txn.Amount, 64)
			if c.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
				principal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
				c.EodBalancePrincipal = strconv.FormatFloat(principal+amt, 'f', 4, 64)
			} else {
				// ADVANCE_PAYMENT, and the default applied by ProcessOverpayment.
				advBal, _ := strconv.ParseFloat(c.AdvancePaymentBalance, 64)
				newAdvBal := advBal - amt
				if newAdvBal < 0 {
					newAdvBal = 0
				}
				c.AdvancePaymentBalance = strconv.FormatFloat(newAdvBal, 'f', 4, 64)
			}
		}
	}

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
		amt, _ := strconv.ParseFloat(txn.Amount, 64)

		switch txn.TransactionType {
		case valueobject.TransactionTypeRepaymentPrincipal:
			targetStmt.UnwindAllocation(amt, 0, 0, 0)
			c.UnwindAllocation(amt, 0, 0, 0)
			eodBal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
			c.EodBalancePrincipal = strconv.FormatFloat(eodBal+amt, 'f', 4, 64)
		case valueobject.TransactionTypeRepaymentInterest:
			targetStmt.UnwindAllocation(0, amt, 0, 0)
			c.UnwindAllocation(0, amt, 0, 0)
		case valueobject.TransactionTypeRepaymentFee:
			targetStmt.UnwindAllocation(0, 0, amt, 0)
			c.UnwindAllocation(0, 0, amt, 0)
		case valueobject.TransactionTypeRepaymentPenalty:
			targetStmt.UnwindAllocation(0, 0, 0, amt)
			c.UnwindAllocation(0, 0, 0, amt)
		}
	}

	// Unwind overpayment if any
	for _, txn := range reversedTxns {
		if txn.TransactionType == valueobject.TransactionTypeOverpayment {
			amt, _ := strconv.ParseFloat(txn.Amount, 64)
			if c.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
				principal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
				c.EodBalancePrincipal = strconv.FormatFloat(principal+amt, 'f', 4, 64)
			} else {
				// ADVANCE_PAYMENT, and the default applied by ProcessOverpayment.
				advBal, _ := strconv.ParseFloat(c.AdvancePaymentBalance, 64)
				newAdvBal := advBal - amt
				if newAdvBal < 0 {
					newAdvBal = 0
				}
				c.AdvancePaymentBalance = strconv.FormatFloat(newAdvBal, 'f', 4, 64)
			}
		}
	}

	c.UpdateDueAmountsStatement(statements)
	c.UpdatedAt = time.Now()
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
func (c *CreditAccount) CheckForWriteOff(schedules []entity.InstallmentSchedule, statements []entity.BillingStatement, recognizedInterest float64, now time.Time) ([]entity.CreditTransaction, bool) {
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
func (c *CreditAccount) writeOffOutstanding(schedules []entity.InstallmentSchedule, statements []entity.BillingStatement, recognizedInterest float64, now time.Time, description string) []entity.CreditTransaction {
	if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) && len(schedules) > 0 {
		c.UpdateDueAmounts(schedules)
	}

	principal := roundMoney(parseMoney(c.EodBalancePrincipal))
	interest := roundMoney(recognizedInterest - parseMoney(c.PaidInterest))
	penalty := roundMoney(parseMoney(c.DuePenalty))
	fee := roundMoney(parseMoney(c.DueFee))

	var txns []entity.CreditTransaction
	add := func(typ valueobject.TransactionType, amount float64) string {
		if amount <= 0 {
			return decimalZero
		}
		s := strconv.FormatFloat(amount, 'f', 4, 64)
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

// parseMoney reads a stored money string; empty or invalid reads as 0.
func parseMoney(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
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
func (c *CreditAccount) WriteOff(schedules []entity.InstallmentSchedule, statements []entity.BillingStatement, recognizedInterest float64, now time.Time) ([]entity.CreditTransaction, error) {
	if err := CanWriteOffManual(c.State); err != nil {
		return nil, err
	}
	return c.writeOffOutstanding(schedules, statements, recognizedInterest, now, txnDescManualWriteOff), nil
}

// AuthorizeDrawdown reserves part of the available limit and returns the authorization hold.
// The hold is closed by exactly one SettleDrawdown call.
func (c *CreditAccount) AuthorizeDrawdown(amount float64) (*entity.Drawdown, error) {
	if c.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
		return nil, ErrDrawdownNotSupported
	}
	if c.State != valueobject.AccountStateActive {
		return nil, fmt.Errorf("account is not active")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("drawdown amount must be positive")
	}

	limit, _ := strconv.ParseFloat(c.CreditLimit, 64)
	balance, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
	reserved, _ := strconv.ParseFloat(c.ReservedAmount, 64)

	available := limit - balance - reserved
	if amount > available {
		return nil, fmt.Errorf("%w: available %.4f, requested %.4f", ErrInsufficientLimit, available, amount)
	}

	c.ReservedAmount = strconv.FormatFloat(reserved+amount, 'f', 4, 64)
	c.UpdatedAt = time.Now()

	drawdown := entity.BuildDrawdown(c.CompanyID, c.ID, strconv.FormatFloat(amount, 'f', 4, 64))
	c.RaiseEvent(event.NewDrawdownAuthorized(drawdown.ID, c.ID, c.CompanyID, amount, c.CurrencyCode))

	return drawdown, nil
}

// SettleDrawdown closes an authorization hold and books the amount actually charged.
// The drawdown must belong to this account and still be AUTHORIZED, and the amount may not
// exceed what was authorized. The whole hold is released, so settling for less frees the rest.
func (c *CreditAccount) SettleDrawdown(drawdown *entity.Drawdown, amount float64) (*entity.CreditTransaction, error) {
	if drawdown == nil || drawdown.AccountID != c.ID || drawdown.CompanyID != c.CompanyID {
		return nil, ErrDrawdownNotFound
	}
	if c.State != valueobject.AccountStateActive {
		return nil, fmt.Errorf("account is not active")
	}
	if drawdown.Status != valueobject.DrawdownStatusAuthorized {
		return nil, fmt.Errorf("%w: current status %s", ErrDrawdownNotAuthorized, drawdown.Status)
	}
	if amount <= 0 {
		return nil, fmt.Errorf("settlement amount must be positive")
	}
	authorized, _ := strconv.ParseFloat(drawdown.Amount, 64)
	if amount > authorized+0.00005 {
		return nil, fmt.Errorf("%w: settling %.4f against an authorization of %.4f", ErrDrawdownAmountExceeded, amount, authorized)
	}

	reserved, _ := strconv.ParseFloat(c.ReservedAmount, 64)
	balance, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)

	newReserved := reserved - authorized
	if newReserved < 0 {
		newReserved = 0
	}
	c.ReservedAmount = strconv.FormatFloat(newReserved, 'f', 4, 64)
	c.EodBalancePrincipal = strconv.FormatFloat(balance+amount, 'f', 4, 64)

	orig, _ := strconv.ParseFloat(c.OriginalPrincipal, 64)
	c.OriginalPrincipal = strconv.FormatFloat(orig+amount, 'f', 4, 64)

	now := time.Now()
	c.UpdatedAt = now

	amtStr := strconv.FormatFloat(amount, 'f', 4, 64)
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
func (c *CreditAccount) GenerateEarlySettlementQuote(schedules []entity.InstallmentSchedule, now time.Time) (principal, interest, fees, penalties, waiver, total float64) {
	q := c.earlySettlementTerms(schedules, now)
	return q.principal, q.interest, q.fees, q.penalties, q.waiver, q.total()
}

// settlementTerms is what an early payoff costs today. owedInterest holds, per schedule index,
// the interest charged for that installment.
type settlementTerms struct {
	principal, interest, fees, penalties, waiver float64
	owedInterest                                 map[int]float64
	paidInterest                                 float64
}

func (q settlementTerms) total() float64 {
	return roundMoney(q.principal + q.interest + q.fees + q.penalties)
}

// earlySettlementTerms prices an early payoff (F-16): the outstanding principal, unpaid fees and
// penalties, and only the interest earned up to today and not yet paid. Scheduled interest for
// days that have not passed is waived. Revolving accounts accrue interest daily on their
// statements, so what is due there is already earned.
func (c *CreditAccount) earlySettlementTerms(schedules []entity.InstallmentSchedule, now time.Time) settlementTerms {
	q := settlementTerms{
		principal:    roundMoney(parseMoney(c.EodBalancePrincipal)),
		owedInterest: map[int]float64{},
	}
	if c.RepaymentStructure == string(valueobject.RepaymentStructureStatement) || len(schedules) == 0 {
		q.interest = roundMoney(parseMoney(c.DueInterest))
		q.fees = roundMoney(parseMoney(c.DueFee))
		q.penalties = roundMoney(parseMoney(c.DuePenalty))
		q.paidInterest = parseMoney(c.PaidInterest)
		return q
	}
	for i, s := range schedules {
		q.paidInterest += parseMoney(s.PaidInterestAmt)
		if s.State == valueobject.ScheduleStatePaid || s.State == valueobject.ScheduleStateRestructured || s.State == valueobject.ScheduleStateWrittenOff {
			continue
		}
		due := parseMoney(s.DueInterestAmt)
		owed := roundMoney(math.Min(due, math.Max(0, service.EarnedScheduleInterest(s, now)-parseMoney(s.PaidInterestAmt))))
		q.owedInterest[i] = owed
		q.interest += owed
		q.waiver += due - owed
		q.fees += parseMoney(s.DueFeeAmt)
		q.penalties += parseMoney(s.DuePenaltyAmt)
	}
	q.interest, q.waiver = roundMoney(q.interest), roundMoney(q.waiver)
	q.fees, q.penalties = roundMoney(q.fees), roundMoney(q.penalties)
	return q
}

// ExecuteEarlySettlement settles the account for today's quote and closes it. recognizedInterest
// is the sum of the account's INTEREST_ACCRUAL transactions: interest earned since the last EOD
// run is recognised first, so the interest repaid is all booked as income.
func (c *CreditAccount) ExecuteEarlySettlement(schedules []entity.InstallmentSchedule, now time.Time, recognizedInterest float64, author string) ([]entity.CreditTransaction, error) {
	if c.State != valueobject.AccountStateActive && c.State != valueobject.AccountStateInArrears {
		return nil, fmt.Errorf("cannot early settle account in state %s", c.State)
	}

	q := c.earlySettlementTerms(schedules, now)
	principalAmt, interestAmt, feesAmt, penaltiesAmt := q.principal, q.interest, q.fees, q.penalties

	var transactions []entity.CreditTransaction
	description := txnDescEarlySettlement

	if catchUp := roundMoney(q.paidInterest + interestAmt - recognizedInterest); catchUp > 0 {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, strconv.FormatFloat(catchUp, 'f', 4, 64), c.CurrencyCode, txnDescEarlyInterest))
	}

	if principalAmt > 0 {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPrincipal, strconv.FormatFloat(principalAmt, 'f', 4, 64), c.CurrencyCode, description))
	}
	if interestAmt > 0 {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentInterest, strconv.FormatFloat(interestAmt, 'f', 4, 64), c.CurrencyCode, description))
	}
	if feesAmt > 0 {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentFee, strconv.FormatFloat(feesAmt, 'f', 4, 64), c.CurrencyCode, description))
	}
	if penaltiesAmt > 0 {
		transactions = append(transactions, *entity.BuildCreditTransaction(c.CompanyID, c.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPenalty, strconv.FormatFloat(penaltiesAmt, 'f', 4, 64), c.CurrencyCode, description))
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
		s.RecordAllocation(parseMoney(s.DuePrincipalAmt), owed, parseMoney(s.DueFeeAmt), parseMoney(s.DuePenaltyAmt))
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

	principalVal, _ := strconv.ParseFloat(c.EodBalancePrincipal, 64)
	if principalVal <= 0 {
		return nil, fmt.Errorf("cannot restructure: outstanding principal is 0")
	}

	// Handle restructure fee if provided
	if restructureFee != "" {
		feeVal, _ := strconv.ParseFloat(restructureFee, 64)
		if feeVal > 0 {
			if c.RestructureFeeHandling == string(valueobject.RestructureFeeHandlingCapitalize) {
				principalVal += feeVal
				c.EodBalancePrincipal = strconv.FormatFloat(principalVal, 'f', 4, 64)
			} else if c.RestructureFeeHandling == string(valueobject.RestructureFeeHandlingSeparateBilling) {
				dueFeeVal, _ := strconv.ParseFloat(c.DueFee, 64)
				dueFeeVal += feeVal
				c.DueFee = strconv.FormatFloat(dueFeeVal, 'f', 4, 64)
			}
		}
	}

	maxInstallmentNum := 0
	for i := range schedules {
		if schedules[i].InstallmentNumber > maxInstallmentNum {
			maxInstallmentNum = schedules[i].InstallmentNumber
		}
		if schedules[i].State != valueobject.ScheduleStatePaid && schedules[i].State != valueobject.ScheduleStateRestructured {
			schedules[i].State = valueobject.ScheduleStateRestructured
			schedules[i].UpdatedAt = now
		}
	}

	c.InterestRate = newRate
	c.RepaymentNumberOfInstallments = newInstallments
	c.RestructureCount++
	c.UpdatedAt = now

	var newSchedules []entity.InstallmentSchedule
	if c.ReamortizationStrategy == string(valueobject.ReamortizationStrategyLastInstallment) {
		var firstUnpaid *entity.InstallmentSchedule
		for i := range schedules {
			if schedules[i].State != valueobject.ScheduleStatePaid && schedules[i].State != valueobject.ScheduleStateRestructured {
				if firstUnpaid == nil || schedules[i].InstallmentNumber < firstUnpaid.InstallmentNumber {
					firstUnpaid = &schedules[i]
				}
			}
		}

		var prevPMT float64
		if firstUnpaid != nil {
			expPrin, _ := strconv.ParseFloat(firstUnpaid.ExpectedPrincipalAmt, 64)
			expInt, _ := strconv.ParseFloat(firstUnpaid.ExpectedInterestAmt, 64)
			prevPMT = expPrin + expInt
		}

		rateVal, _ := strconv.ParseFloat(newRate, 64)
		daysInYear := service.ResolveDaysInYear(c.DaysInYear, now)

		periodRate := rateVal
		if c.RepaymentPeriodUnit == string(valueobject.PeriodMonth) || c.RepaymentPeriodUnit == string(valueobject.PeriodMonths) {
			periodRate = rateVal / 12.0
		} else if c.RepaymentPeriodUnit == string(valueobject.PeriodWeek) || c.RepaymentPeriodUnit == string(valueobject.PeriodWeeks) {
			periodRate = rateVal / 52.0
		} else if c.RepaymentPeriodUnit == string(valueobject.PeriodDay) || c.RepaymentPeriodUnit == string(valueobject.PeriodDays) {
			periodRate = rateVal / daysInYear
		}

		var expectedPrincipalArr, expectedInterestArr []float64
		outstanding := principalVal
		for i := 0; i < newInstallments; i++ {
			var interestForPeriod, principalForPeriod float64
			if i < newInstallments-1 && prevPMT > 0 {
				interestForPeriod = outstanding * periodRate
				principalForPeriod = prevPMT - interestForPeriod
				if principalForPeriod > outstanding {
					principalForPeriod = outstanding
				}
				if principalForPeriod < 0 {
					principalForPeriod = 0
				}
				outstanding -= principalForPeriod
			} else {
				principalForPeriod = outstanding
				interestForPeriod = outstanding * periodRate
				outstanding = 0
			}
			expectedPrincipalArr = append(expectedPrincipalArr, principalForPeriod)
			expectedInterestArr = append(expectedInterestArr, interestForPeriod)
		}

		origStartDate := now
		for i := 1; i <= newInstallments; i++ {
			dueDate := now
			if c.RepaymentPeriodUnit == string(valueobject.PeriodMonth) || c.RepaymentPeriodUnit == string(valueobject.PeriodMonths) || c.RepaymentPeriodUnit == "" {
				targetYear := origStartDate.Year()
				targetMonth := int(origStartDate.Month()) + i
				for targetMonth > 12 {
					targetMonth -= 12
					targetYear++
				}
				for targetMonth < 1 {
					targetMonth += 12
					targetYear--
				}
				lastDay := time.Date(targetYear, time.Month(targetMonth+1), 0, 0, 0, 0, 0, origStartDate.Location()).Day()
				day := origStartDate.Day()
				if day > lastDay {
					day = lastDay
				}
				dueDate = time.Date(targetYear, time.Month(targetMonth), day, origStartDate.Hour(), origStartDate.Minute(), origStartDate.Second(), origStartDate.Nanosecond(), origStartDate.Location())
			} else if c.RepaymentPeriodUnit == string(valueobject.PeriodWeek) || c.RepaymentPeriodUnit == string(valueobject.PeriodWeeks) {
				dueDate = origStartDate.AddDate(0, 0, 7*i)
			} else if c.RepaymentPeriodUnit == string(valueobject.PeriodDay) || c.RepaymentPeriodUnit == string(valueobject.PeriodDays) {
				dueDate = origStartDate.AddDate(0, 0, i)
			} else {
				targetYear := origStartDate.Year()
				targetMonth := int(origStartDate.Month()) + i
				for targetMonth > 12 {
					targetMonth -= 12
					targetYear++
				}
				for targetMonth < 1 {
					targetMonth += 12
					targetYear--
				}
				lastDay := time.Date(targetYear, time.Month(targetMonth+1), 0, 0, 0, 0, 0, origStartDate.Location()).Day()
				day := origStartDate.Day()
				if day > lastDay {
					day = lastDay
				}
				dueDate = time.Date(targetYear, time.Month(targetMonth), day, origStartDate.Hour(), origStartDate.Minute(), origStartDate.Second(), origStartDate.Nanosecond(), origStartDate.Location())
			}

			dueDate = time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 23, 59, 59, 0, dueDate.Location())
			schedStartDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

			prinStr := strconv.FormatFloat(expectedPrincipalArr[i-1], 'f', 4, 64)
			intStr := strconv.FormatFloat(expectedInterestArr[i-1], 'f', 4, 64)

			sched := entity.InstallmentSchedule{
				ID:                   ulid.Make().String(),
				CompanyID:            c.CompanyID,
				AccountID:            c.ID,
				InstallmentNumber:    i,
				DueDate:              dueDate,
				OriginalDueDate:      dueDate,
				StartDate:            &schedStartDate,
				State:                valueobject.ScheduleStatePending,
				ExpectedPrincipalAmt: prinStr,
				ExpectedInterestAmt:  intStr,
				ExpectedFeeAmt:       decimalZero,
				ExpectedPenaltyAmt:   decimalZero,
				DuePrincipalAmt:      prinStr,
				DueInterestAmt:       intStr,
				DueFeeAmt:            decimalZero,
				DuePenaltyAmt:        decimalZero,
				PaidPrincipalAmt:     decimalZero,
				PaidInterestAmt:      decimalZero,
				PaidFeeAmt:           decimalZero,
				PaidPenaltyAmt:       decimalZero,
				DaysPastDue:          0,
				CreatedAt:            now,
				UpdatedAt:            now,
			}
			newSchedules = append(newSchedules, sched)
		}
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

	// Offset installment numbers to avoid conflicts with the old (now RESTRUCTURED) schedules.
	for i := range newSchedules {
		newSchedules[i].InstallmentNumber = maxInstallmentNum + newSchedules[i].InstallmentNumber
	}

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
			duePrincipal, _ := strconv.ParseFloat(c.DuePrincipal, 64)
			dueInterest, _ := strconv.ParseFloat(c.DueInterest, 64)
			duePenalty, _ := strconv.ParseFloat(c.DuePenalty, 64)
			dueFee, _ := strconv.ParseFloat(c.DueFee, 64)
			totalOverdue := duePrincipal + dueInterest + duePenalty + dueFee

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
				strconv.FormatFloat(totalOverdue, 'f', 2, 64),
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
	if amt, err := strconv.ParseFloat(amount, 64); err != nil || amt <= 0 {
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
	rate, err := strconv.ParseFloat(newRate, 64)
	if err != nil || rate < 0 {
		return fmt.Errorf("%w: interest rate %q must be a non-negative number", ErrInvalidRestructure, newRate)
	}
	if newInstallments <= 0 {
		return fmt.Errorf("%w: installments must be at least 1", ErrInvalidRestructure)
	}
	if restructureFee != "" {
		fee, err := strconv.ParseFloat(restructureFee, 64)
		if err != nil || fee < 0 {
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
