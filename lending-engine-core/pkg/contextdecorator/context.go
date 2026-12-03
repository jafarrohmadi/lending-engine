package contextdecorator

import (
	"context"

	"github.com/google/uuid"
)

type ContextDecorator struct{}

type (
	CtxCorrelationIDKey string
	CtxRequestIDKey     string
	CtxCompanyIDKey     string
	CtxIdempotencyKey   string
)

var (
	correlationIDCtxKey  = "correlation_id"
	requestIDCtxKey      = "request_id"
	companyIDCtxKey      = "company_id"
	idempotencyKeyCtxKey = "idempotency_key"

	RequestIDContextKey      = CtxRequestIDKey(requestIDCtxKey)
	CorrelationIDContextKey  = CtxCorrelationIDKey(correlationIDCtxKey)
	CompanyIDContextKey      = CtxCompanyIDKey(companyIDCtxKey)
	IdempotencyKeyContextKey = CtxIdempotencyKey(idempotencyKeyCtxKey)

	CorrelationIDHeaderKey  = "Correlation-ID"
	RequestIDHeaderKey      = "Request-ID"
	CompanyIDHeaderKey      = "X-Company-Id"
	IdempotencyKeyHeaderKey = "X-Idempotency-Key"
)

func NewContextDecorator() *ContextDecorator {
	return &ContextDecorator{}
}

func (c *ContextDecorator) GetCompanyIDCtx(ctx context.Context) string {
	return c.getStringValue(ctx, CompanyIDContextKey)
}

func (c *ContextDecorator) SetCompanyIDCtx(ctx context.Context, val string) context.Context {
	return context.WithValue(ctx, CompanyIDContextKey, val)
}

func (c *ContextDecorator) GetIdempotencyKeyCtx(ctx context.Context) string {
	return c.getStringValue(ctx, IdempotencyKeyContextKey)
}

func (c *ContextDecorator) SetIdempotencyKeyCtx(ctx context.Context, val string) context.Context {
	return context.WithValue(ctx, IdempotencyKeyContextKey, val)
}

func (c *ContextDecorator) GetCorrelationIDCtx(ctx context.Context) string {
	return c.getStringValue(ctx, CorrelationIDContextKey)
}

func (c *ContextDecorator) GetRequestIDCtx(ctx context.Context) string {
	return c.getStringValue(ctx, RequestIDContextKey)
}

func (c *ContextDecorator) SetRequestIDCtx(
	ctx context.Context,
	val string,
) context.Context {
	return context.WithValue(ctx, RequestIDContextKey, val)
}

func (c *ContextDecorator) SetCorrelationIDCtx(
	ctx context.Context,
	val string,
) context.Context {
	return context.WithValue(ctx, CorrelationIDContextKey, val)
}

func (c *ContextDecorator) GetOrSetCorrelationID(
	ctx context.Context,
) (context.Context, string) {
	correlationID := c.GetCorrelationIDCtx(ctx)
	if correlationID != "" {
		return ctx, correlationID
	}

	correlationID = uuid.New().String()
	ctx = c.SetCorrelationIDCtx(ctx, correlationID)
	return ctx, correlationID
}

func (c *ContextDecorator) GetOrSetRequestID(
	ctx context.Context,
) (context.Context, string) {
	requestID := c.GetRequestIDCtx(ctx)
	if requestID != "" {
		return ctx, requestID
	}

	requestID = uuid.New().String()
	ctx = c.SetRequestIDCtx(ctx, requestID)
	return ctx, requestID
}

func (c *ContextDecorator) getStringValue(
	ctx context.Context,
	key interface{},
) string {
	value, ok := ctx.Value(key).(string)
	if !ok {
		return ""
	}

	return value
}
