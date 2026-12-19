package actions

import (
	"context"
	"database/sql"
	"errors"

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
