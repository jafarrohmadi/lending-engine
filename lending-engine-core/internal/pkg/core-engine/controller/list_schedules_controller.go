package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	mapperResponse "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/go-chi/chi/v5"
)

type ListSchedulesController struct {
	uc usecase.ListSchedulesUsecase
}

func NewListSchedulesController(uc usecase.ListSchedulesUsecase) *ListSchedulesController {
	return &ListSchedulesController{
		uc: uc,
	}
}

func (c *ListSchedulesController) Handle(w http.ResponseWriter, r *http.Request) {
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

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, mapperResponse.ToScheduleListResponse(resp)))
}
