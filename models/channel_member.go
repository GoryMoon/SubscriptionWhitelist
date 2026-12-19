package models

import (
	"time"

	"go.laravel.com/model"
)

type ChannelRole string

const (
	ChannelRoleOwner     ChannelRole = "owner"
	ChannelRoleManager   ChannelRole = "manager"
	ChannelRoleModerator ChannelRole = "moderator"
)

type ChannelMember struct {
	model.Model

	ID        int64       `json:"id"`
	ChannelID int64       `json:"channel_id"`
	UserID    int64       `json:"user_id"`
	Role      ChannelRole `json:"role"`
	InvitedBy *int64      `json:"invited_by"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`

	Channel *Channel    `json:"channel,omitzero" model:"belongs_to"`
	User    *TwitchUser `json:"user,omitzero" model:"belongs_to,foreign_key=user_id"`
	Inviter *TwitchUser `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}
