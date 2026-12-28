package authflow

import (
	"crypto/rand"
	"crypto/subtle"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

const (
	twitchStateKey    = "oauth.twitch.state"
	twitchIntendedKey = "oauth.twitch.intended"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Login", inertia.Props{})
}

func Authorize(r *web.Request) *web.Response {
	svc := services.From(r)

	redirectURI, err := urls.Route(r, "auth.twitch.callback")
	if err != nil {
		return web.Fail(err)
	}

	state := rand.Text()
	r.Session().Put(twitchStateKey, state)
	if intended := actions.SafeRelativePath(r.URL.Query().Get("intended")); intended != "" {
		r.Session().Put(twitchIntendedKey, intended)
	}

	authURL, err := svc.Twitch.AuthorizeURL(state, redirectURI, nil)
	if err != nil {
		slog.ErrorContext(r, "twitch authorize url failed", "error", err)
		return web.RedirectRoute("login").With("error", "Unable to start Twitch sign-in.")
	}

	return inertia.Location(authURL)
}

func TokenCallback(r *web.Request) *web.Response {
	query := r.URL.Query()
	expectedState, ok := r.Session().Pull[string](twitchStateKey)
	gotState := query.Get("state")
	if !ok || expectedState == "" ||
		subtle.ConstantTimeCompare([]byte(expectedState), []byte(gotState)) != 1 {
		return web.RedirectRoute("login").With("error", "Invalid session, try refreshing before retrying")
	}

	if oauthErr := query.Get("error"); oauthErr != "" {
		msg := "Twitch authorization failed"
		if oauthErr == "access_denied" {
			msg = "Authorization canceled"
		}
		return web.RedirectRoute("login").With("error", msg)
	}

	code := query.Get("code")
	if code == "" {
		return web.RedirectRoute("login").With("error", "Invalid session, try refreshing before retrying")
	}

	svc := services.From(r)
	redirectURI, err := urls.Route(r, "auth.twitch.callback")
	if err != nil {
		return web.Fail(err)
	}

	tok, err := svc.Twitch.ExchangeCode(r, code, redirectURI)
	if err != nil {
		slog.ErrorContext(r, "twitch token exchange failed", "error", err)
		return web.RedirectRoute("login").With("error", "Failed to complete Twitch sign-in")
	}

	profile, err := svc.Twitch.CurrentUser(r, tok.AccessToken)
	if err != nil {
		slog.ErrorContext(r, "twitch current user lookup failed", "error", err)
		return web.RedirectRoute("login").With("error", "Failed to fetch Twitch profile")
	}

	user, err := actions.UpsertTwitchUserOnLogin(r, profile, tok)
	if err != nil {
		slog.ErrorContext(r, "upsert twitch user failed", "error", err)
		return web.RedirectRoute("login").With("error", "Error creating user")
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	if intended, ok := r.Session().Pull[string](twitchIntendedKey); ok {
		if safe := actions.SafeRelativePath(intended); safe != "" {
			return web.Redirect(safe)
		}
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
