package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var SteamUser = factory.New(func(fake *factory.Faker) models.SteamUser {
	steamID := fmt.Sprintf("7656119%010d", fake.Unique().Number(1, 999999999))

	return models.SteamUser{
		SteamID:    steamID,
		Name:       fmt.Sprintf("steam_%d", fake.Unique().Number(1, 9999999)),
		ProfileURL: "https://steamcommunity.com/profiles/" + steamID + "/",
	}
}).For(TwitchUser, "user")
