package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	reqMapper "github.com/crediq/core/internal/delivery/rest/mapper/request"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/rest"
)

type CreateProductController struct {
	createProductUsecase usecase.CreateProductUsecase
}

func NewCreateProductController(uc usecase.CreateProductUsecase) *CreateProductController {
	return &CreateProductController{
		createProductUsecase: uc,
	}
}

func (c *CreateProductController) Handle(w http.ResponseWriter, r *http.Request) {
	req, err := rest.BindJSON[request.CreateProductRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cmd := reqMapper.ToCreateProductCommand(&req)
	product, err := c.createProductUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := response.BuildProductResponse(product)
	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, resp))
}
