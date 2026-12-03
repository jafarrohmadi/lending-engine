package controller

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	mapperRequest "github.com/crediq/core/internal/delivery/rest/mapper/request"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/rest"
)

type OriginateAccountController struct {
	originateAccountUsecase usecase.OriginateAccountUsecase
}

func NewOriginateAccountController(uc usecase.OriginateAccountUsecase) *OriginateAccountController {
	return &OriginateAccountController{
		originateAccountUsecase: uc,
	}
}

func (c *OriginateAccountController) Handle(w http.ResponseWriter, r *http.Request) {
	req, err := rest.BindJSON[request.OriginateAccountRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cmd := mapperRequest.ToOriginateAccountCommand(&req)
	resp, err := c.originateAccountUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, response.BuildAccountResponse(resp)))
}
