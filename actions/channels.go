package actions

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const (
	publicChannelIDCacheTTL = 5 * time.Minute
	publicChannelIDMissTTL  = 30 * time.Second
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

// ResolvePublicChannelID resolves a public channel Sqid or legacy Hashid to its
// numeric ID, caching positive lookups for 5 minutes and misses for 30 seconds
// to avoid DB hits during 429 floods.
func ResolvePublicChannelID(ctx context.Context, publicID string) (int64, error) {
	if publicID == "" {
		return 0, sql.ErrNoRows
	}

	key := "channel:pubid:" + publicID
	if id, ok, err := cache.Get[int64](ctx, key); err == nil && ok {
		if id <= 0 {
			return 0, sql.ErrNoRows
		}
		return id, nil
	}

	ch, err := FindChannelByPublicID(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		_ = cache.Put(ctx, key, int64(0), publicChannelIDMissTTL)
		return 0, err
	}
	if err != nil {
		return 0, err
	}

	_ = cache.Put(ctx, key, ch.ID, publicChannelIDCacheTTL)
	return ch.ID, nil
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
