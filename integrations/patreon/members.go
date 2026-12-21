package patreon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/support/patreonfilter"
)

type Member struct {
	FullName                     string   `json:"full_name"`
	PatronStatus                 string   `json:"patron_status"`
	LastChargeStatus             string   `json:"last_charge_status"`
	CurrentlyEntitledCents       int      `json:"currently_entitled_amount_cents"`
	CampaignLifetimeSupportCents int      `json:"campaign_lifetime_support_cents"`
	TierIDs                      []string `json:"tier_ids"`
}

func (c *Client) ListMembers(ctx context.Context, user *models.PatreonUser, campaignID string) ([]Member, error) {
	id := strings.TrimSpace(campaignID)
	if id == "" {
		return []Member{}, nil
	}

	members := make([]Member, 0)
	cursor := ""

	for {
		query := url.Values{
			"fields[member]": {"full_name,patron_status,last_charge_status,currently_entitled_amount_cents,campaign_lifetime_support_cents"},
			"include":        {"currently_entitled_tiers"},
		}
		if cursor != "" {
			query.Set("page[cursor]", cursor)
		}

		res, err := c.getWithRefresh(ctx, user, "/campaigns/"+url.PathEscape(id)+"/members", query)
		if err != nil {
			return nil, err
		}
		if !res.Successful() {
			return nil, fmt.Errorf("patreon: list members returned HTTP %d: %s", res.Status, res.Text())
		}

		payload, err := res.JSON[membersPage]()
		if err != nil {
			return nil, fmt.Errorf("patreon: decode members: %w", err)
		}

		for _, item := range payload.Data {
			tierIDs := make([]string, 0, len(item.Relationships.CurrentlyEntitledTiers.Data))
			for _, t := range item.Relationships.CurrentlyEntitledTiers.Data {
				tierIDs = append(tierIDs, t.ID)
			}
			members = append(members, Member{
				FullName:                     item.Attributes.FullName,
				PatronStatus:                 item.Attributes.PatronStatus,
				LastChargeStatus:             item.Attributes.LastChargeStatus,
				CurrentlyEntitledCents:       item.Attributes.CurrentlyEntitledAmountCents,
				CampaignLifetimeSupportCents: item.Attributes.CampaignLifetimeSupportCents,
				TierIDs:                      tierIDs,
			})
		}

		next := payload.Meta.nextCursor()
		if next == "" || next == cursor {
			break
		}
		cursor = next
	}

	return members, nil
}

// FilterMembers applies the exact v1 PatreonHelper filter semantics and always returns a non-nil slice.
func FilterMembers(members []Member, filter patreonfilter.Filter) []string {
	out := make([]string, 0)

	for _, m := range members {
		if m.PatronStatus != "active_patron" && !(filter.IncludeFormer && m.PatronStatus == "former_patron") {
			continue
		}
		if filter.PaidOnly && m.LastChargeStatus != "Paid" {
			continue
		}

		if filter.TierID != "" {
			if !slices.Contains(m.TierIDs, filter.TierID) {
				continue
			}
		} else if filter.MinCents > -1 || filter.MaxCents > -1 {
			amount := m.CurrentlyEntitledCents
			if filter.LifetimeTotal {
				amount = m.CampaignLifetimeSupportCents
			}
			if filter.MinCents > -1 && amount < filter.MinCents {
				continue
			}
			if filter.MaxCents > -1 && amount > filter.MaxCents {
				continue
			}
		}

		out = append(out, m.FullName)
	}

	return out
}

// FetchMemberNames implements services.PatreonMemberProvider.
func (c *Client) FetchMemberNames(ctx context.Context, channel *models.Channel, filter patreonfilter.Filter) ([]string, error) {
	if channel == nil || channel.OwnerUserID == nil {
		return []string{}, nil
	}

	patreonUser, err := model.Query[models.PatreonUser]().
		WhereEq("user_id", *channel.OwnerUserID).
		First(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("patreon: load patreon user for channel %d: %w", channel.ID, err)
	}
	if patreonUser.CampaignID == nil || strings.TrimSpace(*patreonUser.CampaignID) == "" {
		return []string{}, nil
	}

	members, err := c.ListMembers(ctx, &patreonUser, *patreonUser.CampaignID)
	if err != nil {
		return nil, err
	}

	return FilterMembers(members, filter), nil
}

type membersPage struct {
	Data []struct {
		Attributes struct {
			FullName                     string `json:"full_name"`
			PatronStatus                 string `json:"patron_status"`
			LastChargeStatus             string `json:"last_charge_status"`
			CurrentlyEntitledAmountCents int    `json:"currently_entitled_amount_cents"`
			CampaignLifetimeSupportCents int    `json:"campaign_lifetime_support_cents"`
		} `json:"attributes"`
		Relationships struct {
			CurrentlyEntitledTiers struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			} `json:"currently_entitled_tiers"`
		} `json:"relationships"`
	} `json:"data"`
	Meta paginationMeta `json:"meta"`
}
