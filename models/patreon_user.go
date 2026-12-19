package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
)

type PatreonUser struct {
	model.Model

	ID           int64                    `json:"id"`
	UserID       int64                    `json:"user_id"`
	PatreonID    string                   `json:"patreon_id"`
	Vanity       *string                  `json:"vanity"`
	URL          *string                  `json:"url"`
	CampaignID   *string                  `json:"campaign_id"`
	TokenValid   bool                     `json:"token_valid"`
	AccessToken  *crypt.Encrypted[string] `json:"-"`
	RefreshToken *crypt.Encrypted[string] `json:"-"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`

	User *TwitchUser `json:"user,omitzero" model:"belongs_to,foreign_key=user_id"`
}

func (PatreonUser) TableName() string {
	return "patreon_users"
}
