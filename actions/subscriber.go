package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/models"
	"app/services"
)

const MaxEntryUsernameLength = 64

var (
	ErrChannelNotFound         = errors.New("subscriber: channel not found")
	ErrChannelDisabled         = errors.New("subscriber: channel allowlist is disabled")
	ErrAlreadyListed           = errors.New("subscriber: already listed on this channel")
	ErrNotSubscribed           = errors.New("subscriber: not subscribed to this channel")
	ErrUsernameInvalid         = errors.New("subscriber: invalid username")
	ErrUsernameTaken           = errors.New("subscriber: username already taken on this channel")
	ErrUsernameUnchanged       = errors.New("subscriber: username is unchanged")
	ErrSteamNotLinked          = errors.New("subscriber: steam account not linked")
	ErrEntrySteamAlreadyLinked = errors.New("subscriber: steam already linked to this entry")
	ErrEntrySteamNotLinked     = errors.New("subscriber: steam is not linked to this entry")
)

// ChannelSearchItem represents an enabled channel returned by autocomplete search.
type ChannelSearchItem struct {
	Name        string  `json:"name"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
}

// SafeRelativePath returns raw if it is a safe local redirect path (starts with
// a single "/", contains no backslashes, schemes, or control characters), or "".
func SafeRelativePath(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, "/\\") {
		return ""
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f || r == '\\' {
			return ""
		}
	}
	return raw
}

// FindChannelByOwnerName resolves a broadcaster and their owned channel by
// Twitch login (case-insensitive). Returns ErrChannelNotFound when missing.
func FindChannelByOwnerName(ctx context.Context, name string) (*models.Channel, *models.TwitchUser, error) {
	login := strings.TrimSpace(name)
	if login == "" {
		return nil, nil, ErrChannelNotFound
	}

	broadcaster, err := model.Query[models.TwitchUser]().
		WhereRaw("LOWER(name) = LOWER(?)", login).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrChannelNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("find channel owner: %w", err)
	}

	if err := model.Load(ctx, &broadcaster, "owned_channel"); err != nil {
		return nil, nil, fmt.Errorf("load owned channel: %w", err)
	}
	if broadcaster.OwnedChannel == nil {
		return nil, nil, ErrChannelNotFound
	}

	broadcaster.OwnedChannel.Owner = &broadcaster
	return broadcaster.OwnedChannel, &broadcaster, nil
}

// SearchEnabledChannels finds up to limit (clamped to 1..10) enabled channels
// whose Twitch login or display name matches query (case-insensitive substring).
func SearchEnabledChannels(ctx context.Context, query string, limit int) ([]ChannelSearchItem, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return []ChannelSearchItem{}, nil
	}

	if limit <= 0 {
		limit = 8
	}
	limit = min(limit, 10)

	enabledOwnerIDs, err := db.Table("channels").
		WhereEq("enabled", true).
		WhereNotNull("owner_user_id").
		Pluck[int64](ctx, "owner_user_id")
	if err != nil {
		return nil, fmt.Errorf("search enabled channels: load enabled owners: %w", err)
	}
	if len(enabledOwnerIDs) == 0 {
		return []ChannelSearchItem{}, nil
	}

	users, err := search.Query[models.TwitchUser](trimmed).
		WhereIn("id", enabledOwnerIDs).
		OrderBy("display_name").
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("search enabled channels: %w", err)
	}

	rows := make([]ChannelSearchItem, 0, len(users))
	for _, u := range users {
		rows = append(rows, ChannelSearchItem{
			Name:        u.Name,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
		})
	}
	return rows, nil
}

// AddSubscriberEntry validates eligibility and inserts a new subscriber
// ListEntry, marking the target channel dirty. Callers should dispatch
// jobs.SyncMinecraftName for the returned entry after success.
func AddSubscriberEntry(ctx context.Context, user *models.TwitchUser, ch *models.Channel, rawUsername string, attachSteam bool) (*models.ListEntry, error) {
	if ch == nil {
		return nil, ErrChannelNotFound
	}
	if !ch.Enabled {
		return nil, ErrChannelDisabled
	}

	username, err := validateEntryUsername(rawUsername)
	if err != nil {
		return nil, err
	}

	alreadyListed, err := model.Query[models.ListEntry]().
		WhereEq("channel_id", ch.ID).
		WhereEq("user_id", user.ID).
		Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("check existing entry: %w", err)
	}
	if alreadyListed {
		return nil, ErrAlreadyListed
	}

	subbed, err := services.From(ctx).Twitch.IsUserSubscribed(ctx, user, ch)
	if err != nil {
		return nil, fmt.Errorf("check twitch subscription: %w", err)
	}
	if !subbed {
		return nil, ErrNotSubscribed
	}

	var steamID *int64
	if attachSteam {
		if err := model.LoadMissing(ctx, user, "steam"); err != nil {
			return nil, fmt.Errorf("load user steam: %w", err)
		}
		if user.Steam == nil {
			return nil, ErrSteamNotLinked
		}
		id := user.Steam.ID
		steamID = &id
	}

	taken, err := model.Query[models.ListEntry]().
		WhereEq("channel_id", ch.ID).
		WhereEq("username", username).
		Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("check username uniqueness: %w", err)
	}
	if taken {
		return nil, ErrUsernameTaken
	}

	entry := models.ListEntry{
		ChannelID: ch.ID,
		UserID:    &user.ID,
		SteamID:   steamID,
		Username:  username,
		Valid:     true,
	}

	if err := db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &entry); err != nil {
			return err
		}
		return markChannelsDirty(tx, []int64{ch.ID})
	}); err != nil {
		if mapped := mapEntryUniqueViolation(err); mapped != nil {
			return nil, mapped
		}
		return nil, fmt.Errorf("create subscriber entry: %w", err)
	}

	return &entry, nil
}

// UpdateSubscriberEntry validates and updates a subscriber's username on an
// existing entry, clearing any stale Minecraft link and pruning orphaned rows.
// Matches v1 regression behavior: if the user is no longer subscribed, an
// active entry is marked invalid and dirty before returning ErrNotSubscribed.
// Callers should dispatch jobs.SyncMinecraftName for entry.ID after success.
func UpdateSubscriberEntry(ctx context.Context, user *models.TwitchUser, entry *models.ListEntry, rawUsername string) error {
	username, err := validateEntryUsername(rawUsername)
	if err != nil {
		return err
	}
	if username == entry.Username {
		return ErrUsernameUnchanged
	}

	if err := model.LoadMissing(ctx, entry, "channel.owner"); err != nil {
		return fmt.Errorf("load entry channel owner: %w", err)
	}
	if entry.Channel == nil {
		return ErrChannelNotFound
	}

	taken, err := model.Query[models.ListEntry]().
		WhereEq("channel_id", entry.ChannelID).
		WhereEq("username", username).
		Where("id", "<>", entry.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check username uniqueness: %w", err)
	}
	if taken {
		return ErrUsernameTaken
	}

	subbed := false
	if entry.Valid {
		subbed, err = services.From(ctx).Twitch.IsUserSubscribed(ctx, user, entry.Channel)
		if err != nil {
			return fmt.Errorf("check twitch subscription: %w", err)
		}
	}

	if !entry.Valid || !subbed {
		if entry.Valid {
			now := date.Now(ctx).UTC()
			if err := db.Transaction(ctx, func(tx context.Context) error {
				if err := model.Update(tx, entry, db.Values{
					"valid":          false,
					"invalidated_at": &now,
				}); err != nil {
					return err
				}
				return markChannelsDirty(tx, []int64{entry.ChannelID})
			}); err != nil {
				return fmt.Errorf("invalidate expired entry: %w", err)
			}
		}
		return ErrNotSubscribed
	}

	prevMCID := entry.MinecraftID
	if err := db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Update(tx, entry, db.Values{
			"username":     username,
			"minecraft_id": nil,
		}); err != nil {
			return err
		}
		if err := deleteOrphanMinecraftUser(tx, prevMCID); err != nil {
			return err
		}
		return markChannelsDirty(tx, []int64{entry.ChannelID})
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return ErrUsernameTaken
		}
		return fmt.Errorf("update subscriber entry: %w", err)
	}

	return nil
}

// LinkEntrySteam attaches the user's linked Steam account to entry and marks
// its channel dirty.
func LinkEntrySteam(ctx context.Context, user *models.TwitchUser, entry *models.ListEntry) error {
	if err := model.LoadMissing(ctx, user, "steam"); err != nil {
		return fmt.Errorf("load user steam: %w", err)
	}
	if user.Steam == nil {
		return ErrSteamNotLinked
	}
	if entry.SteamID != nil {
		return ErrEntrySteamAlreadyLinked
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Update(tx, entry, db.Values{"steam_id": user.Steam.ID}); err != nil {
			return err
		}
		return markChannelsDirty(tx, []int64{entry.ChannelID})
	})
}

// UnlinkEntrySteam removes the Steam link from entry and marks its channel dirty.
func UnlinkEntrySteam(ctx context.Context, entry *models.ListEntry) error {
	if entry.SteamID == nil {
		return ErrEntrySteamNotLinked
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Update(tx, entry, db.Values{"steam_id": nil}); err != nil {
			return err
		}
		return markChannelsDirty(tx, []int64{entry.ChannelID})
	})
}

// DeleteSubscriberEntry deletes entry, prunes any orphaned minecraft_users row,
// and marks the channel dirty in a single transaction.
func DeleteSubscriberEntry(ctx context.Context, entry *models.ListEntry) error {
	prevMCID := entry.MinecraftID
	channelID := entry.ChannelID

	return db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Delete(tx, entry); err != nil {
			return err
		}
		if err := deleteOrphanMinecraftUser(tx, prevMCID); err != nil {
			return err
		}
		return markChannelsDirty(tx, []int64{channelID})
	})
}

func mapEntryUniqueViolation(err error) error {
	if !db.IsUniqueViolation(err) {
		return nil
	}
	if strings.Contains(err.Error(), "user_id") {
		return ErrAlreadyListed
	}
	return ErrUsernameTaken
}

// validateEntryUsername trims whitespace and enforces general game-friendly
// bounds (1–64 runes, no control characters or newlines).
func validateEntryUsername(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > MaxEntryUsernameLength {
		return "", ErrUsernameInvalid
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", ErrUsernameInvalid
		}
	}
	return trimmed, nil
}
