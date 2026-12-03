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

type RegisterWebhookController struct {
	registerWebhookUsecase usecase.RegisterWebhookUsecase
}

func NewRegisterWebhookController(uc usecase.RegisterWebhookUsecase) *RegisterWebhookController {
	return &RegisterWebhookController{
		registerWebhookUsecase: uc,
	}
}

func (c *RegisterWebhookController) Handle(w http.ResponseWriter, r *http.Request) {
	req, err := rest.BindJSON[request.RegisterWebhookRequest](r)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cmd := reqMapper.ToRegisterWebhookCommand(&req)
	webhook, eventsList, err := c.registerWebhookUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := response.BuildWebhookResponse(webhook, eventsList)
	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, resp))
}
