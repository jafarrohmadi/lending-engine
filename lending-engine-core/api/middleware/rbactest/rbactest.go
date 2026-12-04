// Package rbactest checks a router's routes against the RBAC policy. It is imported only from
// _test.go files.
package rbactest

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/crediq/core/api/middleware"
)

var Roles = []string{"ADMIN", "OPS", "RISK", "AUDITOR"}

var param = regexp.MustCompile(`\{[^}]+\}`)

// Intent is the access rule stated in the security-fixes design, evaluated on the route pattern
// (not on ids): ADMIN everything; every role may read; every role may log out and refresh; AUDITOR
// no mutations; RISK mutates only freeze, unfreeze, write-off, restructure and collections; OPS
// mutates everything except write-off, companies, webhooks, funding and auth/register.
func Intent(role, method, pattern string) bool {
	if role == "ADMIN" {
		return true
	}
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return true
	}
	segs := strings.Split(strings.Trim(pattern, "/"), "/")
	has := func(names ...string) bool {
		for _, s := range segs {
			for _, n := range names {
				if s == n {
					return true
				}
			}
		}
		return false
	}
	n := len(segs)
	if n >= 2 && segs[n-2] == "auth" && (segs[n-1] == "logout" || segs[n-1] == "refresh") {
		return true
	}
	switch role {
	case "RISK":
		return has("freeze", "unfreeze", "write-off", "restructure", "collections")
	case "OPS":
		register := n >= 2 && segs[n-2] == "auth" && segs[n-1] == "register"
		return !register && !has("write-off", "companies", "webhooks", "funding")
	}
	return false
}

// CheckRoutes walks r (whose patterns are relative to prefix, for example "/api/v1"). Every
// mutating route must have a policy line, and for every route and role the middleware's answer
// must equal Intent. Routes in skip (method and full pattern, "POST /api/v1/auth/login") are not
// behind RequireAuth and are ignored. Returns the number of routes checked.
func CheckRoutes(t *testing.T, r chi.Routes, prefix string, skip ...string) int {
	t.Helper()
	skipped := map[string]bool{}
	for _, s := range skip {
		skipped[s] = true
	}
	checked := 0
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		full := prefix + route
		if skipped[method+" "+full] {
			return nil
		}
		checked++
		concrete := param.ReplaceAllString(full, "x-1")
		mutating := method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
		if mutating && !middleware.HasRoutePolicy(method, concrete) {
			t.Errorf("%s %s has no RBAC policy line; non-ADMIN roles are denied by default", method, full)
		}
		for _, role := range Roles {
			want := Intent(role, method, full)
			if got := middleware.Authorized(role, method, concrete); got != want {
				t.Errorf("%s %s %s: authorized=%v, intent=%v", role, method, full, got, want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return checked
}
