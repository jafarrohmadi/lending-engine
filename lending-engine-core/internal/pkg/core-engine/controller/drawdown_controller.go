package controller

import (
	"encoding/json"
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/util/decimal"
	"github.com/go-chi/chi/v5"
)

type DrawdownController struct {
	uc usecase.DrawdownUsecase
}

func NewDrawdownController(uc usecase.DrawdownUsecase) *DrawdownController {
	return &DrawdownController{
		uc: uc,
	}
}

// Drawdown amounts are decimal strings ("400000.00"). A JSON number is still accepted during the
// transition period and is read exactly (decimal.JSONAmount).
type AuthorizeDrawdownRequest struct {
	Amount decimal.JSONAmount `json:"amount"`
}

type SettleDrawdownRequest struct {
	Amount           decimal.JSONAmount `json:"amount"`
	SettlementAmount decimal.JSONAmount `json:"settlement_amount"`
}

func (c *DrawdownController) Authorize(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	var req AuthorizeDrawdownRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !req.Amount.Money.IsPositive() {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	drawdownID, err := c.uc.Authorize(r.Context(), accountID, req.Amount.Money)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, map[string]interface{}{
		"drawdown_id": drawdownID,
		"status":      "AUTHORIZED",
	}))
}

func (c *DrawdownController) Settle(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	drawdownID := chi.URLParam(r, "drawdown_id")
	if accountID == "" || drawdownID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	var req SettleDrawdownRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	amt := req.Amount.Money
	if !amt.IsPositive() {
		amt = req.SettlementAmount.Money
	}

	if !amt.IsPositive() {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	err := c.uc.Settle(r.Context(), accountID, drawdownID, amt)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, map[string]interface{}{
		"status": "SETTLED",
	}))
}
