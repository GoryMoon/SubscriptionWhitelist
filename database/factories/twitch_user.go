package factories

import (
	"fmt"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var TwitchUser = factory.New(func(fake *factory.Faker) models.TwitchUser {
	login := fmt.Sprintf("user_%d", fake.Unique().Number(1000, 9999999))
	access := crypt.NewEncrypted("twitch-access-" + login)
	refresh := crypt.NewEncrypted("twitch-refresh-" + login)

	return models.TwitchUser{
		UID:          fmt.Sprintf("%d", fake.Unique().Number(100000, 999999999)),
		Name:         login,
		DisplayName:  login,
		Role:         models.GlobalRoleUser,
		Scopes:       db.NewJSON([]string{"channel:read:subscriptions", "user:read:subscriptions"}),
		AccessToken:  &access,
		RefreshToken: &refresh,
	}
})

func Admin(_ *factory.Faker, user *models.TwitchUser) {
	user.Role = models.GlobalRoleAdmin
}

func Affiliate(_ *factory.Faker, user *models.TwitchUser) {
	user.BroadcasterType = "affiliate"
}

func Partner(_ *factory.Faker, user *models.TwitchUser) {
	user.BroadcasterType = "partner"
}
