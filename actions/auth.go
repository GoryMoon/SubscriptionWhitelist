package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/integrations/twitch"
	"app/models"
)

// UpsertTwitchUserOnLogin creates or updates the TwitchUser record with granted scopes
// and encrypted tokens, ensuring broadcasters/admins own a channel and owner membership.
func UpsertTwitchUserOnLogin(ctx context.Context, profile *twitch.User, tok *twitch.TokenResponse) (*models.TwitchUser, error) {
	var user models.TwitchUser

	err := db.Transaction(ctx, func(tx context.Context) error {
		scopes := tok.Scopes
		if scopes == nil {
			scopes = []string{}
		}
		login := strings.ToLower(strings.TrimSpace(profile.Login))

		existing, err := model.Query[models.TwitchUser]().
			WhereEq("uid", profile.ID).
			First(tx)

		switch {
		case errors.Is(err, sql.ErrNoRows):
			// Not found, create a new user
			user = models.TwitchUser{
				UID:             profile.ID,
				Name:            login,
				DisplayName:     profile.DisplayName,
				BroadcasterType: profile.BroadcasterType,
				Role:            models.GlobalRoleUser,
				Scopes:          db.JSON[[]string]{V: scopes},
				AccessToken:     new(crypt.NewEncrypted(tok.AccessToken)),
			}
			if tok.RefreshToken != "" {
				user.RefreshToken = new(crypt.NewEncrypted(tok.RefreshToken))
			}
			if err := model.Create(tx, &user); err != nil {
				return fmt.Errorf("create twitch user: %w", err)
			}
		case err != nil:
			return fmt.Errorf("lookup twitch user: %w", err)
		default:
			// User existed, update any values
			user = existing
			values := db.Values{
				"name":             login,
				"display_name":     profile.DisplayName,
				"broadcaster_type": profile.BroadcasterType,
				"scopes":           db.JSON[[]string]{V: scopes},
				"access_token":     tok.AccessToken,
			}
			if tok.RefreshToken != "" {
				values["refresh_token"] = tok.RefreshToken
			}
			if err := model.Update(tx, &user, values); err != nil {
				return fmt.Errorf("update twitch user: %w", err)
			}
		}

		if err := model.Load(tx, &user, "owned_channel"); err != nil {
			return fmt.Errorf("load owned channel: %w", err)
		}

		if user.IsBroadcaster() {
			if user.OwnedChannel == nil {
				ownerID := user.ID
				channel := models.Channel{
					OwnerUserID: &ownerID,
					Enabled:     false,
					AutoSync:    false,
					SyncOption:  models.SyncOptionWeekly,
					ListDirty:   true,
					TokenValid:  true,
				}
				if err := model.Create(tx, &channel); err != nil {
					return fmt.Errorf("create owned channel: %w", err)
				}
				user.OwnedChannel = &channel
			} else if err := model.Update(tx, user.OwnedChannel, db.Values{
				"token_valid":     true,
				"last_sync_error": nil,
			}); err != nil {
				return fmt.Errorf("restore channel token health: %w", err)
			}

			if err := ensureOwnerMembership(tx, user.OwnedChannel.ID, user.ID); err != nil {
				return err
			}
		} else if user.OwnedChannel != nil {
			if err := model.Delete(tx, user.OwnedChannel); err != nil {
				return fmt.Errorf("delete channel for non-broadcaster: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// DeleteAccount captures the user's access token before deleting the account
// (fixing v1 bug #8) and marks all channels referencing the user's entries dirty.
func DeleteAccount(ctx context.Context, user *models.TwitchUser) (string, error) {
	var accessToken string
	if user.AccessToken != nil {
		accessToken = user.AccessToken.Value
	}

	err := db.Transaction(ctx, func(tx context.Context) error {
		affectedChannels := db.Table("list_entries").
			Select("channel_id").
			WhereEq("user_id", user.ID)

		if _, err := db.Table("channels").
			WhereIn("id", affectedChannels).
			Update(tx, db.Values{"list_dirty": true}); err != nil {
			return fmt.Errorf("mark affected channels dirty: %w", err)
		}

		if err := model.Delete(tx, user); err != nil {
			return fmt.Errorf("delete twitch user: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

// MarkChannelsDirtyBySteamUser marks any channel containing a list entry linked to steamUserID.
func MarkChannelsDirtyBySteamUser(ctx context.Context, steamUserID int64) error {
	affectedChannels := db.Table("list_entries").
		Select("channel_id").
		WhereEq("steam_id", steamUserID)

	_, err := db.Table("channels").
		WhereIn("id", affectedChannels).
		Update(ctx, db.Values{"list_dirty": true})

	return err
}

// MarkOwnedChannelDirty marks the channel owned by the provided user id as dirty
func MarkOwnedChannelDirty(ctx context.Context, ownerUserID int64) error {
	_, err := db.Table("channels").
		WhereEq("owner_user_id", ownerUserID).
		Update(ctx, db.Values{"list_dirty": true})

	return err
}

func ensureOwnerMembership(ctx context.Context, channelID, userID int64) error {
	member, err := model.Query[models.ChannelMember]().
		WhereEq("channel_id", channelID).
		WhereEq("user_id", userID).
		First(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return model.Create(ctx, &models.ChannelMember{
			ChannelID: channelID,
			UserID:    userID,
			Role:      models.ChannelRoleOwner,
		})
	}
	if err != nil {
		return fmt.Errorf("lookup owner membership: %w", err)
	}
	if member.Role != models.ChannelRoleOwner {
		return model.Update(ctx, &member, db.Values{"role": models.ChannelRoleOwner})
	}
	return nil
}
