package events

import (
	"time"

	"go.laravel.com/broadcast"
)

// MCSyncDone is broadcast on private-channel.{channel_sqid} via the broadcasts
// queue after a bulk Minecraft name or UUID sync updates entries for a channel.
type MCSyncDone struct {
	ChannelSqid    string    `json:"channel_sqid"`
	ItemsProcessed int       `json:"items_processed"`
	ItemsChanged   int       `json:"items_changed"`
	FinishedAt     time.Time `json:"finished_at"`
}

func (e MCSyncDone) BroadcastOn() []broadcast.Channel {
	if e.ChannelSqid == "" {
		return nil
	}
	return []broadcast.Channel{broadcast.Private("channel." + e.ChannelSqid)}
}

func (MCSyncDone) BroadcastAs() string {
	return "MCSyncDone"
}

func (MCSyncDone) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}
