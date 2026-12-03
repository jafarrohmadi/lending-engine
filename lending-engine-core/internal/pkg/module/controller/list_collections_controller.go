package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	respMapper "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/contextdecorator"
)

type ListCollectionsController struct {
	listCollectionsUsecase usecase.ListCollectionsUsecase
}

func NewListCollectionsController(uc usecase.ListCollectionsUsecase) *ListCollectionsController {
	return &ListCollectionsController{
		listCollectionsUsecase: uc,
	}
}

func (c *ListCollectionsController) Handle(w http.ResponseWriter, r *http.Request) {
	cd := contextdecorator.NewContextDecorator()
	companyID := cd.GetCompanyIDCtx(r.Context())

	casesList, err := c.listCollectionsUsecase.Execute(r.Context(), companyID)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := respMapper.ToCollectionCaseListResponse(casesList)
	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, resp))
}
