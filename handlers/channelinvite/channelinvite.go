package channelinvite

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	requested := r.PathValue("channel")
	ch, broadcaster, err := actions.FindChannelByOwnerName(r, requested)
	if errors.Is(err, actions.ErrChannelNotFound) {
		return inertia.Render("subscriber/ChannelInvite", inertia.Props{
			"inviteStatus":  "not_found",
			"requestedName": requested,
			"channel":       nil,
			"signInUrl":     nil,
			"existingEntry": nil,
			"steam":         nil,
			"checkError":    nil,
		})
	}
	if err != nil {
		return web.Fail(err)
	}

	channelDTO, err := buildChannelDTO(r, ch, broadcaster)
	if err != nil {
		return web.Fail(err)
	}

	if !ch.Enabled {
		return inertia.Render("subscriber/ChannelInvite", inertia.Props{
			"inviteStatus":  "disabled",
			"requestedName": requested,
			"channel":       channelDTO,
			"signInUrl":     nil,
			"existingEntry": nil,
			"steam":         nil,
			"checkError":    nil,
		})
	}

	user := models.CurrentUser(r)
	if user == nil {
		return inertia.Render("subscriber/ChannelInvite", inertia.Props{
			"inviteStatus":  "guest",
			"requestedName": requested,
			"channel":       channelDTO,
			"signInUrl":     "/auth/twitch/redirect?intended=" + url.QueryEscape("/channel/"+broadcaster.Name),
			"existingEntry": nil,
			"steam":         nil,
			"checkError":    nil,
		})
	}

	if err := model.Load(r, user, "steam"); err != nil {
		return web.Fail(err)
	}

	var steamDTO *steamAccountDTO
	if user.Steam != nil {
		steamDTO = &steamAccountDTO{
			SteamID:    user.Steam.SteamID,
			Name:       user.Steam.Name,
			ProfileURL: user.Steam.ProfileURL,
		}
	}

	existing, err := model.Query[models.ListEntry]().
		WhereEq("channel_id", ch.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err == nil {
		if err := model.Load(r, &existing, "minecraft"); err != nil {
			return web.Fail(err)
		}
		entrySqid, err := services.From(r).IDs.EncodeEntry(existing.ID)
		if err != nil {
			return web.Fail(err)
		}
		var mcName *string
		if existing.Minecraft != nil {
			name := existing.Minecraft.Username
			mcName = &name
		}
		return inertia.Render("subscriber/ChannelInvite", inertia.Props{
			"inviteStatus":  "already_listed",
			"requestedName": requested,
			"channel":       channelDTO,
			"signInUrl":     nil,
			"existingEntry": existingEntryDTO{
				EntrySqid:         entrySqid,
				Username:          existing.Username,
				MinecraftUsername: mcName,
				SteamLinked:       existing.SteamID != nil,
				Valid:             existing.Valid,
			},
			"steam":      steamDTO,
			"checkError": nil,
		})
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}

	subbed, err := services.From(r).Twitch.IsUserSubscribed(r, user, ch)
	if err != nil {
		slog.WarnContext(r, "channel invite subscription check failed", "user_id", user.ID, "channel_id", ch.ID, "error", err)
		return inertia.Render("subscriber/ChannelInvite", inertia.Props{
			"inviteStatus":  "not_subscribed",
			"requestedName": requested,
			"channel":       channelDTO,
			"signInUrl":     nil,
			"existingEntry": nil,
			"steam":         steamDTO,
			"checkError":    "Could not verify your subscription with Twitch right now. Please try again.",
		})
	}

	inviteStatus := "not_subscribed"
	if subbed {
		inviteStatus = "eligible"
	}

	return inertia.Render("subscriber/ChannelInvite", inertia.Props{
		"inviteStatus":  inviteStatus,
		"requestedName": requested,
		"channel":       channelDTO,
		"signInUrl":     nil,
		"existingEntry": nil,
		"steam":         steamDTO,
		"checkError":    nil,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	ch, broadcaster, err := actions.FindChannelByOwnerName(r, r.PathValue("channel"))
	if errors.Is(err, actions.ErrChannelNotFound) {
		return web.Back().With("error", "Channel not found or does not have an allowlist enabled.")
	}
	if err != nil {
		return web.Fail(err)
	}

	var input joinInput
	if err := r.BindInto(&input); err != nil && !errors.Is(err, io.EOF) {
		return web.Fail(err)
	}

	username := input.Username
	attachSteam := input.AttachSteam
	if input.UseSteam {
		if err := model.LoadMissing(r, user, "steam"); err != nil {
			return web.Fail(err)
		}
		if user.Steam == nil {
			return web.Back().With("error", "Link your Steam account first to join with Steam.")
		}
		username = user.Steam.Name
		attachSteam = true
	}

	entry, err := actions.AddSubscriberEntry(r, user, ch, username, attachSteam)
	switch {
	case errors.Is(err, actions.ErrChannelDisabled):
		return web.Back().With("error", "This channel's allowlist is currently disabled.")
	case errors.Is(err, actions.ErrAlreadyListed):
		return web.RedirectRoute("subscriber").With("status", "You are already on "+broadcaster.DisplayName+"'s allowlist.")
	case errors.Is(err, actions.ErrNotSubscribed):
		return web.Back().With("error", "You must be actively subscribed to this channel to join its allowlist.")
	case errors.Is(err, actions.ErrSteamNotLinked):
		return web.Back().With("error", "Link your Steam account first before attaching it to an entry.")
	case errors.Is(err, actions.ErrUsernameInvalid):
		msg := fmt.Sprintf("Username must be 1–%d characters with no control characters.", actions.MaxEntryUsernameLength)
		if input.UseSteam {
			return web.Back().With("error", msg)
		}
		return web.Invalid("username", msg)
	case errors.Is(err, actions.ErrUsernameTaken):
		msg := "That username is already on this channel's allowlist."
		if input.UseSteam {
			return web.Back().With("error", msg)
		}
		return web.Invalid("username", msg)
	case err != nil:
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.SyncMinecraftName{EntryID: entry.ID}); err != nil {
		slog.WarnContext(r, "dispatch sync minecraft name failed after join", "entry_id", entry.ID, "error", err)
	}

	return web.RedirectRoute("subscriber").With("status", "You are now on "+broadcaster.DisplayName+"'s allowlist")
}

func buildChannelDTO(r *web.Request, ch *models.Channel, broadcaster *models.TwitchUser) (channelDTO, error) {
	sqid, err := services.From(r).IDs.EncodeChannel(ch.ID)
	if err != nil {
		return channelDTO{}, err
	}

	plans := ch.AllowedPlans()
	planStrings := make([]string, len(plans))
	for i, plan := range plans {
		planStrings[i] = string(plan)
	}

	return channelDTO{
		Sqid:         sqid,
		Name:         broadcaster.Name,
		DisplayName:  broadcaster.DisplayName,
		AvatarURL:    broadcaster.AvatarURL,
		Enabled:      ch.Enabled,
		AllowedPlans: planStrings,
	}, nil
}

type joinInput struct {
	Username string `json:"username"`
	// AttachSteam links the user's connected Steam account alongside the submitted username (checkbox option).
	AttachSteam bool `json:"attachSteam"`
	// UseSteam performs one-click Steam join, setting the username from Steam's persona name and implying AttachSteam.
	UseSteam bool `json:"useSteam"`
}

type channelDTO struct {
	Sqid         string   `json:"sqid"`
	Name         string   `json:"name"`
	DisplayName  string   `json:"displayName"`
	AvatarURL    *string  `json:"avatarUrl"`
	Enabled      bool     `json:"enabled"`
	AllowedPlans []string `json:"allowedPlans"`
}

type existingEntryDTO struct {
	EntrySqid         string  `json:"entrySqid"`
	Username          string  `json:"username"`
	MinecraftUsername *string `json:"minecraftUsername"`
	SteamLinked       bool    `json:"steamLinked"`
	Valid             bool    `json:"valid"`
}

type steamAccountDTO struct {
	SteamID    string `json:"steamId"`
	Name       string `json:"name"`
	ProfileURL string `json:"profileUrl"`
}
