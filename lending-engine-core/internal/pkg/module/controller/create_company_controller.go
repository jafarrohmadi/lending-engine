package controller

import (
	"encoding/json"
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	reqMapper "github.com/crediq/core/internal/delivery/rest/mapper/request"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
)

type CreateCompanyController struct {
	createCompanyUsecase usecase.CreateCompanyUsecase
}

func NewCreateCompanyController(uc usecase.CreateCompanyUsecase) *CreateCompanyController {
	return &CreateCompanyController{
		createCompanyUsecase: uc,
	}
}

func (c *CreateCompanyController) Handle(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cmd := reqMapper.ToCreateCompanyCommand(&req)
	company, err := c.createCompanyUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := response.BuildCompanyResponse(company)
	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, resp))
}
