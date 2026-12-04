// Package tenant decides which company a repository query may touch.
//
// Every request that reaches the API carries a company (set by the Tenant middleware), and
// repositories must filter by it, so a record id from another company reads as "not found".
// Background jobs that legitimately work across companies (the EOD scheduler listing accounts)
// have to say so explicitly with WithSystemScope. A context with neither is an error, so a
// forgotten tenant fails closed instead of silently reading every company's rows.
package tenant

import (
	"context"
	"errors"

	"github.com/crediq/core/pkg/contextdecorator"
)

// ErrScopeRequired means a repository was called with a context that has no company and is
// not marked as a system job.
var ErrScopeRequired = errors.New("lending-engine-core: tenant scope required: no company in context")

type systemScopeKey struct{}

// WithSystemScope marks ctx as an internal cross-company job. Use it only in schedulers and
// workers, never on a request path.
func WithSystemScope(ctx context.Context) context.Context {
	return context.WithValue(ctx, systemScopeKey{}, true)
}

// Scope returns the company id a query must be limited to. An empty string with a nil error
// means "all companies" and is only returned for a system-scope context that has no company.
// A company in the context always wins, even on a system-scope context.
func Scope(ctx context.Context) (string, error) {
	if companyID := contextdecorator.NewContextDecorator().GetCompanyIDCtx(ctx); companyID != "" {
		return companyID, nil
	}
	if system, _ := ctx.Value(systemScopeKey{}).(bool); system {
		return "", nil
	}
	return "", ErrScopeRequired
}
