package controller

import (
	"encoding/json"
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"

	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/go-chi/chi/v5"
)

type DisburseLoanController struct {
	disburseLoanUsecase usecase.DisburseLoanUsecase
}

func NewDisburseLoanController(uc usecase.DisburseLoanUsecase) *DisburseLoanController {
	return &DisburseLoanController{
		disburseLoanUsecase: uc,
	}
}

func (c *DisburseLoanController) Handle(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")

	var req request.DisburseLoanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	resp, err := c.disburseLoanUsecase.Execute(r.Context(), accountID, req)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, resp))
}
