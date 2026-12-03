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
)

type CreateFundingSourceController struct {
	createFundingSourceUsecase usecase.CreateFundingSourceUsecase
}

func NewCreateFundingSourceController(uc usecase.CreateFundingSourceUsecase) *CreateFundingSourceController {
	return &CreateFundingSourceController{
		createFundingSourceUsecase: uc,
	}
}

func (c *CreateFundingSourceController) Handle(w http.ResponseWriter, r *http.Request) {
	req, err := rest.BindJSON[request.CreateFundingSourceRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cd := contextdecorator.NewContextDecorator()
	req.CompanyID = cd.GetCompanyIDCtx(r.Context())

	cmd := mapperRequest.ToCreateFundingSourceCommand(&req)
	resp, err := c.createFundingSourceUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, response.BuildFundingSourceResponse(resp)))
}
