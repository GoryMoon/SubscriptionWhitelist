package events

import (
	"time"

	"go.laravel.com/broadcast"
)

// TrafficSample summarizes a single public list request (200 or 429) for the
// pauseable live feed on private-admin.ops.
type TrafficSample struct {
	Timestamp     time.Time `json:"timestamp"`
	ChannelSqid   string    `json:"channel_sqid"`
	Endpoint      string    `json:"endpoint"`
	EndpointGroup string    `json:"endpoint_group"`
	CacheHit      bool      `json:"cache_hit"`
	RateLimited   bool      `json:"rate_limited"`
	UserAgent     string    `json:"user_agent"`
	Status        int       `json:"status"`
}

// ChannelTrafficTick delivers a channel's aggregated hit, cache-hit, and 429
// counts over a coalesced flush window to private-channel.{channel_sqid}.
// It uses BroadcastNow because FlushTrafficTicks already runs on a worker.
type ChannelTrafficTick struct {
	ChannelSqid string         `json:"channel_sqid"`
	BucketAt    time.Time      `json:"bucket_at"`
	Hits        int            `json:"hits"`
	CacheHits   int            `json:"cache_hits"`
	RateLimited int            `json:"rate_limited"`
	Endpoints   map[string]int `json:"endpoints"`
}

func (e ChannelTrafficTick) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("channel." + e.ChannelSqid)}
}

func (ChannelTrafficTick) BroadcastAs() string {
	return "ChannelTrafficTick"
}

func (ChannelTrafficTick) BroadcastNow() bool {
	return true
}

// AdminTrafficTick delivers global aggregated traffic counts and a capped
// sample of recent requests to private-admin.ops. It uses BroadcastNow because
// FlushTrafficTicks already runs on a worker.
type AdminTrafficTick struct {
	BucketAt    time.Time       `json:"bucket_at"`
	Hits        int             `json:"hits"`
	CacheHits   int             `json:"cache_hits"`
	RateLimited int             `json:"rate_limited"`
	Recent      []TrafficSample `json:"recent"`
}

func (AdminTrafficTick) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("admin.ops")}
}

func (AdminTrafficTick) BroadcastAs() string {
	return "AdminTrafficTick"
}

func (AdminTrafficTick) BroadcastNow() bool {
	return true
}
