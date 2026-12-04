package tenant

import (
	"context"
	"testing"

	"github.com/crediq/core/pkg/contextdecorator"
)

func TestScope(t *testing.T) {
	cd := contextdecorator.NewContextDecorator()

	if _, err := Scope(context.Background()); err != ErrScopeRequired {
		t.Fatalf("empty context must fail closed, got %v", err)
	}
	if got, err := Scope(cd.SetCompanyIDCtx(context.Background(), "co-a")); err != nil || got != "co-a" {
		t.Fatalf("expected co-a, got %q %v", got, err)
	}
	if got, err := Scope(WithSystemScope(context.Background())); err != nil || got != "" {
		t.Fatalf("system scope must be unrestricted, got %q %v", got, err)
	}
	both := WithSystemScope(cd.SetCompanyIDCtx(context.Background(), "co-b"))
	if got, err := Scope(both); err != nil || got != "co-b" {
		t.Fatalf("a company must win over system scope, got %q %v", got, err)
	}
}
