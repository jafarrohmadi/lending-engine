package controller

import (
	"net/http"
	"time"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
)

type CalculateEODController struct {
	uc usecase.CalculateEODUsecase
}

func NewCalculateEODController(uc usecase.CalculateEODUsecase) *CalculateEODController {
	return &CalculateEODController{
		uc: uc,
	}
}

func (c *CalculateEODController) Handle(w http.ResponseWriter, r *http.Request) {
	err := c.uc.Execute(r.Context(), time.Now())
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, map[string]string{
		"message": "EOD calculation triggered successfully",
	}))
}
