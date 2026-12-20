package domains

import (
	"net/http"
	"strings"

	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/services"
)

// TrustHosts enforces Laravel's production Host allowlist while allowing
// container/orchestrator readiness probes to reach /health/ready over loopback
// or internal container IPs without a custom Host header.
type TrustHosts struct {
	Hosts []string
}

func (m TrustHosts) Handle(r *web.Request, next web.Next) *web.Response {
	if r.URL.Path == "/health/ready" {
		return next(r)
	}

	return middleware.TrustHosts{Hosts: m.Hosts}.Handle(r, next)
}

// LegacyDomainRedirect redirects non-API web GET/HEAD requests arriving on
// LEGACY_DOMAIN (whitelist.gorymoon.se) to PRIMARY_DOMAIN (sublist.gorymoon.se)
// with 301 Moved Permanently, preserving path and query string.
// Requests to /api*, /list*, and /health* are always served directly.
type LegacyDomainRedirect struct{}

func (LegacyDomainRedirect) Handle(r *web.Request, next web.Next) *web.Response {
	svc := services.From(r)
	legacy := strings.ToLower(strings.TrimSpace(svc.Config.LegacyDomain))
	primary := strings.TrimSpace(svc.Config.PrimaryDomain)

	if legacy == "" || primary == "" || strings.EqualFold(legacy, primary) {
		return next(r)
	}

	host := strings.ToLower(r.Hostname())
	if host != legacy {
		return next(r)
	}

	if isDirectLegacyPath(r.URL.Path) {
		return next(r)
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return next(r)
	}

	path := r.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	target := "https://" + primary + path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}

	return web.Redirect(target).WithStatus(http.StatusMovedPermanently)
}

func isDirectLegacyPath(path string) bool {
	if path == "" {
		return false
	}
	switch {
	case path == "/health", strings.HasPrefix(path, "/health/"),
		path == "/api", strings.HasPrefix(path, "/api/"),
		path == "/list", strings.HasPrefix(path, "/list/"):
		return true
	default:
		return false
	}
}
