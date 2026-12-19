package models

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type SyncOption string

const (
	SyncOptionDaily       SyncOption = "daily"
	SyncOptionTwiceWeekly SyncOption = "twice_weekly"
	SyncOptionWeekly      SyncOption = "weekly"
)

func (s SyncOption) IsValid() bool {
	switch s {
	case SyncOptionDaily, SyncOptionTwiceWeekly, SyncOptionWeekly:
		return true
	default:
		return false
	}
}

func ParseLegacySyncOption(raw string) SyncOption {
	switch strings.TrimSpace(raw) {
	case "1day", string(SyncOptionDaily):
		return SyncOptionDaily
	case "2day", string(SyncOptionTwiceWeekly):
		return SyncOptionTwiceWeekly
	default:
		return SyncOptionWeekly
	}
}

type SubTier string

const (
	SubTier1 SubTier = "1000"
	SubTier2 SubTier = "2000"
	SubTier3 SubTier = "3000"
)

func (t SubTier) IsValid() bool {
	switch t {
	case SubTier1, SubTier2, SubTier3:
		return true
	default:
		return false
	}
}

func NormalizeSubTier(raw string) (SubTier, bool) {
	switch strings.TrimSpace(raw) {
	case "Prime", "prime", string(SubTier1):
		return SubTier1, true
	case string(SubTier2):
		return SubTier2, true
	case string(SubTier3):
		return SubTier3, true
	default:
		return "", false
	}
}

var DefaultValidPlans = []SubTier{SubTier1, SubTier2, SubTier3}

type Channel struct {
	model.Model

	ID               int64               `json:"id"`
	OwnerUserID      *int64              `json:"owner_user_id"`
	LegacyHashid     *string             `json:"legacy_hashid"`
	Enabled          bool                `json:"enabled"`
	ValidPlans       *db.JSON[[]SubTier] `json:"valid_plans"`
	AutoSync         bool                `json:"auto_sync"`
	SyncOption       SyncOption          `json:"sync_option" db:",default"`
	GracePeriodHours int                 `json:"grace_period_hours"`
	ListDirty        bool                `json:"list_dirty"`
	Requests         int64               `json:"requests"`
	TokenValid       bool                `json:"token_valid"`
	LastSyncedAt     *time.Time          `json:"last_synced_at"`
	LastSyncError    *string             `json:"last_sync_error"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`

	Owner     *TwitchUser     `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_user_id"`
	Members   []ChannelMember `json:"members,omitzero" model:"has_many"`
	Entries   []ListEntry     `json:"entries,omitzero" model:"has_many"`
	Stats     []RequestStat   `json:"stats,omitzero" model:"has_many"`
	AuditLogs []AuditLog      `json:"audit_logs,omitzero" model:"has_many"`
	SyncRuns  []SyncRun       `json:"sync_runs,omitzero" model:"has_many"`
}

func (c Channel) AllowedPlans() []SubTier {
	if c.ValidPlans == nil || len(c.ValidPlans.V) == 0 {
		return slices.Clone(DefaultValidPlans)
	}

	return slices.Clone(c.ValidPlans.V)
}

func (c Channel) AllowsPlan(tier string) bool {
	normalized, ok := NormalizeSubTier(tier)
	if !ok {
		return false
	}

	return slices.Contains(c.AllowedPlans(), normalized)
}
