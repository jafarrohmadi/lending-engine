package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	mapperRequest "github.com/crediq/core/internal/delivery/rest/mapper/request"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/rest"
	"github.com/go-chi/chi/v5"
)

type RecordPaymentController struct {
	recordPaymentUsecase usecase.RecordPaymentUsecase
}

func NewRecordPaymentController(uc usecase.RecordPaymentUsecase) *RecordPaymentController {
	return &RecordPaymentController{
		recordPaymentUsecase: uc,
	}
}

func (c *RecordPaymentController) Handle(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")

	req, err := rest.BindJSON[request.RecordPaymentRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cd := contextdecorator.NewContextDecorator()
	req.CompanyID = cd.GetCompanyIDCtx(r.Context())
	req.IdempotencyKey = cd.GetIdempotencyKeyCtx(r.Context())

	cmd := mapperRequest.ToRecordPaymentCommand(accountID, &req)
	resp, err := c.recordPaymentUsecase.Execute(r.Context(), accountID, *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, response.BuildAccountResponse(resp)))
}
