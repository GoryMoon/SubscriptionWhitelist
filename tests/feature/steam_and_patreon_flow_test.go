package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/database/factories"
	"app/integrations/patreon"
	"app/integrations/steam"
	"app/integrations/twitch"
	"app/models"
	"app/services"
	"app/tests"
)

func TestSteamLinkHandleReplayRejectionAndUnlinkFlow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	validAssertion := true
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && (r.URL.Path == "/openid" || strings.HasPrefix(r.URL.Path, "/openid/id/")):
			w.Header().Set("Content-Type", "application/xrds+xml; charset=UTF-8")
			typeURI := "http://specs.openid.net/auth/2.0/server"
			if strings.HasPrefix(r.URL.Path, "/openid/id/") {
				typeURI = "http://specs.openid.net/auth/2.0/signon"
			}
			_, _ = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<xrds:XRDS xmlns:xrds="xri://$xrds" xmlns="xri://$xrd*($v*2.0)">
  <XRD>
    <Service priority="0">
      <Type>%s</Type>
      <URI>%s/openid/login</URI>
    </Service>
  </XRD>
</xrds:XRDS>`, typeURI, srv.URL)
		case r.Method == http.MethodPost && r.URL.Path == "/openid/login":
			w.WriteHeader(http.StatusOK)
			if validAssertion {
				_, _ = w.Write([]byte("ns:http://specs.openid.net/auth/2.0\nis_valid:true\n"))
			} else {
				_, _ = w.Write([]byte("ns:http://specs.openid.net/auth/2.0\nis_valid:false\n"))
			}
		case r.URL.Path == "/ISteamUser/GetPlayerSummaries/v0002/":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"response":{"players":[{"steamid":"76561198000000001","personaname":"GorySteam","profileurl":"https://steamcommunity.com/id/gorysteam/"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	services.From(ctx).Steam = steam.NewClient(steam.Config{
		APIKey:            "steam-key",
		OpenIDProviderURL: srv.URL + "/openid",
		APIBaseURL:        srv.URL,
		ClaimedIDPattern:  regexp.MustCompile(`^` + regexp.QuoteMeta(srv.URL) + `/openid/id/([0-9]{17,20})$`),
		HTTP:              httpclient.New(httpclient.Options{}),
	})

	user := client.Create(factories.TwitchUser)
	authed := client.ActingAs(&user)

	// Link redirects to Steam OpenID with session-bound state on return_to.
	linkRes := authed.Get("/auth/steam/link").AssertStatus(http.StatusFound)
	parsed, _ := url.Parse(linkRes.Header.Get("Location"))
	returnTo := parsed.Query().Get("openid.return_to")
	if returnTo == "" {
		t.Fatal("missing openid.return_to")
	}
	returnToParsed, err := url.Parse(returnTo)
	if err != nil {
		t.Fatalf("parse return_to: %v", err)
	}
	state := returnToParsed.Query().Get("state")
	if state == "" {
		t.Fatal("missing state parameter on Steam return_to")
	}

	claimed := srv.URL + "/openid/id/76561198000000001"
	nonce := time.Now().UTC().Format("2006-01-02T15:04:05Z") + "feat1"
	callback := url.Values{
		"state":                 {state},
		"openid.ns":             {"http://specs.openid.net/auth/2.0"},
		"openid.mode":           {"id_res"},
		"openid.op_endpoint":    {srv.URL + "/openid/login"},
		"openid.claimed_id":     {claimed},
		"openid.identity":       {claimed},
		"openid.return_to":      {returnTo},
		"openid.response_nonce": {nonce},
		"openid.signed":         {"signed,op_endpoint,return_to,claimed_id,identity,response_nonce,assoc_handle"},
		"openid.sig":            {"sig"},
		"openid.assoc_handle":   {"handle"},
	}

	// Mismatched CSRF state is rejected and does not link Steam.
	badCallback := url.Values{}
	for k, v := range callback {
		badCallback[k] = slices.Clone(v)
	}
	badCallback.Set("state", "wrong-state")
	authed.WithoutRedirects().Get("/auth/steam/callback?" + badCallback.Encode()).AssertRedirect("/profile")
	client.AssertDatabaseMissing("steam_users", db.Values{"user_id": user.ID})

	// Fresh link + valid callback links Steam account.
	linkRes = authed.Get("/auth/steam/link").AssertStatus(http.StatusFound)
	parsed, _ = url.Parse(linkRes.Header.Get("Location"))
	returnTo = parsed.Query().Get("openid.return_to")
	returnToParsed, _ = url.Parse(returnTo)
	state = returnToParsed.Query().Get("state")
	callback.Set("state", state)
	callback.Set("openid.return_to", returnTo)

	authed.Get("/auth/steam/callback?" + callback.Encode()).AssertRedirect("/profile")
	client.AssertDatabaseHas("steam_users", db.Values{
		"user_id":  user.ID,
		"steam_id": "76561198000000001",
		"name":     "GorySteam",
	})

	// Fresh link + replaying the exact same nonce is rejected via Laravel's cache store.
	linkRes = authed.Get("/auth/steam/link").AssertStatus(http.StatusFound)
	parsed, _ = url.Parse(linkRes.Header.Get("Location"))
	returnTo = parsed.Query().Get("openid.return_to")
	returnToParsed, _ = url.Parse(returnTo)
	callback.Set("state", returnToParsed.Query().Get("state"))
	callback.Set("openid.return_to", returnTo)
	authed.WithoutRedirects().Get("/auth/steam/callback?" + callback.Encode()).AssertRedirect("/profile")

	// Fresh link + invalid assertion redirects to /profile without looping.
	validAssertion = false
	linkRes = authed.Get("/auth/steam/link").AssertStatus(http.StatusFound)
	parsed, _ = url.Parse(linkRes.Header.Get("Location"))
	returnTo = parsed.Query().Get("openid.return_to")
	returnToParsed, _ = url.Parse(returnTo)
	callback.Set("state", returnToParsed.Query().Get("state"))
	callback.Set("openid.return_to", returnTo)
	callback.Set("openid.response_nonce", time.Now().UTC().Format("2006-01-02T15:04:05Z")+"feat2")
	authed.Get("/auth/steam/callback?" + callback.Encode()).AssertRedirect("/profile")

	// Unlink deletes SteamUser and marks affected channel dirty.
	steamRec, err := model.Query[models.SteamUser]().WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.ListDirty = false
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = &user.ID
		e.SteamID = &steamRec.ID
		e.Username = "steamplayer"
	})

	authed.Delete("/auth/steam/unlink").AssertRedirect("/profile")
	client.AssertDatabaseMissing("steam_users", db.Values{"id": steamRec.ID})
	client.AssertDatabaseHas("channels", db.Values{"id": ch.ID, "list_dirty": true})
}

func TestPatreonOAuthSingleAndMultiCampaignSelection(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	campaignMode := "single"
	patreonID := "pat-user-1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"pat-acc","refresh_token":"pat-ref","expires_in":3600}`))
		case "/api/oauth2/v2/identity":
			_, _ = fmt.Fprintf(w, `{"data":{"id":%q,"attributes":{"full_name":"Creator","email":"c@example.com"}}}`, patreonID)
		case "/api/oauth2/v2/campaigns":
			switch campaignMode {
			case "multi":
				_, _ = w.Write([]byte(`{"data":[
					{"id":"111","attributes":{"vanity":"one","creation_name":"One","patron_count":5,"url":"https://www.patreon.com/one","summary":"First","image_url":null},"relationships":{"creator":{"data":null}}},
					{"id":"222","attributes":{"vanity":"two","creation_name":"Two","patron_count":9,"url":"https://www.patreon.com/two","summary":"Second","image_url":null},"relationships":{"creator":{"data":null}}}
				],"included":[],"meta":{"pagination":{"cursors":{"next":null}}}}`))
			case "none":
				_, _ = w.Write([]byte(`{"data":[],"included":[],"meta":{"pagination":{"cursors":{"next":null}}}}`))
			default:
				_, _ = w.Write([]byte(`{"data":[
					{"id":"111","attributes":{"vanity":"one","creation_name":"One","patron_count":5,"url":"https://www.patreon.com/one","summary":"First","image_url":null},"relationships":{"creator":{"data":null}}}
				],"included":[],"meta":{"pagination":{"cursors":{"next":null}}}}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	patClient := patreon.NewClient(patreon.Config{
		ClientID:     "pat-id",
		ClientSecret: "pat-secret",
		OAuthBaseURL: srv.URL,
		APIBaseURL:   srv.URL + "/api/oauth2/v2",
		HTTP:         httpclient.New(httpclient.Options{}),
	})
	services.From(ctx).Patreon = patClient
	services.From(ctx).PatreonAPI = patClient

	broadcaster := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "partner"
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &broadcaster.ID
		c.ListDirty = false
	})
	authed := client.ActingAs(&broadcaster)

	// Single campaign auto-selects and marks channel dirty.
	linkRes := authed.Get("/auth/patreon/link").AssertStatus(http.StatusFound)
	parsed, _ := url.Parse(linkRes.Header.Get("Location"))
	if parsed.Query().Get("redirect_uri") != "http://example.com/auth/patreon/callback" {
		t.Fatalf("unexpected Patreon redirect_uri: %q", parsed.Query().Get("redirect_uri"))
	}
	state := parsed.Query().Get("state")

	authed.Get("/auth/patreon/callback?code=c1&state=" + url.QueryEscape(state)).
		AssertRedirect("/profile")
	client.AssertDatabaseHas("patreon_users", db.Values{
		"user_id":     broadcaster.ID,
		"patreon_id":  "pat-user-1",
		"campaign_id": "111",
		"vanity":      "one",
	})
	client.AssertDatabaseHas("channels", db.Values{"id": ch.ID, "list_dirty": true})

	// Multi campaign redirects to campaign selector and validates ownership server-side.
	campaignMode = "multi"
	linkRes2 := authed.Get("/auth/patreon/link").AssertStatus(http.StatusFound)
	parsed2, _ := url.Parse(linkRes2.Header.Get("Location"))
	state2 := parsed2.Query().Get("state")

	authed.Get("/auth/patreon/callback?code=c2&state=" + url.QueryEscape(state2)).
		AssertRedirect("/profile/patreon/campaigns")

	// Campaign not owned by user is rejected with 400.
	authed.PostJSON("/profile/patreon/campaigns", map[string]string{
		"id": "999",
	}).AssertStatus(http.StatusBadRequest)

	// Owned campaign updates DB row using Patreon-returned vanity/url.
	authed.PostJSON("/profile/patreon/campaigns", map[string]string{
		"id": "222",
	}).AssertRedirect("/profile")

	client.AssertDatabaseHas("patreon_users", db.Values{
		"user_id":     broadcaster.ID,
		"campaign_id": "222",
		"vanity":      "two",
		"url":         "https://www.patreon.com/two",
	})

	// Switching to a different Patreon account with 0 campaigns clears stale campaign fields.
	if err := model.Update(ctx, &ch, db.Values{"list_dirty": false}); err != nil {
		t.Fatal(err)
	}
	patreonID = "pat-user-2"
	campaignMode = "none"
	linkRes3 := authed.Get("/auth/patreon/link").AssertStatus(http.StatusFound)
	parsed3, _ := url.Parse(linkRes3.Header.Get("Location"))
	state3 := parsed3.Query().Get("state")
	authed.Get("/auth/patreon/callback?code=c3&state=" + url.QueryEscape(state3)).
		AssertRedirect("/profile")

	switched, err := model.Query[models.PatreonUser]().WhereEq("user_id", broadcaster.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if switched.PatreonID != "pat-user-2" || switched.CampaignID != nil || switched.Vanity != nil || switched.URL != nil {
		t.Fatalf("expected stale campaign fields cleared on account switch, got %+v", switched)
	}
	client.AssertDatabaseHas("channels", db.Values{"id": ch.ID, "list_dirty": true})

	// Unlink deletes row.
	authed.Delete("/auth/patreon/unlink").AssertRedirect("/profile")
	client.AssertDatabaseMissing("patreon_users", db.Values{"user_id": broadcaster.ID})

	// Forged error_description without valid state is rejected with session error.
	authed.Get("/auth/patreon/callback?error=access_denied&error_description=Forged").
		AssertRedirect("/profile").
		AssertSessionHas("error", "Invalid session, try linking Patreon again")

	// Valid state with unknown error code maps to generic message.
	errLink := authed.Get("/auth/patreon/link").AssertStatus(http.StatusFound)
	errLoc, _ := url.Parse(errLink.Header.Get("Location"))
	errState := errLoc.Query().Get("state")
	authed.Get("/auth/patreon/callback?error=server_error&error_description=Forged&state="+url.QueryEscape(errState)).
		AssertRedirect("/profile").
		AssertSessionHas("error", "Patreon authorization failed")
}

func TestPublicListPatreonEndpointUsesLiveClientAndPersistsRefreshedToken(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	failRefresh := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/oauth2/token":
			if failRefresh {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"live-new-acc","refresh_token":"live-new-ref","expires_in":3600}`))
		case "/api/oauth2/v2/campaigns":
			w.WriteHeader(http.StatusUnauthorized)
		case "/api/oauth2/v2/campaigns/camp-live/members":
			if r.Header.Get("Authorization") != "Bearer live-new-acc" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":[
				{"attributes":{"full_name":"PaidBig","patron_status":"active_patron","last_charge_status":"Paid","currently_entitled_amount_cents":1000,"campaign_lifetime_support_cents":1000},"relationships":{"currently_entitled_tiers":{"data":[]}}},
				{"attributes":{"full_name":"PaidSmall","patron_status":"active_patron","last_charge_status":"Paid","currently_entitled_amount_cents":200,"campaign_lifetime_support_cents":200},"relationships":{"currently_entitled_tiers":{"data":[]}}},
				{"attributes":{"full_name":"DeclinedBig","patron_status":"active_patron","last_charge_status":"Declined","currently_entitled_amount_cents":1500,"campaign_lifetime_support_cents":1500},"relationships":{"currently_entitled_tiers":{"data":[]}}}
			],"meta":{"pagination":{"cursors":{"next":null}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	patClient := patreon.NewClient(patreon.Config{
		ClientID:     "pat-id",
		ClientSecret: "pat-secret",
		OAuthBaseURL: srv.URL,
		APIBaseURL:   srv.URL + "/api/oauth2/v2",
		HTTP:         httpclient.New(httpclient.Options{}),
	})
	services.From(ctx).Patreon = patClient
	services.From(ctx).PatreonAPI = patClient

	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "partner"
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &owner.ID
	})
	campID := "camp-live"
	patUser := client.Create(factories.PatreonUser, func(p *models.PatreonUser) {
		p.UserID = owner.ID
		p.CampaignID = &campID
		p.AccessToken = new(crypt.NewEncrypted("live-old-acc"))
		p.RefreshToken = new(crypt.NewEncrypted("live-old-ref"))
		p.TokenValid = true
	})

	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	res := client.Get("/api/" + sqid + "/patreon/json?py=1&min=500").AssertOK()
	var names []string
	if err := json.Unmarshal([]byte(res.Body), &names); err != nil {
		t.Fatalf("decode JSON %q: %v", res.Body, err)
	}
	if !slices.Equal(names, []string{"PaidBig"}) {
		t.Fatalf("got %v, want [PaidBig]", names)
	}

	// Refreshed encrypted tokens must be persisted to Postgres.
	reloaded, err := model.Find[models.PatreonUser](ctx, patUser.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.AccessToken == nil || reloaded.AccessToken.Value != "live-new-acc" {
		t.Fatalf("expected persisted refreshed access token, got %v", reloaded.AccessToken)
	}
	if reloaded.RefreshToken == nil || reloaded.RefreshToken.Value != "live-new-ref" {
		t.Fatalf("expected persisted refreshed refresh token, got %v", reloaded.RefreshToken)
	}

	// Failed refresh must persist token_valid = false to Postgres.
	failRefresh = true
	if _, err := patClient.ListCampaigns(ctx, &reloaded); err == nil {
		t.Fatal("expected error when both API and refresh return 401")
	}
	reloadedAfterFail, err := model.Find[models.PatreonUser](ctx, patUser.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedAfterFail.TokenValid {
		t.Fatal("expected token_valid = false to be persisted after failed refresh")
	}
}

func TestTwitchHelixDBBackedUserTokenRefreshLeavesBroadcasterUntouched(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			ref := r.URL.Query().Get("refresh_token")
			if ref == "" {
				_ = r.ParseForm()
				ref = r.PostForm.Get("refresh_token")
			}
			if ref != "db-sub-ref-old" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"db-sub-acc-new","refresh_token":"db-sub-ref-new","expires_in":14400}`))
		case "/helix/subscriptions/user":
			if r.Header.Get("Authorization") != "Bearer db-sub-acc-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"broadcaster_id":"500","broadcaster_name":"Host","tier":"1000"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	twClient := twitch.NewClient(twitch.Config{
		ClientID:     "tw-id",
		ClientSecret: "tw-secret",
		OAuthBaseURL: srv.URL + "/oauth2",
		HelixBaseURL: srv.URL + "/helix",
	})

	subUser := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.UID = "600"
		u.AccessToken = new(crypt.NewEncrypted("db-sub-acc-old"))
		u.RefreshToken = new(crypt.NewEncrypted("db-sub-ref-old"))
	})
	broadcaster := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.UID = "500"
		u.BroadcasterType = "partner"
		u.AccessToken = new(crypt.NewEncrypted("db-bc-acc"))
		u.RefreshToken = new(crypt.NewEncrypted("db-bc-ref"))
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &broadcaster.ID
	})

	// Leave ch.Owner nil so IsUserSubscribed exercises model.Load(ctx, ch, "owner").
	ok, err := twClient.IsUserSubscribed(ctx, &subUser, &ch)
	if err != nil {
		t.Fatalf("IsUserSubscribed: %v", err)
	}
	if !ok {
		t.Fatalf("expected user to be subscribed to channel")
	}

	reloadedSub, err := model.Find[models.TwitchUser](ctx, subUser.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedSub.AccessToken.Value != "db-sub-acc-new" || reloadedSub.RefreshToken.Value != "db-sub-ref-new" {
		t.Fatalf("subscriber tokens were not persisted in DB")
	}

	reloadedBC, err := model.Find[models.TwitchUser](ctx, broadcaster.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedBC.AccessToken.Value != "db-bc-acc" || reloadedBC.RefreshToken.Value != "db-bc-ref" {
		t.Fatalf("broadcaster tokens must remain unchanged in DB")
	}
}
