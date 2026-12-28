package models

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type GlobalRole string

const (
	GlobalRoleUser  GlobalRole = "user"
	GlobalRoleAdmin GlobalRole = "admin"
)

type TwitchUser struct {
	model.Model

	ID              int64                    `json:"id"`
	UID             string                   `json:"uid"`
	Name            string                   `json:"name" search:"text,sortable"`
	DisplayName     string                   `json:"display_name" search:"text,sortable"`
	AvatarURL       *string                  `json:"avatar_url"`
	BroadcasterType string                   `json:"broadcaster_type" search:"filterable"`
	Role            GlobalRole               `json:"role" db:",default" search:"filterable"`
	Scopes          db.JSON[[]string]        `json:"scopes" db:",default"`
	AccessToken     *crypt.Encrypted[string] `json:"-"`
	RefreshToken    *crypt.Encrypted[string] `json:"-"`
	RememberToken   *string                  `json:"-"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`

	OwnedChannel *Channel        `json:"owned_channel,omitzero" model:"has_one,foreign_key=owner_user_id"`
	Memberships  []ChannelMember `json:"memberships,omitzero" model:"has_many,foreign_key=user_id"`
	Steam        *SteamUser      `json:"steam,omitzero" model:"has_one,foreign_key=user_id"`
	Patreon      *PatreonUser    `json:"patreon,omitzero" model:"has_one,foreign_key=user_id"`
	Entries      []ListEntry     `json:"entries,omitzero" model:"has_many,foreign_key=user_id"`
}

var _ auth.Authenticatable = TwitchUser{}

func (TwitchUser) TableName() string {
	return "twitch_users"
}

func (u TwitchUser) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (TwitchUser) AuthPassword() string {
	return ""
}

func (u TwitchUser) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u TwitchUser) IsAdmin() bool {
	return u.Role == GlobalRoleAdmin
}

func (u TwitchUser) IsBroadcaster() bool {
	return u.BroadcasterType != "" || u.IsAdmin()
}

func (u TwitchUser) HasScope(scope string) bool {
	return slices.Contains(u.Scopes.V, scope)
}

func CurrentUser(ctx context.Context) *TwitchUser {
	return auth.User[TwitchUser](ctx)
}
