package response

import "net/http"

type Code struct {
	HttpStatusCode int
	ErrorCode      string
	Message        string
}

// Success Codes
var Ok Code = Code{http.StatusOK, "", "Request performed successfully"}
var Created Code = Code{http.StatusCreated, "", "Resource created successfully"}

// Error Codes
var ValidationError Code = Code{http.StatusBadRequest, "VALIDATION_ERROR", "Request validation error"}
var GenericForbidden Code = Code{http.StatusForbidden, "FORBIDDEN", "You are not allowed to access this resource"}
var GenericResourceNotFound Code = Code{http.StatusNotFound, "RESOURCE_NOT_FOUND", "Requested resource not found"}
var GenericServerError Code = Code{http.StatusInternalServerError, "SERVER_ERROR", "There is a problem processing your request. Error has been logged."}
var MaxRestructureExceeded Code = Code{http.StatusUnprocessableEntity, "MAX_RESTRUCTURE_EXCEEDED", "The account has reached the maximum allowed restructure count."}
var NoFundingSourceRegistered Code = Code{http.StatusUnprocessableEntity, "NO_FUNDING_SOURCE_REGISTERED", "No funding source registered for the company and currency"}
