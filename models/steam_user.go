package models

import (
	"time"

	"go.laravel.com/model"
)

type SteamUser struct {
	model.Model

	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	SteamID    string    `json:"steam_id"`
	Name       string    `json:"name"`
	ProfileURL string    `json:"profile_url"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	User *TwitchUser `json:"user,omitzero" model:"belongs_to,foreign_key=user_id"`
}

func (SteamUser) TableName() string {
	return "steam_users"
}
