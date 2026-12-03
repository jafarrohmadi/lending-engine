package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/go-chi/chi/v5"
)

type RestructureController struct {
	uc usecase.RestructureUsecase
}

func NewRestructureController(uc usecase.RestructureUsecase) *RestructureController {
	return &RestructureController{
		uc: uc,
	}
}

type RestructureRequest struct {
	InterestRate                  string   `json:"interest_rate"`
	NewInterestRate               *float64 `json:"new_interest_rate"`
	RepaymentNumberOfInstallments int      `json:"repayment_number_of_installments"`
	NewTenor                      *int     `json:"new_tenor"`
	RestructureFee                *string  `json:"restructure_fee"`
	ReamortizationStrategy        *string  `json:"reamortization_strategy"`
	RestructureFeeHandling        *string  `json:"restructure_fee_handling"`
}

func (c *RestructureController) Handle(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	var req RestructureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	rate := req.InterestRate
	if rate == "" && req.NewInterestRate != nil {
		rate = strconv.FormatFloat(*req.NewInterestRate, 'f', 4, 64)
	}

	installments := req.RepaymentNumberOfInstallments
	if installments <= 0 && req.NewTenor != nil {
		installments = *req.NewTenor
	}

	if rate == "" || installments <= 0 {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	fee := ""
	if req.RestructureFee != nil {
		fee = *req.RestructureFee
	}

	strategy := ""
	if req.ReamortizationStrategy != nil {
		strategy = *req.ReamortizationStrategy
	}

	feeHandling := ""
	if req.RestructureFeeHandling != nil {
		feeHandling = *req.RestructureFeeHandling
	}

	err := c.uc.Execute(r.Context(), accountID, rate, installments, fee, strategy, feeHandling)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, map[string]string{
		"message": "account restructured successfully",
	}))
}
