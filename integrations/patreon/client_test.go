package patreon_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/httpclient"

	"app/integrations/patreon"
	"app/models"
	"app/support/patreonfilter"
)

func newTestClient(baseURL string) *patreon.Client {
	return patreon.NewClient(patreon.Config{
		ClientID:     "pat-client-id",
		ClientSecret: "pat-client-secret",
		OAuthBaseURL: baseURL,
		APIBaseURL:   baseURL + "/api/oauth2/v2",
		HTTP:         httpclient.New(httpclient.Options{}),
		PersistToken: func(_ context.Context, user *models.PatreonUser, tok *patreon.TokenResponse) error {
			user.AccessToken = new(crypt.NewEncrypted(tok.AccessToken))
			user.TokenValid = true
			if tok.RefreshToken != "" {
				user.RefreshToken = new(crypt.NewEncrypted(tok.RefreshToken))
			}
			return nil
		},
		MarkTokenInvalid: func(_ context.Context, user *models.PatreonUser) {
			if user != nil {
				user.TokenValid = false
			}
		},
	})
}

func TestAuthorizeExchangeAndIdentity(t *testing.T) {
	const redirectURI = "http://localhost:8000/auth/patreon/callback"
	var gotRedirectURI string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/oauth2/token":
			_ = r.ParseForm()
			gotRedirectURI = r.PostForm.Get("redirect_uri")
			if r.PostForm.Get("grant_type") != "authorization_code" || r.PostForm.Get("code") != "code-1" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"p-acc-1","refresh_token":"p-ref-1","expires_in":2678400,"scope":"identity campaigns campaigns.members","token_type":"Bearer"}`))
		case "/api/oauth2/v2/identity":
			if r.Header.Get("Authorization") != "Bearer p-acc-1" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":{"id":"pat-99","attributes":{"full_name":"Creator","email":"c@example.com","image_url":null}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)

	authURL := client.AuthorizeURL("st-1", redirectURI, nil)
	parsed, _ := url.Parse(authURL)
	if parsed.Query().Get("scope") != "identity campaigns campaigns.members" {
		t.Errorf("unexpected scope: %q", parsed.Query().Get("scope"))
	}
	if parsed.Query().Get("redirect_uri") != redirectURI {
		t.Errorf("unexpected redirect_uri: %q, want %q", parsed.Query().Get("redirect_uri"), redirectURI)
	}

	tok, err := client.ExchangeCode(t.Context(), "code-1", redirectURI)
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if gotRedirectURI != redirectURI {
		t.Errorf("token exchange redirect_uri = %q, want %q", gotRedirectURI, redirectURI)
	}
	if tok.AccessToken != "p-acc-1" || tok.RefreshToken != "p-ref-1" {
		t.Fatalf("unexpected token: %+v", tok)
	}

	id, err := client.Identity(t.Context(), tok.AccessToken)
	if err != nil {
		t.Fatalf("Identity: %v", err)
	}
	if id.ID != "pat-99" || id.FullName != "Creator" || id.Email != "c@example.com" || id.ImageURL != "" {
		t.Fatalf("unexpected identity: %+v", id)
	}
}

// Regression test for v1 bug #5: PatreonAPI::getEndpoint aborted on -1 instead of retrying after refresh.
func TestPatreonRetriesAfter401RefreshAndPaginates(t *testing.T) {
	refreshCalls := 0
	memberCalls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/oauth2/token":
			refreshCalls++
			_ = r.ParseForm()
			if r.PostForm.Get("refresh_token") != "ref-old" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"acc-new","refresh_token":"ref-new","expires_in":3600}`))
		case "/api/oauth2/v2/campaigns":
			if r.Header.Get("Authorization") != "Bearer acc-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.URL.Query().Get("page[cursor]") == "" {
				_, _ = w.Write([]byte(`{
					"data":[{"id":"camp-1","attributes":{"vanity":"alpha","creation_name":"Alpha","patron_count":10,"url":"https://www.patreon.com/alpha","summary":null,"image_url":"https://img/a.png"},"relationships":{"creator":{"data":{"id":"cr-1"}}}}],
					"included":[{"id":"cr-1","type":"user","attributes":{"thumb_url":"https://img/cr1.png"}}],
					"meta":{"pagination":{"cursors":{"next":"c2"}}}
				}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"data":[{"id":"camp-2","attributes":{"vanity":null,"creation_name":"Beta","patron_count":null,"url":"https://www.patreon.com/beta","summary":"desc","image_url":null},"relationships":{"creator":{"data":null}}}],
				"included":[],
				"meta":{"pagination":{"cursors":{"next":null}}}
			}`))
		case "/api/oauth2/v2/campaigns/camp-1":
			if r.Header.Get("Authorization") != "Bearer acc-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{
				"data":{"id":"camp-1"},
				"included":[
					{"id":"t1","type":"tier","attributes":{"title":"Gold","published":true}},
					{"id":"t2","type":"tier","attributes":{"title":"Draft","published":false}},
					{"id":"t3","type":"tier","attributes":{"title":"Silver","published":true}}
				]
			}`))
		case "/api/oauth2/v2/campaigns/camp-1/members":
			memberCalls++
			if r.Header.Get("Authorization") != "Bearer acc-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.URL.Query().Get("page[cursor]") == "" {
				_, _ = w.Write([]byte(`{
					"data":[{"attributes":{"full_name":"Alice","patron_status":"active_patron","last_charge_status":"Paid","currently_entitled_amount_cents":500,"campaign_lifetime_support_cents":2000},"relationships":{"currently_entitled_tiers":{"data":[{"id":"t1"}]}}}],
					"meta":{"pagination":{"cursors":{"next":"m2"}}}
				}`))
				return
			}
			_, _ = w.Write([]byte(`{
				"data":[{"attributes":{"full_name":"Bob","patron_status":null,"last_charge_status":null,"currently_entitled_amount_cents":null,"campaign_lifetime_support_cents":null},"relationships":{"currently_entitled_tiers":{"data":[]}}}],
				"meta":{"pagination":{"cursors":{"next":null}}}
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)
	user := &models.PatreonUser{
		AccessToken:  new(crypt.NewEncrypted("acc-old")),
		RefreshToken: new(crypt.NewEncrypted("ref-old")),
		TokenValid:   true,
	}

	campaigns, err := client.ListCampaigns(t.Context(), user)
	if err != nil {
		t.Fatalf("ListCampaigns after refresh: %v", err)
	}
	if refreshCalls != 1 {
		t.Fatalf("refreshCalls = %d, want 1", refreshCalls)
	}
	if user.AccessToken.Value != "acc-new" || user.RefreshToken.Value != "ref-new" {
		t.Fatalf("tokens not updated in memory")
	}
	if len(campaigns) != 2 {
		t.Fatalf("got %d campaigns, want 2", len(campaigns))
	}
	if campaigns[0].CreatorImage != "https://img/cr1.png" || campaigns[1].Vanity != "" {
		t.Fatalf("unexpected campaigns: %+v", campaigns)
	}

	tiers, err := client.PublishedTiers(t.Context(), user, "camp-1")
	if err != nil {
		t.Fatalf("PublishedTiers: %v", err)
	}
	if len(tiers) != 2 || tiers[0].ID != "t1" || tiers[1].ID != "t3" {
		t.Fatalf("unexpected published tiers: %+v", tiers)
	}

	members, err := client.ListMembers(t.Context(), user, "camp-1")
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if memberCalls != 2 || len(members) != 2 {
		t.Fatalf("memberCalls=%d len=%d, want 2, 2", memberCalls, len(members))
	}
	if members[0].FullName != "Alice" || !slices.Equal(members[0].TierIDs, []string{"t1"}) {
		t.Fatalf("unexpected member 0: %+v", members[0])
	}
	if members[1].FullName != "Bob" || members[1].PatronStatus != "" {
		t.Fatalf("unexpected member 1: %+v", members[1])
	}
}

