package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/go-chi/chi/v5"
)

type WriteOffAccountController struct {
	uc usecase.WriteOffAccountUsecase
}

func NewWriteOffAccountController(uc usecase.WriteOffAccountUsecase) *WriteOffAccountController {
	return &WriteOffAccountController{
		uc: uc,
	}
}

func (c *WriteOffAccountController) Handle(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	resp, err := c.uc.Execute(r.Context(), accountID)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, resp))
}
