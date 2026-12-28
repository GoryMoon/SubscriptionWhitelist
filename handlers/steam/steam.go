package steam

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"log/slog"
	"net/url"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

const (
	steamStateKey  = "openid.steam.state"
	steamReturnKey = "openid.steam.return"
)

func Link(r *web.Request) *web.Response {
	state := rand.Text()
	returnTo, realm, err := steamCallbackURLs(r, state)
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put(steamStateKey, state)
	if ret := actions.SafeRelativePath(r.URL.Query().Get("return")); ret != "" {
		r.Session().Put(steamReturnKey, ret)
	}

	authURL, err := services.From(r).Steam.AuthURL(returnTo, realm)
	if err != nil {
		slog.ErrorContext(r, "steam auth url failed", "error", err)
		return redirectSteamReturn(r).With("error", "Unable to start Steam linking")
	}

	return inertia.Location(authURL)
}

func Handle(r *web.Request) *web.Response {
	expectedState, ok := r.Session().Pull[string](steamStateKey)
	gotState := r.URL.Query().Get("state")
	if !ok || expectedState == "" ||
		subtle.ConstantTimeCompare([]byte(expectedState), []byte(gotState)) != 1 {
		return redirectSteamReturn(r).With("error", "Invalid session, try linking Steam again")
	}

	returnTo, _, err := steamCallbackURLs(r, expectedState)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	steamID, err := svc.Steam.ValidateCallback(r, r.FullURL(), returnTo)
	if err != nil {
		slog.WarnContext(r, "steam openid validation failed", "error", err)
		return redirectSteamReturn(r).With("error", "Failed to verify Steam account")
	}

	summary, err := svc.Steam.PlayerSummary(r, steamID)
	if err != nil {
		slog.ErrorContext(r, "steam player summary failed", "steam_id", steamID, "error", err)
		return redirectSteamReturn(r).With("error", "Failed to fetch Steam profile")
	}

	user := models.CurrentUser(r)
	if err := model.Load(r, user, "steam"); err != nil {
		return web.Fail(err)
	}

	if user.Steam == nil {
		record := models.SteamUser{
			UserID:     user.ID,
			SteamID:    summary.SteamID,
			Name:       summary.PersonaName,
			ProfileURL: summary.ProfileURL,
		}
		if err := model.Create(r, &record); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := db.Transaction(r, func(tx context.Context) error {
			if err := model.Update(tx, user.Steam, db.Values{
				"steam_id":    summary.SteamID,
				"name":        summary.PersonaName,
				"profile_url": summary.ProfileURL,
			}); err != nil {
				return err
			}
			return actions.MarkChannelsDirtyBySteamUser(tx, user.Steam.ID)
		}); err != nil {
			return web.Fail(err)
		}
	}

	return redirectSteamReturn(r).With("status", "Steam account linked")
}

func Unlink(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Load(r, user, "steam"); err != nil {
		return web.Fail(err)
	}

	if user.Steam == nil {
		return web.RedirectRoute("profile")
	}

	if err := db.Transaction(r, func(tx context.Context) error {
		if err := actions.MarkChannelsDirtyBySteamUser(tx, user.Steam.ID); err != nil {
			return err
		}
		return model.Delete(tx, user.Steam)
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profile").With("status", "Steam account unlinked")
}

func redirectSteamReturn(r *web.Request) *web.Response {
	if ret, ok := r.Session().Pull[string](steamReturnKey); ok {
		if safe := actions.SafeRelativePath(ret); safe != "" {
			return web.Redirect(safe)
		}
	}
	return web.RedirectRoute("profile")
}

func steamCallbackURLs(r *web.Request, state string) (returnTo, realm string, err error) {
	returnTo, err = urls.Route(r, "auth.steam.callback", "state", state)
	if err != nil {
		return "", "", err
	}

	// Parse the generated url to neatly get the scheme and host
	parsed, err := url.Parse(returnTo)
	if err != nil {
		return "", "", err
	}

	realm = parsed.Scheme + "://" + parsed.Host + "/"
	return returnTo, realm, nil
}
