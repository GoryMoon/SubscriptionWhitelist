package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var MinecraftUser = factory.New(func(fake *factory.Faker) models.MinecraftUser {
	n := fake.Unique().Number(1, 999999999)
	uuid := fmt.Sprintf("00000000-0000-0000-0000-%012x", n)

	return models.MinecraftUser{
		UUID:     uuid,
		Username: fmt.Sprintf("mcplayer_%d", n),
	}
})
