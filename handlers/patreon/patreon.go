package patreon

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"slices"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	patreonapi "app/integrations/patreon"
	"app/models"
	"app/services"
)

const patreonStateKey = "oauth.patreon.state"

func Link(r *web.Request) *web.Response {
	svc := services.From(r)
	redirectURI, err := urls.Route(r, "auth.patreon.callback")
	if err != nil {
		return web.Fail(err)
	}

	state := rand.Text()
	r.Session().Put(patreonStateKey, state)

	authURL := svc.PatreonAPI.AuthorizeURL(state, redirectURI, nil)
	return inertia.Location(authURL)
}

func Handle(r *web.Request) *web.Response {
	query := r.URL.Query()
	expectedState, ok := r.Session().Pull[string](patreonStateKey)
	gotState := query.Get("state")
	if !ok || expectedState == "" ||
		subtle.ConstantTimeCompare([]byte(expectedState), []byte(gotState)) != 1 {
		return web.RedirectRoute("profile").With("error", "Invalid session, try linking Patreon again")
	}

	if oauthErr := query.Get("error"); oauthErr != "" {
		msg := "Patreon authorization failed"
		if oauthErr == "access_denied" {
			msg = "Patreon authorization canceled"
		}
		return web.RedirectRoute("profile").With("error", msg)
	}

	code := query.Get("code")
	if code == "" {
		return web.RedirectRoute("profile").With("error", "Invalid session, try linking Patreon again")
	}

	svc := services.From(r)
	redirectURI, err := urls.Route(r, "auth.patreon.callback")
	if err != nil {
		return web.Fail(err)
	}

	tok, err := svc.PatreonAPI.ExchangeCode(r, code, redirectURI)
	if err != nil {
		slog.ErrorContext(r, "patreon token exchange failed", "error", err)
		return web.RedirectRoute("profile").With("error", "Failed to link Patreon account")
	}

	identity, err := svc.PatreonAPI.Identity(r, tok.AccessToken)
	if err != nil {
		slog.ErrorContext(r, "patreon identity lookup failed", "error", err)
		return web.RedirectRoute("profile").With("error", "Failed to fetch Patreon profile")
	}

	user := models.CurrentUser(r)
	var patreonUser *models.PatreonUser
	if err := db.Transaction(r, func(tx context.Context) error {
		var switchedAccount bool
		var err error
		patreonUser, switchedAccount, err = upsertPatreonUser(tx, user, identity.ID, tok)
		if err != nil {
			return err
		}
		if switchedAccount {
			return actions.MarkOwnedChannelDirty(tx, user.ID)
		}
		return nil
	}); err != nil {
		return web.Fail(err)
	}

	campaigns, err := svc.PatreonAPI.ListCampaigns(r, patreonUser)
	if err != nil {
		slog.ErrorContext(r, "patreon list campaigns failed", "error", err)
		return web.RedirectRoute("profile").With("error", "Patreon linked, but failed to load campaigns")
	}

	switch {
	case len(campaigns) > 1:
		return web.RedirectRoute("patreon.campaigns.view")
	case len(campaigns) == 1:
		if err := saveCampaignSelection(r, user.ID, patreonUser, campaigns[0]); err != nil {
			return web.Fail(err)
		}
		return web.RedirectRoute("profile").With("status", "Patreon account linked")
	default:
		if patreonUser.CampaignID != nil || patreonUser.Vanity != nil || patreonUser.URL != nil {
			if err := db.Transaction(r, func(tx context.Context) error {
				if err := model.Update(tx, patreonUser, db.Values{
					"campaign_id": nil,
					"vanity":      nil,
					"url":         nil,
				}); err != nil {
					return err
				}
				return actions.MarkOwnedChannelDirty(tx, user.ID)
			}); err != nil {
				return web.Fail(err)
			}
		}
		return web.RedirectRoute("profile").With("status", "Patreon account linked, but no campaigns were found")
	}
}

