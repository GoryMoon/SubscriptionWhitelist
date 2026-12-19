package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewAdminDashboard() auth.Ability[models.TwitchUser] {
	return func(_ context.Context, user *models.TwitchUser) error {
		return auth.Allow(user.IsAdmin())
	}
}
