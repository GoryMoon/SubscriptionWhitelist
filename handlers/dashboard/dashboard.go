package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	return inertia.Render("Dashboard", inertia.Props{
		"isBroadcaster": user.IsBroadcaster(),
	})
}
