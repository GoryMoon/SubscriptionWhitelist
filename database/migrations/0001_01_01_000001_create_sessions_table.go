package migrations

import (
	"context"

	"go.laravel.com/session"
)

func createSessionsTable(ctx context.Context) error {
	return session.CreateTable(ctx)
}
