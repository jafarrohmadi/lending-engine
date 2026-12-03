package controller

import (
	"database/sql"
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/exception"
	respMapper "github.com/crediq/core/internal/delivery/rest/mapper/response"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/go-chi/chi/v5"
)

type GetCollectionCaseController struct {
	usecase usecase.GetCollectionCaseUsecase
}

func NewGetCollectionCaseController(uc usecase.GetCollectionCaseUsecase) *GetCollectionCaseController {
	return &GetCollectionCaseController{
		usecase: uc,
	}
}

func (c *GetCollectionCaseController) Handle(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	detailsView, err := c.usecase.Execute(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			apiErr := exception.HandleError(r.Context(), exception.CollectionCaseNotFound)
			response.JSON(w, apiErr.StatusCode, apiErr)
			return
		}
		apiErr := exception.HandleError(r.Context(), err)
		response.JSON(w, apiErr.StatusCode, apiErr)
		return
	}

	resp := respMapper.ToCollectionCaseDetailsResponse(detailsView)
	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, resp))
}
