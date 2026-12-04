package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"

	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// BindJSON decodes the JSON payload, injects context values, and validates the struct.
func BindJSON[T any](r *http.Request) (T, error) {
	var req T

	// Decode JSON if there is a body (ContentLength == -1 for chunked/HTTP2 requests)
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			return req, err
		}
	}

	cd := contextdecorator.NewContextDecorator()
	companyID := cd.GetCompanyIDCtx(r.Context())
	idempotencyKey := cd.GetIdempotencyKeyCtx(r.Context())

	// Use reflection to automatically inject context fields if they exist
	v := reflect.ValueOf(&req).Elem() // req is T, so we take pointer &req and get Elem

	if field := v.FieldByName("CompanyID"); field.IsValid() && field.CanSet() {
		field.SetString(companyID)
	}
	if field := v.FieldByName("IdempotencyKey"); field.IsValid() && field.CanSet() {
		field.SetString(idempotencyKey)
	}

	// Validate struct tags
	if err := validate.Struct(&req); err != nil {
		return req, err
	}

	return req, nil
}
