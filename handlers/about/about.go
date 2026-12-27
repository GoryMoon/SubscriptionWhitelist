package about

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/buildinfo"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("About", inertia.Props{
		"buildInfo": buildinfo.Info(),
	})
}
