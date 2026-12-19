package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var ListEntry = factory.New(func(fake *factory.Faker) models.ListEntry {
	return models.ListEntry{
		Username: fmt.Sprintf("player_%d", fake.Unique().Number(1, 99999999)),
		Valid:    true,
	}
}).For(Channel).For(TwitchUser, "user")

func CustomEntry(_ *factory.Faker, entry *models.ListEntry) {
	entry.UserID = nil
	entry.User = nil
}

func InvalidEntry(fake *factory.Faker, entry *models.ListEntry) {
	now := fake.Now()
	entry.Valid = false
	entry.InvalidatedAt = &now
}
