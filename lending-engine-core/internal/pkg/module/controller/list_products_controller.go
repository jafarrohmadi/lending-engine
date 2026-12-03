package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	respMapper "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/contextdecorator"
)

type ListProductsController struct {
	listProductsUsecase usecase.ListProductsUsecase
}

func NewListProductsController(uc usecase.ListProductsUsecase) *ListProductsController {
	return &ListProductsController{
		listProductsUsecase: uc,
	}
}

func (c *ListProductsController) Handle(w http.ResponseWriter, r *http.Request) {
	cd := contextdecorator.NewContextDecorator()
	companyID := cd.GetCompanyIDCtx(r.Context())

	productsList, err := c.listProductsUsecase.Execute(r.Context(), companyID)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := respMapper.ToProductListResponse(productsList)
	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, resp))
}
