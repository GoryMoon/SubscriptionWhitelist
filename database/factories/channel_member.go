package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var ChannelMember = factory.New(func(_ *factory.Faker) models.ChannelMember {
	return models.ChannelMember{
		Role: models.ChannelRoleModerator,
	}
}).For(Channel).For(TwitchUser, "user")
