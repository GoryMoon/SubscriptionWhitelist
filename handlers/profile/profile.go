package profile

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Load(r, user, "steam", "patreon", "owned_channel"); err != nil {
		return web.Fail(err)
	}

	entryCount, err := model.Query[models.ListEntry]().
		WhereEq("user_id", user.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	hasOwnedChannel := user.OwnedChannel != nil
	var ownedChannelEntryCount int
	if hasOwnedChannel {
		ownedChannelEntryCount, err = model.Query[models.ListEntry]().
			WhereEq("channel_id", user.OwnedChannel.ID).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	managedCount, err := model.Query[models.ChannelMember]().
		WhereEq("user_id", user.ID).
		Where("role", "<>", models.ChannelRoleOwner).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	auditQuery := model.Query[models.AuditLog]().
		WhereEq("actor_user_id", user.ID)
	if hasOwnedChannel {
		auditQuery = auditQuery.Where("channel_id", "<>", user.OwnedChannel.ID)
	}
	nonOwnedAuditCount, err := auditQuery.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	hasManagedChannels := managedCount > 0 || nonOwnedAuditCount > 0

	var steamDTO *steamAccountDTO
	if user.Steam != nil {
		steamDTO = &steamAccountDTO{
			SteamID:    user.Steam.SteamID,
			Name:       user.Steam.Name,
			ProfileURL: user.Steam.ProfileURL,
		}
	}

	var patreonDTO *patreonAccountDTO
	if user.Patreon != nil {
		patreonDTO = &patreonAccountDTO{
			PatreonID:     user.Patreon.PatreonID,
			Vanity:        user.Patreon.Vanity,
			URL:           user.Patreon.URL,
			CampaignID:    user.Patreon.CampaignID,
			TokenValid:    user.Patreon.TokenValid,
			NeedsCampaign: user.Patreon.CampaignID == nil || *user.Patreon.CampaignID == "",
		}
	}

	return inertia.Render("profile/Index", inertia.Props{
		"user": profileUserDTO{
			UID:                 user.UID,
			Name:                user.Name,
			DisplayName:         user.DisplayName,
			AvatarURL:           user.AvatarURL,
			BroadcasterType:     user.BroadcasterType,
			Role:                user.Role,
			IsBroadcaster:       user.IsBroadcaster(),
			IsAdmin:             user.IsAdmin(),
			ChannelTokenInvalid: hasOwnedChannel && !user.OwnedChannel.TokenValid,
			CreatedAt:           user.CreatedAt,
		},
		"steam":                  steamDTO,
		"patreon":                patreonDTO,
		"entryCount":             entryCount,
		"hasOwnedChannel":        hasOwnedChannel,
		"ownedChannelEntryCount": ownedChannelEntryCount,
		"hasManagedChannels":     hasManagedChannels,
	})
}

func Export(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	siteURL := services.From(r).Config.SiteURL(config.From(r).App.URL)

	archive, filename, err := actions.BuildUserDataExport(r, user, siteURL)
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment(filename, bytes.NewReader(archive)).
		WithHeader("Content-Type", "application/zip").
		WithHeader("Cache-Control", "no-store, private").
		WithHeader("X-Content-Type-Options", "nosniff")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var input deleteAccountInput
	if err := r.BindInto(&input); err != nil && !errors.Is(err, io.EOF) {
		return web.Fail(err)
	}

	accessToken, err := actions.DeleteAccount(r, user, actions.DeleteAccountOptions{
		KeepAuditUsername: input.KeepAuditUsername,
	})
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

type deleteAccountInput struct {
	KeepAuditUsername bool `json:"keepAuditUsername"`
}

type profileUserDTO struct {
	UID                 string            `json:"uid"`
	Name                string            `json:"name"`
	DisplayName         string            `json:"displayName"`
	AvatarURL           *string           `json:"avatarUrl"`
	BroadcasterType     string            `json:"broadcasterType"`
	Role                models.GlobalRole `json:"role"`
	IsBroadcaster       bool              `json:"isBroadcaster"`
	IsAdmin             bool              `json:"isAdmin"`
	ChannelTokenInvalid bool              `json:"channelTokenInvalid"`
	CreatedAt           time.Time         `json:"createdAt"`
}

type steamAccountDTO struct {
	SteamID    string `json:"steamId"`
	Name       string `json:"name"`
	ProfileURL string `json:"profileUrl"`
}

type patreonAccountDTO struct {
	PatreonID     string  `json:"patreonId"`
	Vanity        *string `json:"vanity"`
	URL           *string `json:"url"`
	CampaignID    *string `json:"campaignId"`
	TokenValid    bool    `json:"tokenValid"`
	NeedsCampaign bool    `json:"needsCampaign"`
}
