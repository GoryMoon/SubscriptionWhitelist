package policies

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

func ChannelRoleFor(ctx context.Context, user *models.TwitchUser, channel *models.Channel) (models.ChannelRole, bool, error) {
	if user == nil || channel == nil {
		return "", false, nil
	}

	if channel.OwnerUserID != nil && *channel.OwnerUserID == user.ID {
		return models.ChannelRoleOwner, true, nil
	}

	member, err := model.Query[models.ChannelMember]().
		WhereEq("channel_id", channel.ID).
		WhereEq("user_id", user.ID).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	return member.Role, true, nil
}

func ViewChannel(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner, models.ChannelRoleManager, models.ChannelRoleModerator)
}

func ViewChannelLinks(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner, models.ChannelRoleManager, models.ChannelRoleModerator)
}

func TriggerChannelSync(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner, models.ChannelRoleManager, models.ChannelRoleModerator)
}

func ManageChannelEntries(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner, models.ChannelRoleManager, models.ChannelRoleModerator)
}

func UpdateChannelSettings(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner, models.ChannelRoleManager)
}

func ManageChannelIntegrations(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner)
}

func ManageChannelMembers(channel *models.Channel) auth.Ability[models.TwitchUser] {
	return requireChannelRoles(channel, models.ChannelRoleOwner)
}

func orAdmin(ability auth.Ability[models.TwitchUser]) auth.Ability[models.TwitchUser] {
	return func(ctx context.Context, user *models.TwitchUser) error {
		if user.IsAdmin() {
			return nil
		}

		return ability(ctx, user)
	}
}

func requireChannelRoles(channel *models.Channel, allowed ...models.ChannelRole) auth.Ability[models.TwitchUser] {
	return orAdmin(func(ctx context.Context, user *models.TwitchUser) error {
		role, ok, err := ChannelRoleFor(ctx, user, channel)
		if err != nil {
			return err
		}

		return auth.Allow(ok && slices.Contains(allowed, role))
	})
}
