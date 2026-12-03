package request

import (
	"net/http"
	"strconv"
	"strings"
)

type OperatorFilterType string

const (
	OperatorFilterTypeEqual   OperatorFilterType = "=="
	OperatorFilterTypeLike    OperatorFilterType = "LIKE"
	OperatorFilterTypeIn      OperatorFilterType = "IN"
	OperatorFilterTypeBetween OperatorFilterType = "BETWEEN"
	OperatorFilterTypeCustom  OperatorFilterType = "CUSTOM"
)

type BaseGetRequest struct {
	Filter    map[string]string `form:"filter"`
	FilterAll string            `form:"filter[]"`
	Sort      map[string]string `form:"sort"`
	Paginate
}

type Paginate struct {
	Page int `form:"page"`
	Size int `form:"size"`
}

type BaseGetRequestV2 struct {
	Page            int              `json:"page" validate:"required,min=0"`
	Size            int              `json:"size" validate:"required,min=0"`
	CompanyID       string           `json:"company_id"`
	UserID          string           `json:"user_id"`
	FilterCriteria  []FilterCriteria `json:"filter_criteria"`
	SortingCriteria SortingCriteria  `json:"sorting_criteria"`
}

type FilterCriteria struct {
	Field       string             `json:"field"`
	Operator    OperatorFilterType `json:"operator"`
	Value       string             `json:"value"`
	SecondValue string             `json:"second_value"`
	Values      []string           `json:"values"`
}

type SortingCriteria struct {
	CustomFieldSort string `json:"custom_field_sort"`
	Field           string `json:"field"`
	Order           string `json:"order"`
}

func BuildBaseGetRequestData(r *http.Request, err error) BaseGetRequest {
	var payload BaseGetRequest

	// Convert url.Values to map[string]string
	filterMap := make(map[string]string)
	for key, values := range r.URL.Query() {
		if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") {
			// Extract the field name from "filter[name]" format
			fieldName := key[len("filter[") : len(key)-1]
			if fieldName != "" {
				filterMap[fieldName] = values[0]
			}
		}
	}

	payload.Filter = filterMap

	payload.FilterAll = r.URL.Query().Get("filter[]")

	// Convert url.Values to map[string]string for sort
	sortMap := make(map[string]string)
	for key, values := range r.URL.Query() {
		if strings.HasPrefix(key, "sort[") && strings.HasSuffix(key, "]") {
			// Extract the field name from "sort[field]" format
			fieldName := key[len("sort[") : len(key)-1]
			sortMap[fieldName] = values[0]
		}
	}
	payload.Sort = sortMap

	pageParam := r.URL.Query().Get("page")
	page, err := strconv.Atoi(pageParam)
	if err != nil {
		page = 1
	}
	payload.Page = page

	sizeParam := r.URL.Query().Get("size")
	size, err := strconv.Atoi(sizeParam)
	if err != nil {
		size = 100
	}
	payload.Size = size

	return payload
}
