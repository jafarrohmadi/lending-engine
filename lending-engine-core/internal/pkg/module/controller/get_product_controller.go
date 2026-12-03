package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	respMapper "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/go-chi/chi/v5"
)

type GetProductController struct {
	getProductUsecase usecase.GetProductUsecase
}

func NewGetProductController(uc usecase.GetProductUsecase) *GetProductController {
	return &GetProductController{
		getProductUsecase: uc,
	}
}

func (c *GetProductController) Handle(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	productView, err := c.getProductUsecase.Execute(r.Context(), id)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := respMapper.ToProductResponse(productView)
	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, resp))
}
