package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	"github.com/crediq/core/internal/delivery/rest/response"

	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/go-chi/chi/v5"
)

type ReversePaymentController struct {
	reversePaymentUsecase usecase.ReversePaymentUsecase
}

func NewReversePaymentController(uc usecase.ReversePaymentUsecase) *ReversePaymentController {
	return &ReversePaymentController{
		reversePaymentUsecase: uc,
	}
}

func (c *ReversePaymentController) Handle(w http.ResponseWriter, r *http.Request) {
	paymentID := chi.URLParam(r, "id")

	err := c.reversePaymentUsecase.Execute(r.Context(), paymentID)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithoutData(response.Ok))
}
