package request

type CreateProductRequest struct {
	CompanyID                     string `json:"-"`
	Name                          string `json:"name" validate:"required"`
	RepaymentStructure            string `json:"repayment_structure" validate:"required"`
	CurrencyCode                  string `json:"currency_code" validate:"required,len=3"`
	MinLoanAmount                 string `json:"min_loan_amount" validate:"required"`
	MaxLoanAmount                 string `json:"max_loan_amount" validate:"required"`
	MinTenor                      int    `json:"min_tenor" validate:"required,min=1"`
	MaxTenor                      int    `json:"max_tenor" validate:"required,min=1"`
	MaxRestructureCount           int    `json:"max_restructure_count"`
	InterestRate                  string `json:"interest_rate" validate:"required"`
	InterestType                  string `json:"interest_type" validate:"required"`
	RepaymentNumberOfInstallments int    `json:"repayment_number_of_installments"`
	RepaymentPeriodUnit           string `json:"repayment_period_unit"`
	PenaltyRate                   string `json:"penalty_rate"`
	RepaymentAllocationOrder      string `json:"repayment_allocation_order"`
	ProcessingFeeValue            string `json:"processing_fee_value"`
	ProcessingFeeType             string `json:"processing_fee_type"`
	ProcessingFeeFrequency        string `json:"processing_fee_frequency"`
	MinimumPaymentPercentage      string `json:"minimum_payment_percentage"`
	OverpaymentHandling           string `json:"overpayment_handling"`
	ReamortizationStrategy        string `json:"reamortization_strategy"`
	RestructureFeeHandling        string `json:"restructure_fee_handling"`
	ArrearsTolerancePeriod        int    `json:"arrears_tolerance_period"`
	DefaultDPDThreshold           int    `json:"default_dpd_threshold"`
	StatementDueDays              int    `json:"statement_due_days"`
	DaysInYear                    string `json:"days_in_year"`
	EnableInterestPenaltyCap      bool   `json:"enable_interest_penalty_cap"`
	InterestPenaltyCapPercentage  string `json:"interest_penalty_cap_percentage"`
	BillingCutOffDay              int    `json:"billing_cut_off_day"`
	BillingDueDay                 int    `json:"billing_due_day"`
	PenaltyBookingType            string `json:"penalty_booking_type"`
	EnableJournalEntries          bool   `json:"enable_journal_entries"`
	GLCashAccountCode             string `json:"gl_cash_account_code"`
	GLPrincipalPortfolioCode      string `json:"gl_principal_portfolio_code"`
	GLInterestReceivableCode      string `json:"gl_interest_receivable_code"`
	GLInterestIncomeCode          string `json:"gl_interest_income_code"`
	GLPenaltyIncomeCode           string `json:"gl_penalty_income_code"`
	GLFeeIncomeCode               string `json:"gl_fee_income_code"`
	GLBadDebtExpenseCode          string `json:"gl_bad_debt_expense_code"`
	GLAdvancePaymentCode          string `json:"gl_advance_payment_code"`
}
