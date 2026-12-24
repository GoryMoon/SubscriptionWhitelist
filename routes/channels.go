package routes

import (
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
)

// Channels registers Reverb private channel authorization callbacks served at
// POST /broadcasting/auth. All channel identifiers use canonical Sqids.
func Channels(channel *routing.Channels) {
	channel.Private("channel.{channel}", authorizeChannel)
	channel.Private("users.{user}", authorizeUser)
	channel.Private("admin.ops", authorizeAdminOps)
}

// authorizeChannel resolves the channel Sqid (or legacy Hashid) and checks
// policies.ViewChannel (owner, manager, moderator, or global admin).
func authorizeChannel(r *web.Request, _ *models.TwitchUser) (bool, error) {
	ch, err := actions.FindChannelByPublicID(r, r.PathValue("channel"))
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return auth.Can(r, policies.ViewChannel(ch))
}

// authorizeUser allows a signed-in user to subscribe only to their own Sqid
// channel for personal events such as MCUserSyncDone.
func authorizeUser(r *web.Request, user *models.TwitchUser) (bool, error) {
	encoded, err := services.From(r).IDs.EncodeUser(user.ID)
	if err != nil {
		return false, err
	}
	return encoded == r.PathValue("user"), nil
}

// authorizeAdminOps restricts live operations and sync-run broadcasts to
// global admins via policies.ViewAdminDashboard.
func authorizeAdminOps(r *web.Request, _ *models.TwitchUser) (bool, error) {
	return auth.Can(r, policies.ViewAdminDashboard())
}
