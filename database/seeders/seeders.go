package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	owner, err := factories.TwitchUser.State(factories.Partner).Create(ctx, func(user *models.TwitchUser) {
		user.Name = "sublist_demo"
		user.DisplayName = "SublistDemo"
	})
	if err != nil {
		return err
	}

	ch, err := factories.Channel.For(owner, "owner").State(factories.EnabledChannel).Create(ctx)
	if err != nil {
		return err
	}

	_, err = factories.ChannelMember.For(ch).For(owner, "user").Create(ctx, func(m *models.ChannelMember) {
		m.Role = models.ChannelRoleOwner
	})

	return err
}
