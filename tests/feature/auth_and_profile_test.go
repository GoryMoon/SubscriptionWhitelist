package feature_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/integrations/twitch"
	"app/models"
	"app/policies"
	"app/services"
	"app/tests"
)

func installMockTwitch(t *testing.T, svc *services.Services, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	svc.Twitch = twitch.NewClient(twitch.Config{
		ClientID:     "test-twitch-client",
		ClientSecret: "test-twitch-secret",
		OAuthBaseURL: srv.URL + "/oauth2",
		HelixBaseURL: srv.URL + "/helix",
	})
	return srv
}

func TestTwitchOAuthLoginCreatesChannelAndPersistsScopes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	broadcasterType := "partner"
	installMockTwitch(t, services.From(ctx), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"tw-acc-1","refresh_token":"tw-ref-1","expires_in":14400,"scope":["channel:read:subscriptions","user:read:subscriptions"],"token_type":"bearer"}`))
		case "/helix/users":
			_, _ = w.Write([]byte(`{"data":[{"id":"9001","login":"GoryMoon","display_name":"GoryMoon","broadcaster_type":"` + broadcasterType + `"}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	// Step 1: start login -> redirects to Twitch authorize URL with state and default scopes.
	authRes := client.Get("/auth/twitch/redirect").AssertStatus(http.StatusFound)
	loc, err := url.Parse(authRes.Header.Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect Location: %v", err)
	}
	state := loc.Query().Get("state")
	if state == "" {
		t.Fatal("expected state query parameter in Twitch authorize redirect")
	}
	if loc.Query().Get("scope") != "channel:read:subscriptions user:read:subscriptions" {
		t.Fatalf("unexpected Twitch scopes: %q", loc.Query().Get("scope"))
	}
	if loc.Query().Get("redirect_uri") != "http://example.com/auth/twitch/callback" {
		t.Fatalf("unexpected Twitch redirect_uri: %q", loc.Query().Get("redirect_uri"))
	}

	// Step 2: callback exchanges code, creates user + owned channel + owner membership.
	client.Get("/auth/twitch/callback?code=abc&state=" + url.QueryEscape(state)).
		AssertRedirect("/dashboard")

	user, err := model.Query[models.TwitchUser]().WhereEq("uid", "9001").First(ctx)
	if err != nil {
		t.Fatalf("load twitch user: %v", err)
	}
	if user.Name != "gorymoon" || user.DisplayName != "GoryMoon" || user.BroadcasterType != "partner" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if user.AccessToken == nil || user.AccessToken.Value != "tw-acc-1" {
		t.Fatalf("access token not encrypted/stored properly")
	}
	if len(user.Scopes.V) != 2 {
		t.Fatalf("scopes = %v, want 2 default scopes", user.Scopes.V)
	}

	ch, err := model.Query[models.Channel]().WhereEq("owner_user_id", user.ID).First(ctx)
	if err != nil {
		t.Fatalf("expected owned channel to be created: %v", err)
	}
	client.AssertDatabaseHas("channel_members", db.Values{
		"channel_id": ch.ID,
		"user_id":    user.ID,
		"role":       string(models.ChannelRoleOwner),
	})

	// Step 3: logout clears session.
	client.Post("/auth/logout", nil).AssertRedirect("/login")

	// Step 4: re-login after losing broadcaster status removes owned channel.
	broadcasterType = ""
	authRes2 := client.Get("/auth/twitch/redirect").AssertStatus(http.StatusFound)
	loc2, _ := url.Parse(authRes2.Header.Get("Location"))
	state2 := loc2.Query().Get("state")

	client.Get("/auth/twitch/callback?code=def&state=" + url.QueryEscape(state2)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("channels", db.Values{"id": ch.ID})
}

func TestTwitchOAuthIntendedRedirectAndErrors(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	installMockTwitch(t, services.From(ctx), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"tok","refresh_token":"ref","expires_in":14400,"scope":["user:read:subscriptions"]}`))
		case "/helix/users":
			_, _ = w.Write([]byte(`{"data":[{"id":"4242","login":"viewer","display_name":"Viewer","broadcaster_type":""}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	// Guest visiting /profile gets redirected to /login and intended URL is remembered.
	client.Get("/profile").AssertRedirect("/login")

	// access_denied error without valid state redirects with session error (never reflects forged error_description).
	client.Get("/auth/twitch/callback?error=access_denied&error_description=Forged+Phishing+Text").
		AssertRedirect("/login").
		AssertSessionHas("error", "Invalid session, try refreshing before retrying")

	// Valid state with unknown error code maps to generic message without reflecting error_description.
	errAuthRes := client.Get("/auth/twitch/redirect").AssertStatus(http.StatusFound)
	errLoc, _ := url.Parse(errAuthRes.Header.Get("Location"))
	errState := errLoc.Query().Get("state")
	client.Get("/auth/twitch/callback?error=server_error&error_description=Forged+Phishing+Text&state="+url.QueryEscape(errState)).
		AssertRedirect("/login").
		AssertSessionHas("error", "Twitch authorization failed")

	// Invalid state / missing code fail safely.
	client.Get("/auth/twitch/callback?code=abc&state=wrong-state").AssertRedirect("/login")

	authRes := client.Get("/auth/twitch/redirect").AssertStatus(http.StatusFound)
	loc, _ := url.Parse(authRes.Header.Get("Location"))
	state := loc.Query().Get("state")

	// Completing login returns user to intended /profile.
	client.WithoutRedirects().Get("/auth/twitch/callback?code=ok&state=" + url.QueryEscape(state)).
		AssertRedirect("http://example.com/profile")
}

// Regression test for v1 bug #8: DELETE /profile must capture the user's access token
// before deleting the account and revoke it at Twitch.
func TestProfileDeleteCapturesTokenBeforeCascadeDeleteAndRevokes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	var revokedToken, revokedClientID string
	installMockTwitch(t, services.From(ctx), func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/revoke" {
			revokedClientID = r.URL.Query().Get("client_id")
			revokedToken = r.URL.Query().Get("token")
			if revokedClientID == "" {
				_ = r.ParseForm()
				revokedClientID = r.PostForm.Get("client_id")
				revokedToken = r.PostForm.Get("token")
			}
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	})

	user := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "affiliate"
		u.AccessToken = new(crypt.NewEncrypted("secret-delete-token"))
		u.RefreshToken = new(crypt.NewEncrypted("secret-refresh"))
	})
	ownedChannel := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &user.ID
	})
	otherChannel := client.Create(factories.Channel, func(c *models.Channel) {
		c.ListDirty = false
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = otherChannel.ID
		e.UserID = &user.ID
		e.Username = "delplayer"
	})
	client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = user.ID
	})

	client.ActingAs(&user).Delete("/profile").AssertRedirect("/login")

	client.AssertDatabaseMissing("twitch_users", db.Values{"id": user.ID})
	client.AssertDatabaseMissing("channels", db.Values{"id": ownedChannel.ID})
	client.AssertDatabaseMissing("steam_users", db.Values{"user_id": user.ID})
	client.AssertDatabaseHas("channels", db.Values{"id": otherChannel.ID, "list_dirty": true})

	if revokedClientID != "test-twitch-client" || revokedToken != "secret-delete-token" {
		t.Fatalf("expected Twitch revoke with secret-delete-token, got client_id=%q token=%q", revokedClientID, revokedToken)
	}
}

func TestBroadcasterAndAdminMiddlewareAccess(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	viewer := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = ""
		u.Role = models.GlobalRoleUser
	})
	admin := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = ""
		u.Role = models.GlobalRoleAdmin
	})

	// Non-broadcaster redirected away from broadcaster-only Patreon routes.
	client.ActingAs(&viewer).Get("/auth/patreon/link").AssertRedirect("/")

	// Verify RequireAdmin ability check directly.
	if err := auth.Authorize(auth.WithUser(ctx, &viewer), policies.ViewAdminDashboard()); err == nil {
		t.Error("expected viewer to be denied ViewAdminDashboard")
	}
	if err := auth.Authorize(auth.WithUser(ctx, &admin), policies.ViewAdminDashboard()); err != nil {
		t.Errorf("expected admin to be allowed ViewAdminDashboard: %v", err)
	}

	// Admin passes RequireBroadcaster to Patreon campaigns (redirects to /profile since unlinked).
	client.ActingAs(&admin).Get("/profile/patreon/campaigns").AssertRedirect("/profile")
}
