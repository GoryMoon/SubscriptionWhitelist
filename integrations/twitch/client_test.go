package twitch_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"

	"app/integrations/twitch"
	"app/models"
)

func newTestClient(oauthURL, helixURL string) *twitch.Client {
	return twitch.NewClient(twitch.Config{
		ClientID:     "tw-client-id",
		ClientSecret: "tw-client-secret",
		OAuthBaseURL: oauthURL,
		HelixBaseURL: helixURL,
		PersistToken: func(_ context.Context, user *models.TwitchUser, tok *twitch.TokenResponse) error {
			user.AccessToken = new(crypt.NewEncrypted(tok.AccessToken))
			if tok.RefreshToken != "" {
				user.RefreshToken = new(crypt.NewEncrypted(tok.RefreshToken))
			}
			return nil
		},
	})
}

func TestAuthorizeExchangeRefreshRevokeAndCurrentUser(t *testing.T) {
	const redirectURI = "http://localhost:8000/auth/twitch/callback"
	var revokedToken, revokedClientID, gotRedirectURI string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			grant := r.URL.Query().Get("grant_type")
			code := r.URL.Query().Get("code")
			ref := r.URL.Query().Get("refresh_token")
			if grant == "" {
				_ = r.ParseForm()
				grant = r.PostForm.Get("grant_type")
				code = r.PostForm.Get("code")
				ref = r.PostForm.Get("refresh_token")
			}
			switch grant {
			case "authorization_code":
				gotRedirectURI = r.URL.Query().Get("redirect_uri")
				if gotRedirectURI == "" {
					gotRedirectURI = r.PostForm.Get("redirect_uri")
				}
				if code != "good-code" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = w.Write([]byte(`{"access_token":"acc-1","refresh_token":"ref-1","expires_in":14400,"scope":["channel:read:subscriptions","user:read:subscriptions"],"token_type":"bearer"}`))
			case "refresh_token":
				if ref != "ref-1" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				_, _ = w.Write([]byte(`{"access_token":"acc-2","refresh_token":"ref-2","expires_in":14400,"scope":["channel:read:subscriptions","user:read:subscriptions"],"token_type":"bearer"}`))
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		case "/oauth2/revoke":
			revokedClientID = r.URL.Query().Get("client_id")
			revokedToken = r.URL.Query().Get("token")
			if revokedClientID == "" {
				_ = r.ParseForm()
				revokedClientID = r.PostForm.Get("client_id")
				revokedToken = r.PostForm.Get("token")
			}
			w.WriteHeader(http.StatusOK)
		case "/helix/users":
			if r.Header.Get("Authorization") != "Bearer acc-1" || r.Header.Get("Client-Id") != "tw-client-id" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"42","login":"gorymoon","display_name":"GoryMoon","broadcaster_type":"partner","profile_image_url":"https://img.example/u.png"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL+"/oauth2", srv.URL+"/helix")

	authURL, err := client.AuthorizeURL("state-123", redirectURI, nil)
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}
	parsed, _ := url.Parse(authURL)
	if parsed.Query().Get("scope") != "channel:read:subscriptions user:read:subscriptions" {
		t.Errorf("unexpected default scopes: %q", parsed.Query().Get("scope"))
	}
	if parsed.Query().Get("state") != "state-123" {
		t.Errorf("unexpected state: %q", parsed.Query().Get("state"))
	}
	if parsed.Query().Get("redirect_uri") != redirectURI {
		t.Errorf("unexpected redirect_uri: %q, want %q", parsed.Query().Get("redirect_uri"), redirectURI)
	}

	tok, err := client.ExchangeCode(t.Context(), "good-code", redirectURI)
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if gotRedirectURI != redirectURI {
		t.Errorf("token exchange redirect_uri = %q, want %q", gotRedirectURI, redirectURI)
	}
	if tok.AccessToken != "acc-1" || tok.RefreshToken != "ref-1" {
		t.Fatalf("unexpected token: %+v", tok)
	}
	if !slices.Equal(tok.Scopes, twitch.DefaultScopes) {
		t.Fatalf("scopes = %v, want %v", tok.Scopes, twitch.DefaultScopes)
	}

	user, err := client.CurrentUser(t.Context(), tok.AccessToken)
	if err != nil {
		t.Fatalf("CurrentUser: %v", err)
	}
	if user.ID != "42" || user.Login != "gorymoon" || user.BroadcasterType != "partner" {
		t.Fatalf("unexpected user: %+v", user)
	}

	refreshed, err := client.RefreshToken(t.Context(), "ref-1")
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if refreshed.AccessToken != "acc-2" || refreshed.RefreshToken != "ref-2" || len(refreshed.Scopes) != 2 {
		t.Fatalf("unexpected refreshed token: %+v", refreshed)
	}

	if err := client.RevokeToken(t.Context(), "acc-2"); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	if revokedClientID != "tw-client-id" || revokedToken != "acc-2" {
		t.Fatalf("revoke got client_id=%q token=%q", revokedClientID, revokedToken)
	}
}

