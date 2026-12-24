package events

import (
	"go.laravel.com/broadcast"
)

// MCUserSyncDone is broadcast via the broadcasts queue when a single list
// entry's Minecraft profile lookup finishes. Subscriber entries broadcast to
// both private-users.{user_sqid} and private-channel.{channel_sqid}; custom
// entries (empty UserSqid) broadcast only to private-channel.{channel_sqid}.
// Username is empty when Mojang returned not found.
type MCUserSyncDone struct {
	UserSqid    string `json:"user_sqid,omitempty"`
	EntrySqid   string `json:"entry_sqid"`
	ChannelSqid string `json:"channel_sqid"`
	Username    string `json:"username"`
	UUID        string `json:"uuid,omitempty"`
	Verified    bool   `json:"verified"`
}

func (e MCUserSyncDone) BroadcastOn() []broadcast.Channel {
	var channels []broadcast.Channel
	if e.UserSqid != "" {
		channels = append(channels, broadcast.Private("users."+e.UserSqid))
	}
	if e.ChannelSqid != "" {
		channels = append(channels, broadcast.Private("channel."+e.ChannelSqid))
	}
	return channels
}

func (MCUserSyncDone) BroadcastAs() string {
	return "MCUserSyncDone"
}

func (MCUserSyncDone) BroadcastQueue() (connection, queue string) {
	return "", broadcastQueue
}
