package controller

import (
	"net/http"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/contextdecorator"
)

type JournalController struct {
	uc usecase.JournalUsecase
}

func NewJournalController(uc usecase.JournalUsecase) *JournalController {
	return &JournalController{
		uc: uc,
	}
}

// Handle lists journal entries for the caller's company. The company comes from the
// authenticated tenant, not from the query string. A company_id query parameter is only
// honoured for ADMIN tokens; for anyone else a different value is refused, so one company
// can never read another company's ledger by editing the URL.
func (c *JournalController) Handle(w http.ResponseWriter, r *http.Request) {
	tenantID := contextdecorator.NewContextDecorator().GetCompanyIDCtx(r.Context())
	if tenantID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	companyID := tenantID
	if requested := r.URL.Query().Get("company_id"); requested != "" && requested != tenantID {
		claims, ok := middleware.GetAuthClaims(r.Context())
		if !ok || claims.Role != "ADMIN" {
			response.JSON(w, http.StatusForbidden, response.BuildErrorResponse(response.GenericForbidden))
			return
		}
		companyID = requested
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
