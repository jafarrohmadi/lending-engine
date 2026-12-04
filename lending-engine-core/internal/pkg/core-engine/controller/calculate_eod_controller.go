package controller

import (
	"errors"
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
	var batchErr *usecase.EODBatchError
	if errors.As(err, &batchErr) {
		failed := make([]map[string]string, 0, len(batchErr.Failures))
		for _, f := range batchErr.Failures {
			failed = append(failed, map[string]string{"account_id": f.AccountID, "error": f.Err.Error()})
		}
		status := http.StatusMultiStatus // some accounts were processed, some were not
		if batchErr.Succeeded() == 0 {
			status = http.StatusInternalServerError
		}
		response.JSON(w, status, map[string]any{
			"status_code": status,
			"message":     "EOD calculation finished with failures",
			"data": map[string]any{
				"total":     batchErr.Total,
				"processed": batchErr.Succeeded(),
				"failed":    failed,
			},
		})
		return
	}
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, map[string]string{
		"message": "EOD calculation triggered successfully",
	}))
}
