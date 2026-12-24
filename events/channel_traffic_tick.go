package events

import (
	"time"

	"go.laravel.com/broadcast"
)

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
	if e.ChannelSqid == "" {
		return nil
	}
	return []broadcast.Channel{broadcast.Private("channel." + e.ChannelSqid)}
}

func (ChannelTrafficTick) BroadcastAs() string {
	return "ChannelTrafficTick"
}

func (ChannelTrafficTick) BroadcastNow() bool {
	return true
}
