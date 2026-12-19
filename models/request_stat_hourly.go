package models

import (
	"time"

	"go.laravel.com/model"
)

type RequestStatHourly struct {
	model.Model

	ID            int64     `json:"id"`
	ChannelID     int64     `json:"channel_id"`
	BucketHour    time.Time `json:"bucket_hour"`
	EndpointGroup string    `json:"endpoint_group"`
	Hits          int64     `json:"hits"`
	CacheHits     int64     `json:"cache_hits"`
	RateLimited   int64     `json:"rate_limited"`

	Channel *Channel `json:"channel,omitzero" model:"belongs_to"`
}

func (RequestStatHourly) TableName() string {
	return "request_stats_hourly"
}
