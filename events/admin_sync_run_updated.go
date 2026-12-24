package events

import (
	"time"

	"go.laravel.com/broadcast"
)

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
