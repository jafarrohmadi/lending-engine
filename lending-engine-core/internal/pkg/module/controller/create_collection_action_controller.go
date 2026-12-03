package controller

import (
	"encoding/json"
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	reqMapper "github.com/crediq/core/internal/delivery/rest/mapper/request"
	respMapper "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/go-chi/chi/v5"
)

type CreateCollectionActionController struct {
	createCollectionActionUsecase usecase.CreateCollectionActionUsecase
}

func NewCreateCollectionActionController(uc usecase.CreateCollectionActionUsecase) *CreateCollectionActionController {
	return &CreateCollectionActionController{
		createCollectionActionUsecase: uc,
	}
}

func (c *CreateCollectionActionController) Handle(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "case_id")
	if caseID == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	var req request.CreateCollectionActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	cmd := reqMapper.ToCreateCollectionActionCommand(caseID, &req)
	action, err := c.createCollectionActionUsecase.Execute(r.Context(), *cmd)
	if err != nil {
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := respMapper.ToCollectionActionResponseFromEntity(action)
	response.JSON(w, http.StatusCreated, response.BuildSuccessResponseWithData(response.Created, resp))
}
