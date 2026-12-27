package dashboard

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Load(r, user, "steam", "patreon", "owned_channel"); err != nil {
		return web.Fail(err)
	}

	sub, err := loadSubscriberSummary(r, user)
	if err != nil {
		return web.Fail(err)
	}

	managedCount, err := model.Query[models.ChannelMember]().
		WhereEq("user_id", user.ID).
		Where("role", "<>", models.ChannelRoleOwner).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	var bc *broadcasterSummary
	if user.OwnedChannel != nil || managedCount > 0 {
		bc, err = loadBroadcasterSummary(r, user, managedCount)
		if err != nil {
			return web.Fail(err)
		}
	}

	var adm *adminSummary
	if user.IsAdmin() {
		adm, err = loadAdminSummary(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"isBroadcaster":      user.IsBroadcaster(),
		"isAdmin":            user.IsAdmin(),
		"subscriberSummary":  sub,
		"broadcasterSummary": bc,
		"adminSummary":       adm,
	})
}

type subscriberSummary struct {
	EntryCount      int  `json:"entryCount"`
	ValidEntryCount int  `json:"validEntryCount"`
	SteamLinked     bool `json:"steamLinked"`
}

type broadcasterSummary struct {
	ChannelSqid         *string            `json:"channelSqid"`
	Enabled             bool               `json:"enabled"`
	EntryCount          int                `json:"entryCount"`
	ValidEntryCount     int                `json:"validEntryCount"`
	Requests            int64              `json:"requests"`
	LastSyncedAt        *time.Time         `json:"lastSyncedAt"`
	TokenValid          bool               `json:"tokenValid"`
	AutoSync            bool               `json:"autoSync"`
	SyncOption          *models.SyncOption `json:"syncOption"`
	ManagedChannelCount int                `json:"managedChannelCount"`
}

type adminSummary struct {
	TotalChannels   int `json:"totalChannels"`
	EnabledChannels int `json:"enabledChannels"`
	TotalUsers      int `json:"totalUsers"`
	TotalEntries    int `json:"totalEntries"`
}

func loadSubscriberSummary(r *web.Request, user *models.TwitchUser) (subscriberSummary, error) {
	total, err := model.Query[models.ListEntry]().
		WhereEq("user_id", user.ID).
		Count(r)
	if err != nil {
		return subscriberSummary{}, err
	}

	valid, err := model.Query[models.ListEntry]().
		WhereEq("user_id", user.ID).
		WhereEq("valid", true).
		Count(r)
	if err != nil {
		return subscriberSummary{}, err
	}

	return subscriberSummary{
		EntryCount:      total,
		ValidEntryCount: valid,
		SteamLinked:     user.Steam != nil,
	}, nil
}

func loadBroadcasterSummary(r *web.Request, user *models.TwitchUser, managedCount int) (*broadcasterSummary, error) {
	summary := &broadcasterSummary{
		ManagedChannelCount: managedCount,
		TokenValid:          true,
	}

	ch := user.OwnedChannel
	if ch == nil {
		return summary, nil
	}

	chSqid, err := services.From(r).IDs.EncodeChannel(ch.ID)
	if err != nil {
		return nil, err
	}

	total, err := model.Query[models.ListEntry]().
		WhereEq("channel_id", ch.ID).
		Count(r)
	if err != nil {
		return nil, err
	}

	valid, err := model.Query[models.ListEntry]().
		WhereEq("channel_id", ch.ID).
		WhereEq("valid", true).
		Count(r)
	if err != nil {
		return nil, err
	}

	syncOpt := ch.SyncOption
	summary.ChannelSqid = &chSqid
	summary.Enabled = ch.Enabled
	summary.EntryCount = total
	summary.ValidEntryCount = valid
	summary.Requests = ch.Requests
	summary.LastSyncedAt = ch.LastSyncedAt
	summary.TokenValid = ch.TokenValid
	summary.AutoSync = ch.AutoSync
	summary.SyncOption = &syncOpt

	return summary, nil
}

func loadAdminSummary(r *web.Request) (*adminSummary, error) {
	totalChannels, err := model.Query[models.Channel]().Count(r)
	if err != nil {
		return nil, err
	}

	enabledChannels, err := model.Query[models.Channel]().WhereEq("enabled", true).Count(r)
	if err != nil {
		return nil, err
	}

	totalUsers, err := model.Query[models.TwitchUser]().Count(r)
	if err != nil {
		return nil, err
	}

	totalEntries, err := model.Query[models.ListEntry]().Count(r)
	if err != nil {
		return nil, err
	}

	return &adminSummary{
		TotalChannels:   totalChannels,
		EnabledChannels: enabledChannels,
		TotalUsers:      totalUsers,
		TotalEntries:    totalEntries,
	}, nil
}
