package actions

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/services"
)

func FindChannelByPublicID(ctx context.Context, publicID string) (*models.Channel, error) {
	if publicID == "" {
		return nil, sql.ErrNoRows
	}

	if id, ok := services.From(ctx).IDs.DecodeChannel(publicID); ok {
		ch, err := model.Find[models.Channel](ctx, id)
		if err == nil {
			return &ch, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	ch, err := model.Query[models.Channel]().WhereEq("legacy_hashid", publicID).First(ctx)
	if err != nil {
		return nil, err
	}

	return &ch, nil
}

// ResolveChannelIdentifier finds a channel by Sqid, legacy Hashid, numeric ID,
// or its owner's Twitch login name / UID.
func ResolveChannelIdentifier(ctx context.Context, identifier string) (*models.Channel, error) {
	target := strings.TrimSpace(identifier)
	if target == "" {
		return nil, sql.ErrNoRows
	}

	if ch, err := FindChannelByPublicID(ctx, target); err == nil {
		return ch, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	if id, err := strconv.ParseInt(target, 10, 64); err == nil && id > 0 {
		if ch, err := model.Find[models.Channel](ctx, id); err == nil {
			return &ch, nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	user, err := model.Query[models.TwitchUser]().
		WhereEq("name", strings.ToLower(target)).
		OrWhereEq("uid", target).
		First(ctx)
	if err != nil {
		return nil, err
	}

	ch, err := model.Query[models.Channel]().
		WhereEq("owner_user_id", user.ID).
		First(ctx)
	if err != nil {
		return nil, err
	}

	return &ch, nil
}
