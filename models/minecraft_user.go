package models

import (
	"time"

	"go.laravel.com/model"
)

type MinecraftUser struct {
	model.Model

	ID        int64     `json:"id"`
	UUID      string    `json:"uuid"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Entries []ListEntry `json:"entries,omitzero" model:"has_many,foreign_key=minecraft_id"`
}

func (MinecraftUser) TableName() string {
	return "minecraft_users"
}
