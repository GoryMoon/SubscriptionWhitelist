package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Channel = factory.New(func(_ *factory.Faker) models.Channel {
	return models.Channel{
		Enabled:    false,
		AutoSync:   false,
		SyncOption: models.SyncOptionWeekly,
		ListDirty:  true,
		TokenValid: true,
	}
}).For(TwitchUser, "owner")

func EnabledChannel(_ *factory.Faker, ch *models.Channel) {
	ch.Enabled = true
}

func AutoSyncChannel(_ *factory.Faker, ch *models.Channel) {
	ch.Enabled = true
	ch.AutoSync = true
	ch.SyncOption = models.SyncOptionDaily
}
