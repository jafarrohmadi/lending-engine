package aggregate

import (
	"time"
)

type CreditProduct struct {
	ID                            string    `db:"id" json:"id"`
	CompanyID                     string    `db:"company_id" json:"company_id"`
	Name                          string    `db:"name" json:"name"`
	RepaymentStructure            string    `db:"repayment_structure" json:"repayment_structure"`
	CurrencyCode                  string    `db:"currency_code" json:"currency_code"`
	MinLoanAmount                 string    `db:"min_loan_amount" json:"min_loan_amount"`
	MaxLoanAmount                 string    `db:"max_loan_amount" json:"max_loan_amount"`
	MinTenor                      int       `db:"min_tenor" json:"min_tenor"`
	MaxTenor                      int       `db:"max_tenor" json:"max_tenor"`
	MaxRestructureCount           int       `db:"max_restructure_count" json:"max_restructure_count"`
	InterestRate                  string    `db:"interest_rate" json:"interest_rate"`
	InterestType                  string    `db:"interest_type" json:"interest_type"`
	DaysInYear                    string    `db:"days_in_year" json:"days_in_year"`
	RepaymentNumberOfInstallments int       `db:"repayment_number_of_installments" json:"repayment_number_of_installments"`
	RepaymentPeriodUnit           string    `db:"repayment_period_unit" json:"repayment_period_unit"`
	PenaltyRate                   string    `db:"penalty_rate" json:"penalty_rate"`
	RepaymentAllocationOrder      string    `db:"repayment_allocation_order" json:"repayment_allocation_order"`
	ProcessingFeeValue            string    `db:"processing_fee_value" json:"processing_fee_value"`
	ProcessingFeeType             string    `db:"processing_fee_type" json:"processing_fee_type"`
	ProcessingFeeFrequency        string    `db:"processing_fee_frequency" json:"processing_fee_frequency"`
	MinimumPaymentPercentage      string    `db:"minimum_payment_percentage" json:"minimum_payment_percentage"`
	OverpaymentHandling           string    `db:"overpayment_handling" json:"overpayment_handling"`
	ReamortizationStrategy        string    `db:"reamortization_strategy" json:"reamortization_strategy"`
	RestructureFeeHandling        string    `db:"restructure_fee_handling" json:"restructure_fee_handling"`
	AccountDirection              string    `db:"account_direction" json:"account_direction"`
	PenaltyBookingType            string    `db:"penalty_booking_type" json:"penalty_booking_type"`
	EnableInterestPenaltyCap      bool      `db:"enable_interest_penalty_cap" json:"enable_interest_penalty_cap"`
	InterestPenaltyCapPercentage  string    `db:"interest_penalty_cap_percentage" json:"interest_penalty_cap_percentage"`
	ArrearsTolerancePeriod        int       `db:"arrears_tolerance_period" json:"arrears_tolerance_period"`
	DefaultDPDThreshold           int       `db:"default_dpd_threshold" json:"default_dpd_threshold"`
	StatementDueDays              int       `db:"statement_due_days" json:"statement_due_days"`
	EnableJournalEntries          bool      `db:"enable_journal_entries" json:"enable_journal_entries"`
	IsSimulation                  bool      `db:"is_simulation" json:"is_simulation"`
	GLCashAccountCode             string    `db:"gl_cash_account_code" json:"gl_cash_account_code"`
	GLPrincipalPortfolioCode      string    `db:"gl_principal_portfolio_code" json:"gl_principal_portfolio_code"`
	GLInterestReceivableCode      string    `db:"gl_interest_receivable_code" json:"gl_interest_receivable_code"`
	GLInterestIncomeCode          string    `db:"gl_interest_income_code" json:"gl_interest_income_code"`
	GLPenaltyIncomeCode           string    `db:"gl_penalty_income_code" json:"gl_penalty_income_code"`
	GLFeeIncomeCode               string    `db:"gl_fee_income_code" json:"gl_fee_income_code"`
	GLBadDebtExpenseCode          string    `db:"gl_bad_debt_expense_code" json:"gl_bad_debt_expense_code"`
	GLAdvancePaymentCode          string    `db:"gl_advance_payment_code" json:"gl_advance_payment_code"`
	CreatedAt                     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt                     time.Time `db:"updated_at" json:"updated_at"`
}

func (CreditProduct) TableName() string {
	return "credit_products"
}
