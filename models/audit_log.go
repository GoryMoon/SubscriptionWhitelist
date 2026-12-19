package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type AuditCategory string

const (
	AuditCategorySettings AuditCategory = "settings"
	AuditCategoryEntries  AuditCategory = "entries"
	AuditCategorySync     AuditCategory = "sync"
	AuditCategoryImports  AuditCategory = "imports"
	AuditCategoryMembers  AuditCategory = "members"
)

type AuditLog struct {
	model.Model

	ID          int64                   `json:"id"`
	ChannelID   int64                   `json:"channel_id"`
	ActorUserID *int64                  `json:"actor_user_id"`
	Category    AuditCategory           `json:"category"`
	Action      string                  `json:"action"`
	Target      *string                 `json:"target"`
	Metadata    db.JSON[map[string]any] `json:"metadata" db:",default"`
	CreatedAt   time.Time               `json:"created_at"`

	Channel *Channel    `json:"channel,omitzero" model:"belongs_to"`
	Actor   *TwitchUser `json:"actor,omitzero" model:"belongs_to,foreign_key=actor_user_id"`
}
