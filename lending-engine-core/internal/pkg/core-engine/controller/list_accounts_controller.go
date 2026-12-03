package controller

import (
	"net/http"
	"time"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/jmoiron/sqlx"
)

type CreditAccountSummary struct {
	ID                     string    `db:"id" json:"id"`
	CompanyID              string    `db:"company_id" json:"company_id"`
	ProductVersionID       string    `db:"product_version_id" json:"product_version_id"`
	UserID                 string    `db:"user_id" json:"user_id"`
	State                  string    `db:"state" json:"state"`
	CurrencyCode           string    `db:"currency_code" json:"currency_code"`
	CreditLimit            string    `db:"credit_limit" json:"credit_limit"`
	OriginalPrincipal      string    `db:"original_principal" json:"original_principal"`
	EODBalancePrincipal    string    `db:"eod_balance_principal" json:"eod_balance_principal"`
	DaysPastDue            int       `db:"days_past_due" json:"days_past_due"`
	DuePrincipal           string    `db:"due_principal" json:"due_principal"`
	DueInterest            string    `db:"due_interest" json:"due_interest"`
	DuePenalty             string    `db:"due_penalty" json:"due_penalty"`
	DueFee                 string    `db:"due_fee" json:"due_fee"`
	PaidPrincipal          string    `db:"paid_principal" json:"paid_principal"`
	PaidInterest           string    `db:"paid_interest" json:"paid_interest"`
	PaidPenalty            string    `db:"paid_penalty" json:"paid_penalty"`
	PaidFee                string    `db:"paid_fee" json:"paid_fee"`
	RepaymentStructure     string    `db:"repayment_structure" json:"repayment_structure"`
	InterestRate           string    `db:"interest_rate" json:"interest_rate"`
	InterestType           string    `db:"interest_type" json:"interest_type"`
	EnableInterestCap      bool      `db:"enable_interest_penalty_cap" json:"enable_interest_penalty_cap"`
	CreatedAt              time.Time `db:"created_at" json:"created_at"`
}

type ListAccountsController struct {
	db *sqlx.DB
}

func NewListAccountsController(db *sqlx.DB) *ListAccountsController {
	return &ListAccountsController{db: db}
}

func (c *ListAccountsController) Handle(w http.ResponseWriter, r *http.Request) {
	cd := contextdecorator.NewContextDecorator()
	companyID := cd.GetCompanyIDCtx(r.Context())

	var accounts []CreditAccountSummary
	err := c.db.SelectContext(
		r.Context(),
		&accounts,
		`SELECT id, company_id, product_version_id, user_id, state, currency_code,
		        credit_limit, original_principal, eod_balance_principal, days_past_due,
		        due_principal, due_interest, due_penalty, due_fee,
		        paid_principal, paid_interest, paid_penalty, paid_fee,
		        repayment_structure, interest_rate, interest_type,
		        enable_interest_penalty_cap, created_at
		 FROM credit_accounts
		 WHERE company_id = $1
		 ORDER BY created_at DESC
		 LIMIT 200`,
		companyID,
	)
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, response.BuildErrorResponse(response.InternalServerError))
		return
	}
	if accounts == nil {
		accounts = []CreditAccountSummary{}
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, accounts))
}
