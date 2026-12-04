package response

import (
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	moduleAggregate "github.com/crediq/core/internal/pkg/module/domain/aggregate"
	moduleEntity "github.com/crediq/core/internal/pkg/module/domain/entity"
	moduleView "github.com/crediq/core/internal/pkg/module/application/view"
)

func ToAccountResponse(v *view.AccountDetailView) *response.AccountResponse {
	if v == nil {
		return nil
	}
	return &response.AccountResponse{
		ID:                  v.ID,
		CompanyID:           v.CompanyID,
		UserID:              v.UserID,
		State:               v.State,
		CurrencyCode:        v.CurrencyCode,
		CreditLimit:         v.CreditLimit,
		OriginalPrincipal:   v.OriginalPrincipal,
		EodBalancePrincipal: v.EodBalancePrincipal,
		NextDueDate:         v.NextDueDate,
		CreatedAt:           v.CreatedAt,
	}
}

func ToAccountSummaryResponse(v *view.AccountSummaryView) *response.AccountResponse {
	if v == nil {
		return nil
	}
	return &response.AccountResponse{
		ID:                  v.ID,
		CompanyID:           v.CompanyID,
		State:               v.State,
		EodBalancePrincipal: v.EodBalancePrincipal,
	}
}

func ToPaymentResponse(v *view.PaymentView) *response.PaymentResponse {
	if v == nil {
		return nil
	}
	return &response.PaymentResponse{
		ID:                v.ID,
		Status:            v.Status,
		Amount:            v.Amount,
		CurrencyCode:      v.CurrencyCode,
		IdempotencyKey:    v.IdempotencyKey,
		PaymentMethod:     v.PaymentMethod,
		PaymentChannel:    v.PaymentChannel,
		ExternalReference: v.ExternalReference,
		Metadata:          v.Metadata,
		CreatedAt:         v.CreatedAt,
	}
}

func ToPaymentListResponse(vv []view.PaymentView) []response.PaymentResponse {
	res := make([]response.PaymentResponse, 0, len(vv))
	for _, v := range vv {
		res = append(res, *ToPaymentResponse(&v))
	}
	return res
}

func ToScheduleResponse(v *view.ScheduleView) *response.ScheduleResponse {
	if v == nil {
		return nil
	}
	return &response.ScheduleResponse{
		ID:                      v.ID,
		InstallmentNumber:       v.InstallmentNumber,
		DueDate:                 v.DueDate,
		OriginalDueDate:         v.OriginalDueDate,
		StartDate:               v.StartDate,
		State:                   v.State,
		ExpectedPrincipalAmount: v.ExpectedPrincipalAmount,
		ExpectedInterestAmount:  v.ExpectedInterestAmount,
		ExpectedFeeAmount:       v.ExpectedFeeAmount,
		ExpectedPenaltyAmount:   v.ExpectedPenaltyAmount,
		DuePrincipalAmount:      v.DuePrincipalAmount,
		DueInterestAmount:       v.DueInterestAmount,
		DueFeeAmount:            v.DueFeeAmount,
		DuePenaltyAmount:        v.DuePenaltyAmount,
		PaidPrincipalAmount:     v.PaidPrincipalAmount,
		PaidInterestAmount:      v.PaidInterestAmount,
		PaidFeeAmount:           v.PaidFeeAmount,
		PaidPenaltyAmount:       v.PaidPenaltyAmount,
		DaysPastDue:             v.DaysPastDue,
		LastPenaltyAppliedDate:  v.LastPenaltyAppliedDate,
		LastInterestAppliedDate: v.LastInterestAppliedDate,
		RepaidDate:              v.RepaidDate,
	}
}

func ToScheduleListResponse(vv []view.ScheduleView) []response.ScheduleResponse {
	res := make([]response.ScheduleResponse, 0, len(vv))
	for _, v := range vv {
		res = append(res, *ToScheduleResponse(&v))
	}
	return res
}

func ToStatementResponse(v *view.StatementView) *response.StatementResponse {
	if v == nil {
		return nil
	}
	return &response.StatementResponse{
		ID:                     v.ID,
		StatementDate:          v.StatementDate,
		DueDate:                v.DueDate,
		State:                  v.State,
		PreviousBalance:        v.PreviousBalance,
		TotalTransactions:      v.TotalTransactions,
		TotalPayments:          v.TotalPayments,
		TotalFees:              v.TotalFees,
		TotalInterest:          v.TotalInterest,
		TotalPenalties:         v.TotalPenalties,
		ClosingBalance:         v.ClosingBalance,
		MinimumPaymentDue:      v.MinimumPaymentDue,
		DuePrincipalAmount:     v.DuePrincipalAmount,
		DueInterestAmount:      v.DueInterestAmount,
		DueFeeAmount:           v.DueFeeAmount,
		DuePenaltyAmount:       v.DuePenaltyAmount,
		PaidPrincipalAmount:    v.PaidPrincipalAmount,
		PaidInterestAmount:     v.PaidInterestAmount,
		PaidFeeAmount:          v.PaidFeeAmount,
		PaidPenaltyAmount:      v.PaidPenaltyAmount,
		DaysPastDue:            v.DaysPastDue,
		LastPenaltyAppliedDate: v.LastPenaltyAppliedDate,
	}
}

