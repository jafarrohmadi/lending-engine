package request

import (
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	moduleCmd "github.com/crediq/core/internal/pkg/module/application/command"
)

func ToCreateFundingSourceCommand(req *request.CreateFundingSourceRequest) *command.CreateFundingSourceCommand {
	return &command.CreateFundingSourceCommand{
		CompanyID:          req.CompanyID,
		Name:               req.Name,
		Type:               req.Type,
		CurrencyCode:       req.CurrencyCode,
		TotalFacilityLimit: req.TotalFacilityLimit,
	}
}

func ToCreateTransactionCommand(req *request.CreateTransactionRequest) *command.CreateTransactionCommand {
	return &command.CreateTransactionCommand{
		CompanyID:       req.CompanyID,
		AccountID:       req.AccountID,
		EntryType:       req.EntryType,
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		CurrencyCode:    req.CurrencyCode,
		Description:     req.Description,
	}
}

func ToOriginateAccountCommand(req *request.OriginateAccountRequest) *command.OriginateAccountCommand {
	return &command.OriginateAccountCommand{
		CompanyID:        req.CompanyID,
		ProductVersionID: req.ProductVersionID,
		UserID:           req.UserID,
		CurrencyCode:     req.CurrencyCode,
		CreditLimit:      req.CreditLimit,
		BillingCycleDate: req.BillingCycleDate,
		Metadata:         req.Metadata,
	}
}

func ToRecordPaymentCommand(accountID string, req *request.RecordPaymentRequest) *command.RecordPaymentCommand {
	return &command.RecordPaymentCommand{
		CompanyID:         req.CompanyID,
		AccountID:         accountID,
		Amount:            req.Amount,
		CurrencyCode:      req.CurrencyCode,
		IdempotencyKey:    req.IdempotencyKey,
		PaymentMethod:     req.PaymentMethod,
		PaymentChannel:    req.PaymentChannel,
		ExternalReference: req.ExternalReference,
		Metadata:          req.Metadata,
	}
}

func ToCreateCompanyCommand(req *request.CreateCompanyRequest) *moduleCmd.CreateCompanyCommand {
	return &moduleCmd.CreateCompanyCommand{
		Name: req.Name,
	}
}

func ToCreateProductCommand(req *request.CreateProductRequest) *moduleCmd.CreateProductCommand {
	return &moduleCmd.CreateProductCommand{
		CompanyID:                     req.CompanyID,
		Name:                          req.Name,
		RepaymentStructure:            req.RepaymentStructure,
		CurrencyCode:                  req.CurrencyCode,
		MinLoanAmount:                 req.MinLoanAmount,
		MaxLoanAmount:                 req.MaxLoanAmount,
		MinTenor:                      req.MinTenor,
		MaxTenor:                      req.MaxTenor,
		MaxRestructureCount:           req.MaxRestructureCount,
		InterestRate:                  req.InterestRate,
		InterestType:                  req.InterestType,
		RepaymentNumberOfInstallments: req.RepaymentNumberOfInstallments,
		RepaymentPeriodUnit:           req.RepaymentPeriodUnit,
		PenaltyRate:                   req.PenaltyRate,
		RepaymentAllocationOrder:      req.RepaymentAllocationOrder,
		ProcessingFeeValue:            req.ProcessingFeeValue,
		ProcessingFeeType:             req.ProcessingFeeType,
		ProcessingFeeFrequency:        req.ProcessingFeeFrequency,
		MinimumPaymentPercentage:      req.MinimumPaymentPercentage,
		OverpaymentHandling:           req.OverpaymentHandling,
		ReamortizationStrategy:        req.ReamortizationStrategy,
		RestructureFeeHandling:        req.RestructureFeeHandling,
		ArrearsTolerancePeriod:        req.ArrearsTolerancePeriod,
		DefaultDPDThreshold:           req.DefaultDPDThreshold,
		StatementDueDays:              req.StatementDueDays,
		DaysInYear:                    req.DaysInYear,
		EnableInterestPenaltyCap:      req.EnableInterestPenaltyCap,
		InterestPenaltyCapPercentage:  req.InterestPenaltyCapPercentage,
		BillingCutOffDay:              req.BillingCutOffDay,
		BillingDueDay:                 req.BillingDueDay,
		PenaltyBookingType:            req.PenaltyBookingType,
		EnableJournalEntries:          req.EnableJournalEntries,
		GLCashAccountCode:             req.GLCashAccountCode,
		GLPrincipalPortfolioCode:      req.GLPrincipalPortfolioCode,
		GLInterestReceivableCode:      req.GLInterestReceivableCode,
		GLInterestIncomeCode:          req.GLInterestIncomeCode,
		GLPenaltyIncomeCode:           req.GLPenaltyIncomeCode,
		GLFeeIncomeCode:               req.GLFeeIncomeCode,
		GLBadDebtExpenseCode:          req.GLBadDebtExpenseCode,
		GLAdvancePaymentCode:          req.GLAdvancePaymentCode,
	}
}

func ToCreateCollectionCaseCommand(req *request.CreateCollectionCaseRequest) *moduleCmd.CreateCollectionCaseCommand {
	return &moduleCmd.CreateCollectionCaseCommand{
		CompanyID:       req.CompanyID,
		AccountID:       req.AccountID,
		DPDBucket:       req.DPDBucket,
		AssignedAmount:  req.AssignedAmount,
		AssignedAgentID: req.AssignedAgentID,
	}
}

func ToCreateCollectionActionCommand(caseID string, req *request.CreateCollectionActionRequest) *moduleCmd.CreateCollectionActionCommand {
	return &moduleCmd.CreateCollectionActionCommand{
		CaseID:     caseID,
		ActionType: req.ActionType,
		Notes:      req.Notes,
	}
}

func ToRegisterWebhookCommand(req *request.RegisterWebhookRequest) *moduleCmd.RegisterWebhookCommand {
	return &moduleCmd.RegisterWebhookCommand{
		CompanyID: req.CompanyID,
		URL:       req.URL,
		Events:    req.Events,
	}
}
