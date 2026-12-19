package factories

import (
	"fmt"
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var MinecraftUser = factory.New(func(fake *factory.Faker) models.MinecraftUser {
	n := fake.Unique().Number(1, 999999999)
	uuid := strings.Repeat("0", 32-len(fmt.Sprintf("%x", n))) + fmt.Sprintf("%x", n)

	return models.MinecraftUser{
		UUID:     uuid,
		Username: fmt.Sprintf("mcplayer_%d", n),
	}
})