func ToStatementListResponse(vv []view.StatementView) []response.StatementResponse {
	res := make([]response.StatementResponse, 0, len(vv))
	for _, v := range vv {
		res = append(res, *ToStatementResponse(&v))
	}
	return res
}

func ToTransactionResponse(v *view.TransactionView) *response.TransactionResponse {
	if v == nil {
		return nil
	}
	return &response.TransactionResponse{
		ID:              v.ID,
		CompanyID:       v.CompanyID,
		AccountID:       v.AccountID,
		EntryType:       v.EntryType,
		TransactionType: v.TransactionType,
		Amount:          v.Amount,
		CurrencyCode:    v.CurrencyCode,
		CreatedBy:       v.CreatedBy,
		CreatedAt:       v.CreatedAt,
	}
}

func ToTransactionListResponse(vv []view.TransactionView) []response.TransactionResponse {
	res := make([]response.TransactionResponse, 0, len(vv))
	for _, v := range vv {
		res = append(res, *ToTransactionResponse(&v))
	}
	return res
}

func ToFundingSourceResponse(v *view.FundingSourceView) *response.FundingSourceResponse {
	if v == nil {
		return nil
	}
	return &response.FundingSourceResponse{
		ID:                 v.ID,
		CompanyID:          v.CompanyID,
		Name:               v.Name,
		Type:               v.Type,
		CurrencyCode:       v.CurrencyCode,
		TotalFacilityLimit: v.TotalFacilityLimit,
		UtilizedFacility:   v.UtilizedFacility,
		CreatedAt:          v.CreatedAt,
	}
}

func ToProductResponse(v *moduleView.ProductView) *response.ProductResponse {
	if v == nil {
		return nil
	}
	return &response.ProductResponse{
		ID:                 v.ID,
		CompanyID:          v.CompanyID,
		Name:               v.Name,
		RepaymentStructure: v.RepaymentStructure,
		CurrencyCode:       v.CurrencyCode,
		InterestRate:       v.InterestRate,
	}
}

func ToProductListResponse(vv []moduleView.ProductView) []*response.ProductResponse {
	res := make([]*response.ProductResponse, len(vv))
	for i, v := range vv {
		res[i] = ToProductResponse(&v)
	}
	return res
}

func ToCollectionCaseResponse(v *moduleView.CollectionCaseView) *response.CollectionCaseResponse {
	if v == nil {
		return nil
	}
	return &response.CollectionCaseResponse{
		ID:              v.ID,
		CompanyID:       v.CompanyID,
		AccountID:       v.AccountID,
		Status:          v.Status,
		DPDBucket:       v.DPDBucket,
		AssignedAmount:  v.AssignedAmount,
		AssignedAgentID: v.AssignedAgentID,
		CreatedAt:       v.CreatedAt,
	}
}

func ToCollectionCaseListResponse(vv []moduleView.CollectionCaseView) []*response.CollectionCaseResponse {
	res := make([]*response.CollectionCaseResponse, len(vv))
	for i, v := range vv {
		res[i] = ToCollectionCaseResponse(&v)
	}
	return res
}

func ToCollectionActionResponse(v *moduleView.CollectionActionView) *response.CollectionActionResponse {
	if v == nil {
		return nil
	}
	return &response.CollectionActionResponse{
		ID:               v.ID,
		CollectionCaseID: v.CollectionCaseID,
		ActionType:       v.ActionType,
		Notes:            v.Notes,
		CreatedAt:        v.CreatedAt,
	}
}

func ToCollectionActionListResponse(vv []*moduleView.CollectionActionView) []*response.CollectionActionResponse {
	res := make([]*response.CollectionActionResponse, len(vv))
	for i, v := range vv {
		res[i] = ToCollectionActionResponse(v)
	}
	return res
}

func ToCollectionCaseDetailsResponse(v *moduleView.CollectionCaseDetailsView) *response.CollectionCaseDetailsResponse {
	if v == nil {
		return nil
	}
	return &response.CollectionCaseDetailsResponse{
		CollectionCaseResponse: ToCollectionCaseResponse(v.Case),
		Actions:                ToCollectionActionListResponse(v.Actions),
	}
}

func ToCollectionCaseResponseFromAggregate(cCase *moduleAggregate.CollectionCase) *response.CollectionCaseResponse {
	if cCase == nil {
		return nil
	}
	return &response.CollectionCaseResponse{
		ID:              cCase.ID,
		CompanyID:       cCase.CompanyID,
		AccountID:       cCase.AccountID,
		Status:          string(cCase.Status),
		DPDBucket:       cCase.DPDBucket,
		AssignedAmount:  cCase.AssignedAmount,
		AssignedAgentID: cCase.AssignedAgentID,
		CreatedAt:       cCase.CreatedAt,
	}
}

func ToCollectionActionResponseFromEntity(action *moduleEntity.CollectionAction) *response.CollectionActionResponse {
	if action == nil {
		return nil
	}
	return &response.CollectionActionResponse{
		ID:               action.ID,
		CollectionCaseID: action.CollectionCaseID,
		ActionType:       action.ActionType,
		Notes:            action.Notes,
		CreatedAt:        action.CreatedAt,
	}
}
