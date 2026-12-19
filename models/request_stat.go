package models

import (
	"time"

	"go.laravel.com/model"
)

type RequestStat struct {
	model.Model

	ID        int64     `json:"id"`
	ChannelID int64     `json:"channel_id"`
	Endpoint  *string   `json:"endpoint"`
	CacheHit  bool      `json:"cache_hit"`
	Agent     *string   `json:"agent"`
	IP        *string   `json:"ip"`
	CreatedAt time.Time `json:"created_at"`

	Channel *Channel `json:"channel,omitzero" model:"belongs_to"`
}
