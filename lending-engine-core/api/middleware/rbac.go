package middleware

import (
	"net/http"
	"path"
	"regexp"
	"strings"
)

// routePolicy grants a mutating method on an anchored path pattern (relative to /api/v1) to roles
// other than ADMIN. ADMIN may do everything; every signed-in role may read.
type routePolicy struct {
	method  string
	pattern *regexp.Regexp
	roles   []string
}

func policy(method, pattern string, roles ...string) routePolicy {
	return routePolicy{method: method, pattern: regexp.MustCompile("^" + pattern + "$"), roles: roles}
}

const idSegment = `[^/]+`

const (
	roleOps     = "OPS"
	roleRisk    = "RISK"
	roleAuditor = "AUDITOR"
)

// rbacPolicies lists every mutating route. A mutation that matches no line is denied for every role
// except ADMIN, so a new route fails closed until it gets a line here (TestRBAC_*RoutesMatchPolicy
// walks the real routers and fails on a route without one). Routes with no roles are ADMIN only.
var rbacPolicies = []routePolicy{
	policy(http.MethodPost, `/credit-accounts`, roleOps),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/disburse`, roleOps),
	policy(http.MethodPatch, `/credit-accounts/`+idSegment+`/(freeze|unfreeze)`, roleOps, roleRisk),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/write-off`, roleRisk),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/payments`, roleOps),
	policy(http.MethodPost, `/payments/`+idSegment+`/reverse`, roleOps),
	policy(http.MethodPost, `/transactions`, roleOps),
	policy(http.MethodPost, `/funding`),
	policy(http.MethodPost, `/eod/calculate`, roleOps),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/drawdowns/authorize`, roleOps),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/drawdowns/`+idSegment+`/settle`, roleOps),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/early-settle`, roleOps),
	policy(http.MethodPost, `/credit-accounts/`+idSegment+`/restructure`, roleOps, roleRisk),
	policy(http.MethodPost, `/companies`),
	policy(http.MethodPost, `/products`, roleOps),
	policy(http.MethodPost, `/collections`, roleOps, roleRisk),
	policy(http.MethodPost, `/collections/`+idSegment+`/actions`, roleOps, roleRisk),
	policy(http.MethodPost, `/webhooks`),
	policy(http.MethodPost, `/auth/register`),
	// Signing out and refreshing your own token are open to every role. Without this RISK and
	// AUDITOR users could not log out, so their tokens could never be revoked.
	policy(http.MethodPost, `/auth/(logout|refresh)`, roleOps, roleRisk, roleAuditor),
}

// relativePath cleans the request path (so doubled slashes and dot segments cannot dodge a
// pattern) and strips the /api/v1 mount.
func relativePath(requestPath string) string {
	cleaned := path.Clean("/" + requestPath)
	if rest, ok := strings.CutPrefix(cleaned, "/api/v1"); ok && (rest == "" || rest[0] == '/') {
		return rest
	}
	return cleaned
}

func findPolicy(method, requestPath string) (routePolicy, bool) {
	rel := relativePath(requestPath)
	for _, p := range rbacPolicies {
		if p.method == method && p.pattern.MatchString(rel) {
			return p, true
		}
	}
	return routePolicy{}, false
}

// HasRoutePolicy reports whether a mutating request has a policy line.
func HasRoutePolicy(method, requestPath string) bool {
	_, ok := findPolicy(method, requestPath)
	return ok
}

// Authorized reports whether role may call method on requestPath.
func Authorized(role, method, requestPath string) bool {
	if role == "ADMIN" {
		return true
	}
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return true
	}
	p, ok := findPolicy(method, requestPath)
	if !ok {
		return false
	}
	for _, r := range p.roles {
		if r == role {
			return true
		}
	}
	return false
}
