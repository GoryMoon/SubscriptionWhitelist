package events

import (
	"time"

	"go.laravel.com/broadcast"
)

// SubSyncDone is broadcast on private-channel.{channel_sqid} via the broadcasts
// queue when a channel's Twitch subscription sync completes or fails.
type SubSyncDone struct {
	ChannelSqid    string    `json:"channel_sqid"`
	Status         string    `json:"status"`
	ItemsProcessed int       `json:"items_processed"`
	ItemsChanged   int       `json:"items_changed"`
	TokenValid     bool      `json:"token_valid"`
	Error          string    `json:"error,omitempty"`
	FinishedAt     time.Time `json:"finished_at"`
}

func (e SubSyncDone) BroadcastOn() []broadcast.Channel {
	if e.ChannelSqid == "" {
		return nil
	}
	return []broadcast.Channel{broadcast.Private("channel." + e.ChannelSqid)}
}

func (SubSyncDone) BroadcastAs() string {
	return "SubSyncDone"
}

func (SubSyncDone) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}