func Unlink(r *web.Request) *web.Response {
	user, earlyResp := loadPatreonUser(r)
	if earlyResp != nil {
		return earlyResp
	}

	if err := db.Transaction(r, func(tx context.Context) error {
		if err := model.Delete(tx, user.Patreon); err != nil {
			return err
		}
		return actions.MarkOwnedChannelDirty(tx, user.ID)
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profile").With("status", "Patreon account unlinked")
}

func Campaigns(r *web.Request) *web.Response {
	user, campaigns, earlyResp := loadUserCampaigns(r)
	if earlyResp != nil {
		return earlyResp
	}

	dtos := make([]patreonCampaignDTO, len(campaigns))
	for i, c := range campaigns {
		dtos[i] = patreonCampaignDTO{
			ID:           c.ID,
			Vanity:       c.Vanity,
			CreationName: c.CreationName,
			PatronCount:  c.PatronCount,
			URL:          c.URL,
			Summary:      c.Summary,
			ImageURL:     c.ImageURL,
			CreatorImage: c.CreatorImage,
		}
	}

	return inertia.Render("profile/PatreonCampaigns", inertia.Props{
		"campaigns":          dtos,
		"selectedCampaignId": user.Patreon.CampaignID,
	})
}

func SelectCampaign(r *web.Request) *web.Response {
	form, err := r.Validate[selectCampaignInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, campaigns, earlyResp := loadUserCampaigns(r)
	if earlyResp != nil {
		return earlyResp
	}

	idx := slices.IndexFunc(campaigns, func(c patreonapi.Campaign) bool {
		return c.ID == form.ID
	})
	if idx < 0 {
		return web.Fail(&web.Error{Status: http.StatusBadRequest, Message: "Selected Patreon campaign was not found."})
	}

	if err := saveCampaignSelection(r, user.ID, user.Patreon, campaigns[idx]); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profile").With("status", "Patreon campaign updated")
}

type patreonCampaignDTO struct {
	ID           string `json:"id"`
	Vanity       string `json:"vanity"`
	CreationName string `json:"creationName"`
	PatronCount  int    `json:"patronCount"`
	URL          string `json:"url"`
	Summary      string `json:"summary"`
	ImageURL     string `json:"imageUrl"`
	CreatorImage string `json:"creatorImage"`
}

type selectCampaignInput struct {
	ID string `json:"id"`
}

func (f *selectCampaignInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required),
	)
}

func upsertPatreonUser(ctx context.Context, user *models.TwitchUser, patreonID string, tok *patreonapi.TokenResponse) (*models.PatreonUser, bool, error) {
	if err := model.Load(ctx, user, "patreon"); err != nil {
		return nil, false, err
	}

	// Create a new patreon user if none exists
	if user.Patreon == nil {
		record := models.PatreonUser{
			UserID:      user.ID,
			PatreonID:   patreonID,
			TokenValid:  true,
			AccessToken: new(crypt.NewEncrypted(tok.AccessToken)),
		}
		if tok.RefreshToken != "" {
			record.RefreshToken = new(crypt.NewEncrypted(tok.RefreshToken))
		}
		if err := model.Create(ctx, &record); err != nil {
			return nil, false, err
		}
		return &record, false, nil
	}

	// Update the already existing patreon user
	switchedAccount := user.Patreon.PatreonID != patreonID
	values := db.Values{
		"patreon_id":   patreonID,
		"token_valid":  true,
		"access_token": tok.AccessToken,
	}
	if tok.RefreshToken != "" {
		values["refresh_token"] = tok.RefreshToken
	} else if switchedAccount {
		values["refresh_token"] = nil
	}
	if switchedAccount {
		values["campaign_id"] = nil
		values["vanity"] = nil
		values["url"] = nil
	}
	if err := model.Update(ctx, user.Patreon, values); err != nil {
		return nil, false, err
	}
	return user.Patreon, switchedAccount, nil
}

func loadPatreonUser(r *web.Request) (*models.TwitchUser, *web.Response) {
	user := models.CurrentUser(r)
	if err := model.Load(r, user, "patreon"); err != nil {
		return nil, web.Fail(err)
	}
	if user.Patreon == nil {
		return nil, web.RedirectRoute("profile")
	}
	return user, nil
}

func loadUserCampaigns(r *web.Request) (*models.TwitchUser, []patreonapi.Campaign, *web.Response) {
	user, earlyResp := loadPatreonUser(r)
	if earlyResp != nil {
		return nil, nil, earlyResp
	}

	campaigns, err := services.From(r).PatreonAPI.ListCampaigns(r, user.Patreon)
	if err != nil {
		slog.ErrorContext(r, "patreon campaigns load failed", "error", err)
		return nil, nil, web.RedirectRoute("profile").With("error", "Failed to load Patreon campaigns")
	}
	return user, campaigns, nil
}

func saveCampaignSelection(r *web.Request, userID int64, patreonUser *models.PatreonUser, campaign patreonapi.Campaign) error {
	return db.Transaction(r, func(tx context.Context) error {
		if err := model.Update(tx, patreonUser, db.Values{
			"campaign_id": campaign.ID,
			"vanity":      nullableString(campaign.Vanity),
			"url":         nullableString(campaign.URL),
		}); err != nil {
			return err
		}
		return actions.MarkOwnedChannelDirty(tx, userID)
	})
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
