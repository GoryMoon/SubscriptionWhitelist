package models

import (
	"time"

	"go.laravel.com/model"
)

type SyncStatus string

const (
	SyncStatusRunning   SyncStatus = "running"
	SyncStatusSucceeded SyncStatus = "succeeded"
	SyncStatusFailed    SyncStatus = "failed"
)

type SyncRun struct {
	model.Model

	ID             int64      `json:"id"`
	JobType        string     `json:"job_type"`
	ChannelID      *int64     `json:"channel_id"`
	Status         SyncStatus `json:"status"`
	ItemsProcessed int        `json:"items_processed"`
	ItemsChanged   int        `json:"items_changed"`
	Error          *string    `json:"error"`
	StartedAt      time.Time  `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`

	Channel *Channel `json:"channel,omitzero" model:"belongs_to"`
}
