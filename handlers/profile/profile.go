package profile

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Load(r, user, "steam", "patreon"); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile", inertia.Props{
		"user":    user,
		"steam":   user.Steam,
		"patreon": user.Patreon,
	})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	accessToken, err := actions.DeleteAccount(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.LogoutCurrentDevice(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	if accessToken != "" {
		if err := services.From(r).Twitch.RevokeToken(r, accessToken); err != nil {
			slog.WarnContext(r, "twitch token revoke failed after account deletion", "error", err)
		}
	}

	return web.RedirectRoute("login").With("status", "Successfully removed account")
}
