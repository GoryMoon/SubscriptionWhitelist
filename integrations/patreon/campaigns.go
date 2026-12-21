package patreon

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"app/models"
)

type Campaign struct {
	ID           string `json:"id"`
	Vanity       string `json:"vanity"`
	CreationName string `json:"creation_name"`
	PatronCount  int    `json:"patron_count"`
	URL          string `json:"url"`
	Summary      string `json:"summary"`
	ImageURL     string `json:"image_url"`
	CreatorImage string `json:"creator_image"`
}

type Tier struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (c *Client) ListCampaigns(ctx context.Context, user *models.PatreonUser) ([]Campaign, error) {
	campaigns := make([]Campaign, 0)
	cursor := ""

	for {
		query := url.Values{
			"fields[user]":     {"thumb_url"},
			"fields[campaign]": {"url,vanity,creation_name,image_url,patron_count,summary"},
			"include":          {"creator"},
		}
		if cursor != "" {
			query.Set("page[cursor]", cursor)
		}

		res, err := c.getWithRefresh(ctx, user, "/campaigns", query)
		if err != nil {
			return nil, err
		}
		if !res.Successful() {
			return nil, fmt.Errorf("patreon: list campaigns returned HTTP %d: %s", res.Status, res.Text())
		}

		payload, err := res.JSON[campaignsPage]()
		if err != nil {
			return nil, fmt.Errorf("patreon: decode campaigns: %w", err)
		}

		creatorThumbs := make(map[string]string, len(payload.Included))
		for _, inc := range payload.Included {
			creatorThumbs[inc.ID] = inc.Attributes.ThumbURL
		}

		for _, item := range payload.Data {
			var creatorImg string
			if item.Relationships.Creator.Data != nil {
				creatorImg = creatorThumbs[item.Relationships.Creator.Data.ID]
			}
			campaigns = append(campaigns, Campaign{
				ID:           item.ID,
				Vanity:       item.Attributes.Vanity,
				CreationName: item.Attributes.CreationName,
				PatronCount:  item.Attributes.PatronCount,
				URL:          item.Attributes.URL,
				Summary:      item.Attributes.Summary,
				ImageURL:     item.Attributes.ImageURL,
				CreatorImage: creatorImg,
			})
		}

		next := payload.Meta.nextCursor()
		if next == "" || next == cursor {
			break
		}
		cursor = next
	}

	return campaigns, nil
}

func (c *Client) PublishedTiers(ctx context.Context, user *models.PatreonUser, campaignID string) ([]Tier, error) {
	id := strings.TrimSpace(campaignID)
	if id == "" {
		return []Tier{}, nil
	}

	query := url.Values{
		"include":      {"tiers"},
		"fields[tier]": {"title,published"},
	}
	res, err := c.getWithRefresh(ctx, user, "/campaigns/"+url.PathEscape(id), query)
	if err != nil {
		return nil, err
	}
	if !res.Successful() {
		return nil, fmt.Errorf("patreon: fetch campaign tiers returned HTTP %d: %s", res.Status, res.Text())
	}

	payload, err := res.JSON[struct {
		Included []struct {
			ID         string `json:"id"`
			Type       string `json:"type"`
			Attributes struct {
				Title     string `json:"title"`
				Published bool   `json:"published"`
			} `json:"attributes"`
		} `json:"included"`
	}]()
	if err != nil {
		return nil, fmt.Errorf("patreon: decode campaign tiers: %w", err)
	}

	tiers := make([]Tier, 0, len(payload.Included))
	for _, tier := range payload.Included {
		if tier.Type != "" && tier.Type != "tier" {
			continue
		}
		if !tier.Attributes.Published {
			continue
		}
		tiers = append(tiers, Tier{
			ID:    tier.ID,
			Title: tier.Attributes.Title,
		})
	}

	return tiers, nil
}

type campaignsPage struct {
	Data []struct {
		ID         string `json:"id"`
		Attributes struct {
			URL          string `json:"url"`
			Vanity       string `json:"vanity"`
			CreationName string `json:"creation_name"`
			ImageURL     string `json:"image_url"`
			PatronCount  int    `json:"patron_count"`
			Summary      string `json:"summary"`
		} `json:"attributes"`
		Relationships struct {
			Creator struct {
				Data *struct {
					ID string `json:"id"`
				} `json:"data"`
			} `json:"creator"`
		} `json:"relationships"`
	} `json:"data"`
	Included []struct {
		ID         string `json:"id"`
		Attributes struct {
			ThumbURL string `json:"thumb_url"`
		} `json:"attributes"`
	} `json:"included"`
	Meta paginationMeta `json:"meta"`
}
