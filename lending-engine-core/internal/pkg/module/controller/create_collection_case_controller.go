package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	reqMapper "github.com/crediq/core/internal/delivery/rest/mapper/request"
	respMapper "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/rest"
)

type CreateCollectionCaseController struct {
	createCaseUsecase usecase.CreateCollectionCaseUsecase
}

func NewCreateCollectionCaseController(uc usecase.CreateCollectionCaseUsecase) *CreateCollectionCaseController {
	return &CreateCollectionCaseController{
		createCaseUsecase: uc,
	}
}

func (c *CreateCollectionCaseController) Handle(w http.ResponseWriter, r *http.Request) {
	req, err := rest.BindJSON[request.CreateCollectionCaseRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cmd := reqMapper.ToCreateCollectionCaseCommand(&req)
	cCase, err := c.createCaseUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := respMapper.ToCollectionCaseResponseFromAggregate(cCase)
	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, resp))
}
