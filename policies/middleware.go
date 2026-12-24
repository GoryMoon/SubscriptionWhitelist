package policies

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// RequireBroadcaster allows broadcasters and global admins through.
// Guests fail with auth.ErrUnauthenticated; non-broadcasters get 403 for JSON
// requests or a redirect to home for browsers.
type RequireBroadcaster struct{}

func (RequireBroadcaster) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	if !user.IsBroadcaster() {
		if r.ExpectsJSON() {
			return web.Fail(&web.Error{Status: http.StatusForbidden, Message: "Broadcaster access required."})
		}
		return web.RedirectRoute("home")
	}

	return next(r)
}

// RequireAdmin authorizes requests against ViewAdminDashboard().
type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentUser(r) == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	if err := auth.Authorize(r, ViewAdminDashboard()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
