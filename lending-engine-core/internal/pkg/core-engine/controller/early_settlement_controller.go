package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/rest"
	"github.com/go-chi/chi/v5"
)

type EarlySettlementController struct {
	uc usecase.EarlySettlementUsecase
}

func NewEarlySettlementController(uc usecase.EarlySettlementUsecase) *EarlySettlementController {
	return &EarlySettlementController{
		uc: uc,
	}
}

func (c *EarlySettlementController) GetQuote(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	quote, err := c.uc.GetQuote(r.Context(), accountID)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, quote))
}

func (c *EarlySettlementController) Settle(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	req, err := rest.BindJSON[request.EarlySettleRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	err = c.uc.Execute(
		r.Context(),
		accountID,
		req.CompanyID,
		req.IdempotencyKey,
		req.Amount,
		req.PaymentMethod,
		req.PaymentChannel,
		req.ExternalReference,
	)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, map[string]string{
		"message": "account early settled successfully",
	}))
}