func TestFilterMembers(t *testing.T) {
	members := []patreon.Member{
		{FullName: "ActivePaidGold", PatronStatus: "active_patron", LastChargeStatus: "Paid", CurrentlyEntitledCents: 1000, CampaignLifetimeSupportCents: 5000, TierIDs: []string{"gold"}},
		{FullName: "ActiveDeclinedSilver", PatronStatus: "active_patron", LastChargeStatus: "Declined", CurrentlyEntitledCents: 500, CampaignLifetimeSupportCents: 3000, TierIDs: []string{"silver"}},
		{FullName: "FormerPaidLifetime", PatronStatus: "former_patron", LastChargeStatus: "Paid", CurrentlyEntitledCents: 0, CampaignLifetimeSupportCents: 10000, TierIDs: []string{"silver"}},
		{FullName: "NullStatus", PatronStatus: "", LastChargeStatus: "", CurrentlyEntitledCents: 2000, CampaignLifetimeSupportCents: 2000, TierIDs: []string{"gold"}},
	}

	tests := []struct {
		name   string
		filter patreonfilter.Filter
		want   []string
	}{
		{
			name:   "default active only",
			filter: patreonfilter.Filter{MinCents: -1, MaxCents: -1},
			want:   []string{"ActivePaidGold", "ActiveDeclinedSilver"},
		},
		{
			name:   "paid only",
			filter: patreonfilter.Filter{PaidOnly: true, MinCents: -1, MaxCents: -1},
			want:   []string{"ActivePaidGold"},
		},
		{
			name:   "include former",
			filter: patreonfilter.Filter{IncludeFormer: true, MinCents: -1, MaxCents: -1},
			want:   []string{"ActivePaidGold", "ActiveDeclinedSilver", "FormerPaidLifetime"},
		},
		{
			name:   "tier takes precedence over min/max/total",
			filter: patreonfilter.Filter{TierID: "gold", MinCents: 999999, MaxCents: 1000000, LifetimeTotal: true},
			want:   []string{"ActivePaidGold"},
		},
		{
			name:   "min and max current cents",
			filter: patreonfilter.Filter{MinCents: 500, MaxCents: 999},
			want:   []string{"ActiveDeclinedSilver"},
		},
		{
			name:   "min lifetime total with former",
			filter: patreonfilter.Filter{IncludeFormer: true, LifetimeTotal: true, MinCents: 4000, MaxCents: -1},
			want:   []string{"ActivePaidGold", "FormerPaidLifetime"},
		},
		{
			name:   "no matches returns non-nil empty slice",
			filter: patreonfilter.Filter{TierID: "nonexistent", MinCents: -1, MaxCents: -1},
			want:   []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := patreon.FilterMembers(members, tc.filter)
			if got == nil {
				t.Fatal("FilterMembers returned nil, want non-nil slice")
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPatreonRefreshTerminalVsTransientAndSingleflight(t *testing.T) {
	var tokenStatus atomic.Int32
	tokenStatus.Store(http.StatusInternalServerError)
	var refreshCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/oauth2/token":
			refreshCalls.Add(1)
			status := int(tokenStatus.Load())
			if status == http.StatusOK {
				time.Sleep(30 * time.Millisecond)
				_, _ = w.Write([]byte(`{"access_token":"sf-new","refresh_token":"sf-ref-new","expires_in":3600}`))
				return
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
		case "/api/oauth2/v2/campaigns":
			if r.Header.Get("Authorization") != "Bearer sf-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":[],"included":[],"meta":{"pagination":{"cursors":{"next":null}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)
	user := &models.PatreonUser{
		ID:           77,
		AccessToken:  new(crypt.NewEncrypted("old-acc")),
		RefreshToken: new(crypt.NewEncrypted("old-ref")),
		TokenValid:   true,
	}

	// Transient 500 must NOT mark token_valid = false.
	if _, err := client.ListCampaigns(t.Context(), user); err == nil {
		t.Fatal("expected error on 500 refresh")
	}
	if !user.TokenValid {
		t.Fatal("transient 500 refresh must keep token_valid = true")
	}

	// Terminal 400 MUST mark token_valid = false.
	tokenStatus.Store(http.StatusBadRequest)
	if _, err := client.ListCampaigns(t.Context(), user); err == nil {
		t.Fatal("expected error on 400 refresh")
	}
	if user.TokenValid {
		t.Fatal("terminal 400 refresh must set token_valid = false")
	}

	// Concurrent 401s for the same user ID coalesce into a single refresh call.
	tokenStatus.Store(http.StatusOK)
	refreshCalls.Store(0)
	const workers = 5
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			u := &models.PatreonUser{
				ID:           88,
				AccessToken:  new(crypt.NewEncrypted("stale-acc")),
				RefreshToken: new(crypt.NewEncrypted("stale-ref")),
				TokenValid:   true,
			}
			if _, err := client.ListCampaigns(t.Context(), u); err != nil {
				t.Errorf("concurrent ListCampaigns failed: %v", err)
			}
			if u.AccessToken.Value != "sf-new" || u.RefreshToken.Value != "sf-ref-new" {
				t.Errorf("waiter token not updated: acc=%q ref=%q", u.AccessToken.Value, u.RefreshToken.Value)
			}
		}()
	}
	wg.Wait()

	if got := refreshCalls.Load(); got != 1 {
		t.Fatalf("expected 1 coalesced refresh call, got %d", got)
	}
}
