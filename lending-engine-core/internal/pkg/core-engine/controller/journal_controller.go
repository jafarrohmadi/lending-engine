package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
)

type JournalController struct {
	uc usecase.JournalUsecase
}

func NewJournalController(uc usecase.JournalUsecase) *JournalController {
	return &JournalController{
		uc: uc,
	}
}

func (c *JournalController) Handle(w http.ResponseWriter, r *http.Request) {
	companyID := r.URL.Query().Get("company_id")
	if companyID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}
	accountID := r.URL.Query().Get("account_id")

	entries, err := c.uc.ListJournalEntries(r.Context(), companyID, accountID)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, entries))
}
