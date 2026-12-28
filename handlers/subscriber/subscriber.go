package subscriber

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Load(r, user, "steam"); err != nil {
		return web.Fail(err)
	}

	entries, err := model.Query[models.ListEntry]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if len(entries) > 0 {
		if err := model.LoadMany(r, entries, "minecraft", "channel.owner"); err != nil {
			return web.Fail(err)
		}
	}

	ids := services.From(r).IDs
	now := date.Now(r).UTC()
	dtos := make([]entryDTO, 0, len(entries))
	for i := range entries {
		entry := &entries[i]
		entrySqid, err := ids.EncodeEntry(entry.ID)
		if err != nil {
			return web.Fail(err)
		}
		channelSqid, err := ids.EncodeChannel(entry.ChannelID)
		if err != nil {
			return web.Fail(err)
		}

		dto := entryDTO{
			EntrySqid:     entrySqid,
			ChannelSqid:   channelSqid,
			Username:      entry.Username,
			SteamLinked:   entry.SteamID != nil,
			Valid:         entry.Valid,
			InvalidatedAt: entry.InvalidatedAt,
			CreatedAt:     entry.CreatedAt,
			UpdatedAt:     entry.UpdatedAt,
		}

		if entry.Channel != nil {
			dto.ChannelEnabled = entry.Channel.Enabled
			if entry.Channel.Owner != nil {
				dto.ChannelName = entry.Channel.Owner.Name
				dto.ChannelDisplayName = entry.Channel.Owner.DisplayName
				dto.ChannelAvatarURL = entry.Channel.Owner.AvatarURL
			}
			if !entry.Valid && entry.InvalidatedAt != nil && entry.Channel.GracePeriodHours > 0 {
				if entry.IsEffectivelyValid(now, entry.Channel.GracePeriodHours) {
					endsAt := entry.InvalidatedAt.Add(time.Duration(entry.Channel.GracePeriodHours) * time.Hour)
					dto.InGracePeriod = true
					dto.GracePeriodEndsAt = &endsAt
				}
			}
		}

		if entry.Minecraft != nil {
			mcName := entry.Minecraft.Username
			mcUUID := entry.Minecraft.UUID
			dto.MinecraftUsername = &mcName
			dto.MinecraftUUID = &mcUUID
		}

		dtos = append(dtos, dto)
	}

	var steamDTO *steamAccountDTO
	if user.Steam != nil {
		steamDTO = &steamAccountDTO{
			SteamID:    user.Steam.SteamID,
			Name:       user.Steam.Name,
			ProfileURL: user.Steam.ProfileURL,
		}
	}

	return inertia.Render("subscriber/Index", inertia.Props{
		"entries": dtos,
		"steam":   steamDTO,
	})
}

func SearchChannels(r *web.Request) *web.Response {
	items, err := actions.SearchEnabledChannels(r, r.URL.Query().Get("q"), 8)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"channels": items})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	entry, early := findOwnedEntry(r, user)
	if early != nil {
		return early
	}

	var input updateEntryInput
	if err := r.BindInto(&input); err != nil && !errors.Is(err, io.EOF) {
		return web.Fail(err)
	}

	err := actions.UpdateSubscriberEntry(r, user, entry, input.Username)
	switch {
	case errors.Is(err, actions.ErrUsernameInvalid):
		return web.Invalid("username", fmt.Sprintf("Username must be 1–%d characters with no control characters.", actions.MaxEntryUsernameLength))
	case errors.Is(err, actions.ErrUsernameUnchanged):
		return web.Invalid("username", "Provided username is the same as the already saved one.")
	case errors.Is(err, actions.ErrUsernameTaken):
		return web.Invalid("username", "That username is already on this channel's allowlist.")
	case errors.Is(err, actions.ErrNotSubscribed):
		return web.Back().With("error", "You are not subscribed to this channel, so your entry was marked expired and could not be updated.")
	case errors.Is(err, actions.ErrChannelNotFound):
		return web.Back().With("error", "Channel not found.")
	case err != nil:
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.SyncMinecraftName{EntryID: entry.ID}); err != nil {
		slog.WarnContext(r, "dispatch sync minecraft name failed after subscriber edit", "entry_id", entry.ID, "error", err)
	}

	label := entry.Username
	if entry.Channel != nil && entry.Channel.Owner != nil && entry.Channel.Owner.DisplayName != "" {
		return web.Back().With("status", "Updated username for "+entry.Channel.Owner.DisplayName)
	}
	return web.Back().With("status", "Updated username to "+label)
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	entry, early := findOwnedEntry(r, user)
	if early != nil {
		return early
	}

	if err := actions.DeleteSubscriberEntry(r, entry); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Removed allowlist entry")
}

