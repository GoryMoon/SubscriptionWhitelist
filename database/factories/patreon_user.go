package factories

import (
	"fmt"

	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var PatreonUser = factory.New(func(fake *factory.Faker) models.PatreonUser {
	patreonID := fmt.Sprintf("%d", fake.Unique().Number(1000, 99999999))
	access := crypt.NewEncrypted("patreon-access-" + patreonID)
	refresh := crypt.NewEncrypted("patreon-refresh-" + patreonID)

	return models.PatreonUser{
		PatreonID:    patreonID,
		TokenValid:   true,
		AccessToken:  &access,
		RefreshToken: &refresh,
	}
}).For(TwitchUser, "user")
