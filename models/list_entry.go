package models

import (
	"time"

	"go.laravel.com/model"
)

type ListEntry struct {
	model.Model

	ID            int64      `json:"id"`
	ChannelID     int64      `json:"channel_id"`
	UserID        *int64     `json:"user_id"`
	MinecraftID   *int64     `json:"minecraft_id"`
	SteamID       *int64     `json:"steam_id"`
	Username      string     `json:"username"`
	Valid         bool       `json:"valid"`
	InvalidatedAt *time.Time `json:"invalidated_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Channel   *Channel       `json:"channel,omitzero" model:"belongs_to"`
	User      *TwitchUser    `json:"user,omitzero" model:"belongs_to,foreign_key=user_id"`
	Minecraft *MinecraftUser `json:"minecraft,omitzero" model:"belongs_to,foreign_key=minecraft_id"`
	Steam     *SteamUser     `json:"steam,omitzero" model:"belongs_to,foreign_key=steam_id"`
}

func (e ListEntry) IsSubscriber() bool {
	return e.UserID != nil
}

func (e ListEntry) IsCustom() bool {
	return e.UserID == nil
}

func (e ListEntry) IsEffectivelyValid(now time.Time, gracePeriodHours int) bool {
	if e.Valid {
		return true
	}

	if gracePeriodHours <= 0 || e.InvalidatedAt == nil {
		return false
	}

	return now.Before(e.InvalidatedAt.Add(time.Duration(gracePeriodHours) * time.Hour))
}