func LinkSteam(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	entry, early := findOwnedEntry(r, user)
	if early != nil {
		return early
	}

	err := actions.LinkEntrySteam(r, user, entry)
	switch {
	case errors.Is(err, actions.ErrSteamNotLinked):
		return web.Back().With("error", "Link a Steam account on your profile first.")
	case errors.Is(err, actions.ErrEntrySteamAlreadyLinked):
		return web.Back().With("error", "Steam is already linked to this entry.")
	case err != nil:
		return web.Fail(err)
	}

	return web.Back().With("status", "Steam linked to allowlist entry")
}

func UnlinkSteam(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	entry, early := findOwnedEntry(r, user)
	if early != nil {
		return early
	}

	err := actions.UnlinkEntrySteam(r, entry)
	switch {
	case errors.Is(err, actions.ErrEntrySteamNotLinked):
		return web.Back().With("error", "Steam is not linked to this entry.")
	case err != nil:
		return web.Fail(err)
	}

	return web.Back().With("status", "Steam unlinked from allowlist entry")
}

func Recheck(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var input recheckInput
	if err := r.BindInto(&input); err != nil && !errors.Is(err, io.EOF) {
		return web.Fail(err)
	}

	var channelID int64
	var singleEntryID int64
	if input.EntrySqid != "" {
		entryID, ok := services.From(r).IDs.DecodeEntry(input.EntrySqid)
		if !ok {
			return web.Abort(http.StatusNotFound)
		}
		entry, err := model.Find[models.ListEntry](r, entryID)
		if errors.Is(err, sql.ErrNoRows) || entry.UserID == nil || *entry.UserID != user.ID {
			return web.Abort(http.StatusNotFound)
		}
		if err != nil {
			return web.Fail(err)
		}
		channelID = entry.ChannelID
		singleEntryID = entry.ID
	}

	res, err := actions.SyncUserSubscriptions(r, user.ID, channelID)
	if err != nil {
		slog.WarnContext(r, "subscriber subscription recheck failed", "user_id", user.ID, "channel_id", channelID, "error", err)
		return web.Back().With("error", "Could not verify subscriptions with Twitch right now. Please try again.")
	}

	if singleEntryID != 0 {
		updated, err := model.Find[models.ListEntry](r, singleEntryID)
		if err != nil {
			return web.Fail(err)
		}
		if updated.Valid {
			return web.Back().With("status", "Subscription is active and verified")
		}
		return web.Back().With("status", "Subscription is not currently active")
	}

	if res.Checked == 0 {
		return web.Back().With("status", "No allowlist entries to check")
	}
	if res.Changed == 0 {
		return web.Back().With("status", fmt.Sprintf("Checked %d subscription(s) — all up to date", res.Checked))
	}
	return web.Back().With("status", fmt.Sprintf("Checked %d subscription(s) — %d updated", res.Checked, res.Changed))
}

func findOwnedEntry(r *web.Request, user *models.TwitchUser) (*models.ListEntry, *web.Response) {
	entryID, ok := services.From(r).IDs.DecodeEntry(r.PathValue("entry"))
	if !ok {
		return nil, web.Abort(http.StatusNotFound)
	}

	entry, err := model.Find[models.ListEntry](r, entryID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	if entry.UserID == nil || *entry.UserID != user.ID {
		return nil, web.Abort(http.StatusNotFound)
	}

	return &entry, nil
}

type updateEntryInput struct {
	Username string `json:"username"`
}

type recheckInput struct {
	EntrySqid string `json:"entrySqid"`
}

type entryDTO struct {
	EntrySqid          string     `json:"entrySqid"`
	ChannelSqid        string     `json:"channelSqid"`
	ChannelName        string     `json:"channelName"`
	ChannelDisplayName string     `json:"channelDisplayName"`
	ChannelAvatarURL   *string    `json:"channelAvatarUrl"`
	ChannelEnabled     bool       `json:"channelEnabled"`
	Username           string     `json:"username"`
	MinecraftUsername  *string    `json:"minecraftUsername"`
	MinecraftUUID      *string    `json:"minecraftUuid"`
	SteamLinked        bool       `json:"steamLinked"`
	Valid              bool       `json:"valid"`
	InGracePeriod      bool       `json:"inGracePeriod"`
	GracePeriodEndsAt  *time.Time `json:"gracePeriodEndsAt"`
	InvalidatedAt      *time.Time `json:"invalidatedAt"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

type steamAccountDTO struct {
	SteamID    string `json:"steamId"`
	Name       string `json:"name"`
	ProfileURL string `json:"profileUrl"`
}