// Regression test for v1 bug #4: CheckUserSubscription must refresh the subscriber's
// token on 401, never the broadcaster's token.
func TestCheckUserSubscriptionRefreshesSubscriberTokenNotBroadcaster(t *testing.T) {
	var refreshedWith string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			refreshedWith = r.URL.Query().Get("refresh_token")
			if refreshedWith == "" {
				_ = r.ParseForm()
				refreshedWith = r.PostForm.Get("refresh_token")
			}
			if refreshedWith != "sub-refresh-old" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"sub-access-new","refresh_token":"sub-refresh-new","expires_in":14400,"scope":["user:read:subscriptions"]}`))
		case "/helix/subscriptions/user":
			switch r.Header.Get("Authorization") {
			case "Bearer sub-access-old":
				w.WriteHeader(http.StatusUnauthorized)
			case "Bearer sub-access-new":
				if r.URL.Query().Get("user_id") == "not-subbed" {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				_, _ = w.Write([]byte(`{"data":[{"broadcaster_id":"100","broadcaster_name":"Streamer","tier":"2000","is_gift":false}]}`))
			default:
				w.WriteHeader(http.StatusUnauthorized)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL+"/oauth2", srv.URL+"/helix")

	subUser := &models.TwitchUser{
		ID:           2,
		UID:          "200",
		AccessToken:  new(crypt.NewEncrypted("sub-access-old")),
		RefreshToken: new(crypt.NewEncrypted("sub-refresh-old")),
	}
	broadcaster := &models.TwitchUser{
		ID:           1,
		UID:          "100",
		AccessToken:  new(crypt.NewEncrypted("bc-access")),
		RefreshToken: new(crypt.NewEncrypted("bc-refresh")),
	}
	ch := &models.Channel{
		OwnerUserID: &broadcaster.ID,
		Owner:       broadcaster,
		ValidPlans:  &db.JSON[[]models.SubTier]{V: []models.SubTier{models.SubTier2, models.SubTier3}},
	}

	ok, err := client.IsUserSubscribed(t.Context(), subUser, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatal("expected user to be subscribed at tier 2000")
	}
	if refreshedWith != "sub-refresh-old" {
		t.Fatalf("refreshed with %q, want subscriber's sub-refresh-old", refreshedWith)
	}
	if subUser.AccessToken.Value != "sub-access-new" || subUser.RefreshToken.Value != "sub-refresh-new" {
		t.Fatalf("subscriber tokens were not updated in memory")
	}
	if broadcaster.AccessToken.Value != "bc-access" || broadcaster.RefreshToken.Value != "bc-refresh" {
		t.Fatalf("broadcaster tokens must not be touched")
	}

	subUser.UID = "not-subbed"
	notSubbed, err := client.CheckUserSubscription(t.Context(), subUser, broadcaster)
	if err != nil {
		t.Fatalf("404 should not error: %v", err)
	}
	if notSubbed != nil {
		t.Fatalf("expected nil subscription for 404, got %+v", notSubbed)
	}

	selfOK, err := client.IsUserSubscribed(t.Context(), broadcaster, ch)
	if err != nil || !selfOK {
		t.Fatalf("self check got ok=%v err=%v, want true, nil", selfOK, err)
	}
}

func TestGetBroadcasterSubscriptionsBatchesAndRefreshes(t *testing.T) {
	var batchSizes []int
	var refreshed atomic.Int32
	shouldFailRefresh := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			if shouldFailRefresh {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			refreshed.Add(1)
			_, _ = w.Write([]byte(`{"access_token":"bc-new","refresh_token":"bc-ref-new","expires_in":14400}`))
		case "/helix/subscriptions":
			if r.Header.Get("Authorization") == "Bearer bc-old" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if after := r.URL.Query().Get("after"); after != "" {
				t.Errorf("unexpected pagination cursor %q with user_id filter", after)
			}
			ids := r.URL.Query()["user_id"]
			batchSizes = append(batchSizes, len(ids))

			type sub struct {
				BroadcasterID string `json:"broadcaster_id"`
				UserID        string `json:"user_id"`
				Tier          string `json:"tier"`
			}
			var resp struct {
				Data []sub `json:"data"`
			}

			mockTiers := map[string]string{
				"u000": "1000",
				"u099": "3000",
				"u204": "2000",
			}
			for _, id := range ids {
				if tier, ok := mockTiers[id]; ok {
					resp.Data = append(resp.Data, sub{BroadcasterID: "100", UserID: id, Tier: tier})
				}
			}
			_ = json.NewEncoder(w).Encode(resp)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL+"/oauth2", srv.URL+"/helix")
	broadcaster := &models.TwitchUser{
		UID:          "100",
		AccessToken:  new(crypt.NewEncrypted("bc-old")),
		RefreshToken: new(crypt.NewEncrypted("bc-ref-old")),
	}

	userIDs := make([]string, 0, 207)
	for i := range 205 {
		userIDs = append(userIDs, fmt.Sprintf("u%03d", i))
	}
	userIDs = append(userIDs, "u000", "  ")

	subs, err := client.GetBroadcasterSubscriptions(t.Context(), broadcaster, userIDs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(batchSizes, []int{100, 100, 5}) {
		t.Fatalf("batchSizes = %v, want [100 100 5]", batchSizes)
	}
	if refreshed.Load() != 1 {
		t.Fatalf("expected exactly 1 token refresh, got %d", refreshed.Load())
	}
	if len(subs) != 3 {
		t.Fatalf("got %d subs, want 3: %+v", len(subs), subs)
	}
	if subs["u000"].Tier != "1000" || subs["u099"].Tier != "3000" || subs["u204"].Tier != "2000" {
		t.Fatalf("unexpected tiers: %+v", subs)
	}

	ch := &models.Channel{
		Owner:      broadcaster,
		ValidPlans: &db.JSON[[]models.SubTier]{V: []models.SubTier{models.SubTier2, models.SubTier3}},
	}
	checks, err := client.CheckChannelSubscriptions(t.Context(), ch, []string{"u000", "u099", "u204", "u001"})
	if err != nil {
		t.Fatalf("CheckChannelSubscriptions: %v", err)
	}
	if checks["u000"] || !checks["u099"] || !checks["u204"] || checks["u001"] {
		t.Fatalf("unexpected checks: %+v", checks)
	}

	if _, err := client.CheckChannelSubscriptions(t.Context(), &models.Channel{}, []string{"u001"}); !errors.Is(err, twitch.ErrMissingChannelOwner) {
		t.Fatalf("missing owner err = %v, want ErrMissingChannelOwner", err)
	}

	shouldFailRefresh = true
	broadcaster.AccessToken = new(crypt.NewEncrypted("bc-old"))
	_, err = client.GetBroadcasterSubscriptions(t.Context(), broadcaster, []string{"u001"})
	if !errors.Is(err, twitch.ErrTokenRefreshFailed) {
		t.Fatalf("got err=%v, want ErrTokenRefreshFailed", err)
	}
	if !strings.Contains(err.Error(), "refresh") {
		t.Errorf("expected refresh context in error: %v", err)
	}
}

func TestCheckUserSubscriptionNilBroadcasterAndSingleflightRefresh(t *testing.T) {
	var refreshCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			refreshCalls.Add(1)
			time.Sleep(30 * time.Millisecond)
			_, _ = w.Write([]byte(`{"access_token":"sf-tw-new","refresh_token":"sf-tw-ref-new","expires_in":14400}`))
		case "/helix/subscriptions/user":
			if r.Header.Get("Authorization") != "Bearer sf-tw-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"broadcaster_id":"100","broadcaster_name":"Host","tier":"1000"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL+"/oauth2", srv.URL+"/helix")
	sub := &models.TwitchUser{ID: 1, UID: "200", AccessToken: new(crypt.NewEncrypted("old"))}

	if _, err := client.CheckUserSubscription(t.Context(), sub, nil); !errors.Is(err, twitch.ErrMissingChannelOwner) {
		t.Fatalf("nil broadcaster got err=%v, want ErrMissingChannelOwner", err)
	}

	broadcaster := &models.TwitchUser{ID: 2, UID: "100"}
	const workers = 5
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			u := &models.TwitchUser{
				ID:           99,
				UID:          "200",
				AccessToken:  new(crypt.NewEncrypted("sf-tw-old")),
				RefreshToken: new(crypt.NewEncrypted("sf-tw-ref-old")),
			}
			got, err := client.CheckUserSubscription(t.Context(), u, broadcaster)
			if err != nil {
				t.Errorf("concurrent CheckUserSubscription failed: %v", err)
				return
			}
			if got == nil || got.Tier != "1000" {
				t.Errorf("unexpected subscription: %+v", got)
			}
			if u.AccessToken.Value != "sf-tw-new" || u.RefreshToken.Value != "sf-tw-ref-new" {
				t.Errorf("waiter token not updated: acc=%q ref=%q", u.AccessToken.Value, u.RefreshToken.Value)
			}
		}()
	}
	wg.Wait()

	if got := refreshCalls.Load(); got != 1 {
		t.Fatalf("expected 1 coalesced Twitch refresh call, got %d", got)
	}
}
