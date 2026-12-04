package exception

import (
	"context"
	"database/sql"
	"errors"
	"github.com/crediq/core/pkg/safeurl"
	"github.com/crediq/core/pkg/validation"
	"strings"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
)

// unprocessableErrors are domain rule violations that the caller can fix. They are reported
// as 422 with the error message instead of a generic 500.
var unprocessableErrors = []error{
	aggregate.ErrSimulationProductOrigination,
	aggregate.ErrCurrencyMismatch,
	validation.ErrInvalid,
	safeurl.ErrUnsafeURL,
	aggregate.ErrPaymentNotReversible,
	aggregate.ErrSettlementAmountMismatch,
	aggregate.ErrInvalidRestructure,
	aggregate.ErrManualTransactionNotAllowed,
	aggregate.ErrInsufficientLimit,
	aggregate.ErrDrawdownNotSupported,
	aggregate.ErrDrawdownNotAuthorized,
	aggregate.ErrDrawdownAmountExceeded,
	aggregate.ErrInvalidAccountState,
}

func HandleError(ctx context.Context, err error) *response.ApiResponse {
	for _, validationErr := range unprocessableErrors {
		if errors.Is(err, validationErr) {
			code := "VALIDATION_ERROR"
			return &response.ApiResponse{
				StatusCode: 422,
				ErrorCode:  &code,
				Message:    err.Error(),
			}
		}
	}

	if errors.Is(err, aggregate.ErrMaxRestructureExceeded) {
		msg := err.Error()
		prefix := aggregate.ErrMaxRestructureExceeded.Error() + ": "
		if strings.HasPrefix(msg, prefix) {
			msg = msg[len(prefix):]
		}
		return &response.ApiResponse{
			StatusCode: response.MaxRestructureExceeded.HttpStatusCode,
			ErrorCode:  &response.MaxRestructureExceeded.ErrorCode,
			Message:    msg,
		}
	}

	if errors.Is(err, aggregate.ErrNoFundingSourceRegistered) {
		return &response.ApiResponse{
			StatusCode: response.NoFundingSourceRegistered.HttpStatusCode,
			ErrorCode:  &response.NoFundingSourceRegistered.ErrorCode,
			Message:    response.NoFundingSourceRegistered.Message,
		}
	}

	// A lookup that found no row, including a row that belongs to another company (repositories
	// scope every read to the caller's company), is a plain 404.
	if errors.Is(err, sql.ErrNoRows) {
		return response.BuildErrorResponse(response.GenericResourceNotFound)
	}

	// Map known domain errors to HTTP responses
	if strings.Contains(err.Error(), UUIDError.Error()) {
		return response.BuildErrorResponse(response.ValidationError)
	}

	if strings.Contains(err.Error(), IDAlreadyExistsError.Error()) {
		return response.BuildErrorResponse(response.ValidationError) // could be ValidationIDAlreadyExistsError
	}

	if strings.Contains(err.Error(), NotFoundError.Error()) ||
		strings.Contains(err.Error(), AccountNotFound.Error()) ||
		strings.Contains(err.Error(), CollectionCaseNotFound.Error()) ||
		strings.Contains(err.Error(), ScheduleNotFound.Error()) {
		return response.BuildErrorResponse(response.GenericResourceNotFound)
	}

	if strings.Contains(err.Error(), InvalidStatePrecondition.Error()) {
		// Assuming we want to map this to bad request or precondition failed
		return response.BuildErrorResponse(response.ValidationError)
	}

	if strings.Contains(err.Error(), BadRequestError.Error()) {
		return response.BuildErrorResponse(response.ValidationError)
	}

	// Default fallback to Generic Server Error
	return response.BuildErrorResponse(response.GenericServerError)
}
