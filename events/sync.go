package events

import (
	"time"

	"go.laravel.com/broadcast"
)

const broadcastQueue = "broadcasts"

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
	return []broadcast.Channel{broadcast.Private("channel." + e.ChannelSqid)}
}

func (SubSyncDone) BroadcastAs() string {
	return "SubSyncDone"
}

func (SubSyncDone) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}

// MCSyncDone is broadcast on private-channel.{channel_sqid} via the broadcasts
// queue after a bulk Minecraft name or UUID sync updates entries for a channel.
type MCSyncDone struct {
	ChannelSqid    string    `json:"channel_sqid"`
	ItemsProcessed int       `json:"items_processed"`
	ItemsChanged   int       `json:"items_changed"`
	FinishedAt     time.Time `json:"finished_at"`
}

func (e MCSyncDone) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("channel." + e.ChannelSqid)}
}

func (MCSyncDone) BroadcastAs() string {
	return "MCSyncDone"
}

func (MCSyncDone) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}

// MCUserSyncDone is broadcast on private-users.{user_sqid} via the broadcasts
// queue when a subscriber's single Minecraft profile lookup finishes.
// Username is empty when Mojang returned not found.
type MCUserSyncDone struct {
	UserSqid    string `json:"user_sqid"`
	EntrySqid   string `json:"entry_sqid"`
	ChannelSqid string `json:"channel_sqid"`
	Username    string `json:"username"`
	UUID        string `json:"uuid,omitempty"`
	Verified    bool   `json:"verified"`
}

func (e MCUserSyncDone) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("users." + e.UserSqid)}
}

func (MCUserSyncDone) BroadcastAs() string {
	return "MCUserSyncDone"
}

func (MCUserSyncDone) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}

// AdminSyncRunUpdated is broadcast on private-admin.ops via the broadcasts
// queue whenever a tracked sync_runs row starts or finishes so the admin jobs
// monitor can refresh live.
type AdminSyncRunUpdated struct {
	SyncRunID      int64      `json:"sync_run_id"`
	JobType        string     `json:"job_type"`
	ChannelSqid    string     `json:"channel_sqid,omitempty"`
	Status         string     `json:"status"`
	ItemsProcessed int        `json:"items_processed"`
	ItemsChanged   int        `json:"items_changed"`
	Error          string     `json:"error,omitempty"`
	StartedAt      time.Time  `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
}

func (AdminSyncRunUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("admin.ops")}
}

func (AdminSyncRunUpdated) BroadcastAs() string {
	return "AdminSyncRunUpdated"
}

func (AdminSyncRunUpdated) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}
