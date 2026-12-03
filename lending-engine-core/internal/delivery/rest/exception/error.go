package exception

import (
	"errors"
)

// Common Domain Errors
var UUIDError = errors.New("invalid UUID length")
var IDAlreadyExistsError = errors.New("ID already exists")
var NotFoundError = errors.New("not found error")
var BadRequestError = errors.New("lending-engine-core:bad request")
var InvalidStatePrecondition = errors.New("lending-engine-core:invalid state precondition")

// Specific Domain Errors
var AccountNotFound = errors.New("lending-engine-core:account not found")
var ScheduleNotFound = errors.New("lending-engine-core:schedule not found")
var CollectionCaseNotFound = errors.New("lending-engine-core:collection case not found")
var ScheduleAlreadyPaid = errors.New("lending-engine-core:schedule already paid")
var DisburseAmountMoreThanLimit = errors.New("lending-engine-core:disburse amount more than limit")
