package twitch

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nicklaw5/helix/v2"
	"go.laravel.com/model"

	"app/models"
	"app/support/sliceutil"
)

const (
	// MaxSubscriptionUserIDs is the maximum number of user_id filters accepted
	// by GET /helix/subscriptions per request.
	MaxSubscriptionUserIDs = 100
)

type UserSubscription struct {
	BroadcasterID   string `json:"broadcaster_id"`
	BroadcasterName string `json:"broadcaster_name"`
	Tier            string `json:"tier"`
	IsGift          bool   `json:"is_gift"`
}

type BroadcasterSubscription struct {
	BroadcasterID string `json:"broadcaster_id"`
	UserID        string `json:"user_id"`
	UserLogin     string `json:"user_login"`
	UserName      string `json:"user_name"`
	Tier          string `json:"tier"`
	IsGift        bool   `json:"is_gift"`
}

// CheckUserSubscription checks whether user is subscribed to broadcaster.
// Tokens are owned and refreshed strictly against user (fixes v1 bug #4).
func (c *Client) CheckUserSubscription(ctx context.Context, user, broadcaster *models.TwitchUser) (*UserSubscription, error) {
	if broadcaster == nil {
		return nil, ErrMissingChannelOwner
	}

	var sub *UserSubscription

	err := c.withTokenRefresh(ctx, user, func(hc *helix.Client) (int, error) {
		resp, err := hc.CheckUserSubscription(&helix.UserSubscriptionsParams{
			BroadcasterID: broadcaster.UID,
			UserID:        user.UID,
		})
		if err != nil {
			return 0, fmt.Errorf("twitch: check user subscription: %w", err)
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return resp.StatusCode, nil
		}
		if resp.StatusCode == http.StatusNotFound {
			return resp.StatusCode, nil
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return resp.StatusCode, fmt.Errorf("twitch: check user subscription returned HTTP %d: %s", resp.StatusCode, resp.ErrorMessage)
		}

		if len(resp.Data.UserSubscriptions) == 0 {
			return resp.StatusCode, nil
		}

		s := resp.Data.UserSubscriptions[0]
		sub = &UserSubscription{
			BroadcasterID:   s.BroadcasterID,
			BroadcasterName: s.BroadcasterName,
			Tier:            s.Tier,
			IsGift:          s.IsGift,
		}
		return resp.StatusCode, nil
	})
	if err != nil {
		return nil, err
	}

	return sub, nil
}

// IsUserSubscribed checks whether user is subscribed to channel (at an allowed tier)
// or is the channel owner.
func (c *Client) IsUserSubscribed(ctx context.Context, user *models.TwitchUser, channel *models.Channel) (bool, error) {
	if user == nil || channel == nil {
		return false, nil
	}

	// Is the user the channel owner then they are considered subscribed
	if user.ID != 0 && channel.OwnerUserID != nil && user.ID == *channel.OwnerUserID {
		return true, nil
	}

	broadcaster, err := channelOwner(ctx, channel)
	if err != nil {
		return false, err
	}

	sub, err := c.CheckUserSubscription(ctx, user, broadcaster)
	if err != nil || sub == nil {
		return false, err
	}

	return channel.AllowsPlan(sub.Tier), nil
}

// GetBroadcasterSubscriptions fetches subscriptions in chunks of MaxSubscriptionUserIDs (100)
// with single-retry broadcaster token refresh on 401. Twitch forbids pagination cursors when
// filtering by user_id, so each batch is a single request.
func (c *Client) GetBroadcasterSubscriptions(ctx context.Context, broadcaster *models.TwitchUser, userIDs []string) (map[string]BroadcasterSubscription, error) {
	deduped := sliceutil.UniqueStrings(userIDs)
	out := make(map[string]BroadcasterSubscription, len(deduped))
	if len(deduped) == 0 {
		return out, nil
	}

	for start := 0; start < len(deduped); start += MaxSubscriptionUserIDs {
		end := min(start+MaxSubscriptionUserIDs, len(deduped))
		batch := deduped[start:end]

		err := c.withTokenRefresh(ctx, broadcaster, func(hc *helix.Client) (int, error) {
			resp, err := hc.GetSubscriptions(&helix.SubscriptionsParams{
				BroadcasterID: broadcaster.UID,
				UserID:        batch,
				First:         MaxSubscriptionUserIDs,
			})
			if err != nil {
				return 0, fmt.Errorf("twitch: fetch broadcaster subscriptions: %w", err)
			}
			if resp.StatusCode == http.StatusUnauthorized {
				return resp.StatusCode, nil
			}
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return resp.StatusCode, fmt.Errorf("twitch: fetch broadcaster subscriptions returned HTTP %d: %s", resp.StatusCode, resp.ErrorMessage)
			}

			for _, s := range resp.Data.Subscriptions {
				out[s.UserID] = BroadcasterSubscription{
					BroadcasterID: s.BroadcasterID,
					UserID:        s.UserID,
					UserLogin:     s.UserLogin,
					UserName:      s.UserName,
					Tier:          s.Tier,
					IsGift:        s.IsGift,
				}
			}
			return resp.StatusCode, nil
		})
		if err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (c *Client) CheckChannelSubscriptions(ctx context.Context, channel *models.Channel, userIDs []string) (map[string]bool, error) {
	broadcaster, err := channelOwner(ctx, channel)
	if err != nil {
		return nil, err
	}

	deduped := sliceutil.UniqueStrings(userIDs)
	subs, err := c.GetBroadcasterSubscriptions(ctx, broadcaster, deduped)
	if err != nil {
		return nil, err
	}

	result := make(map[string]bool, len(deduped))
	for _, uid := range deduped {
		sub, ok := subs[uid]
		result[uid] = ok && channel.AllowsPlan(sub.Tier)
	}

	return result, nil
}

func channelOwner(ctx context.Context, channel *models.Channel) (*models.TwitchUser, error) {
	if channel == nil {
		return nil, ErrMissingChannelOwner
	}

	if channel.Owner != nil {
		return channel.Owner, nil
	}

	if channel.OwnerUserID == nil {
		return nil, ErrMissingChannelOwner
	}

	if err := model.Load(ctx, channel, "owner"); err != nil {
		return nil, fmt.Errorf("twitch: load channel owner: %w", err)
	}

	if channel.Owner == nil {
		return nil, ErrMissingChannelOwner
	}

	return channel.Owner, nil
}
