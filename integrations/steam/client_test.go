package steam_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yohcop/openid-go"
	"go.laravel.com/httpclient"

	"app/integrations/steam"
)

func newMockOpenIDServer(t *testing.T, isValid *bool) *httptest.Server {
	t.Helper()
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
			_ = r.ParseForm()
			if r.PostForm.Get("openid.mode") != "check_authentication" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			if *isValid {
				_, _ = w.Write([]byte("ns:http://specs.openid.net/auth/2.0\nis_valid:true\n"))
			} else {
				_, _ = w.Write([]byte("ns:http://specs.openid.net/auth/2.0\nis_valid:false\n"))
			}
		case r.URL.Path == "/ISteamUser/GetPlayerSummaries/v0002/":
			if r.URL.Query().Get("key") != "steam-test-key" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("steamids") == "76561198000000001" {
				_, _ = w.Write([]byte(`{"response":{"players":[{"steamid":"76561198000000001","personaname":"GoryMoon","profileurl":"https://steamcommunity.com/id/gorymoon/","avatarfull":"https://avatars.example/gory.jpg"}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"response":{"players":[]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func validCallbackURL(opBaseURL, returnTo, steamID, nonceSuffix string) string {
	claimed := opBaseURL + "/openid/id/" + steamID
	nonce := time.Now().UTC().Format("2006-01-02T15:04:05Z") + nonceSuffix
	q := url.Values{
		"openid.ns":             {"http://specs.openid.net/auth/2.0"},
		"openid.mode":           {"id_res"},
		"openid.op_endpoint":    {opBaseURL + "/openid/login"},
		"openid.claimed_id":     {claimed},
		"openid.identity":       {claimed},
		"openid.return_to":      {returnTo},
		"openid.response_nonce": {nonce},
		"openid.assoc_handle":   {"123456"},
		"openid.signed":         {"signed,op_endpoint,claimed_id,identity,return_to,response_nonce,assoc_handle"},
		"openid.sig":            {"abc123"},
	}
	return returnTo + "?" + q.Encode()
}

func TestAuthURLAndValidateCallbackWithReplayProtection(t *testing.T) {
	isValid := true
	srv := newMockOpenIDServer(t, &isValid)

	pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(srv.URL) + `/openid/id/([0-9]{17,20})$`)
	client := steam.NewClient(steam.Config{
		OpenIDProviderURL: srv.URL + "/openid",
		ClaimedIDPattern:  pattern,
		NonceStore:        openid.NewSimpleNonceStore(),
		HTTP:              httpclient.New(httpclient.Options{}),
	})

	const returnTo = "http://localhost:8000/auth/steam/callback"
	const realm = "http://localhost:8000/"
	const steamID = "76561198000000001"

	authURL, err := client.AuthURL(returnTo, realm)
	if err != nil {
		t.Fatalf("AuthURL error: %v", err)
	}
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse AuthURL: %v", err)
	}
	if parsed.Query().Get("openid.mode") != "checkid_setup" {
		t.Errorf("openid.mode = %q, want checkid_setup", parsed.Query().Get("openid.mode"))
	}
	if parsed.Query().Get("openid.return_to") != returnTo {
		t.Errorf("openid.return_to = %q, want %q", parsed.Query().Get("openid.return_to"), returnTo)
	}

	callbackURL := validCallbackURL(srv.URL, returnTo, steamID, "first")
	got, err := client.ValidateCallback(t.Context(), callbackURL, returnTo)
	if err != nil {
		t.Fatalf("ValidateCallback error: %v", err)
	}
	if got != steamID {
		t.Fatalf("got steamID=%q, want %q", got, steamID)
	}

	// Replaying the exact same nonce must fail.
	if _, err := client.ValidateCallback(t.Context(), callbackURL, returnTo); !errors.Is(err, steam.ErrInvalidOpenID) {
		t.Fatalf("replay got err=%v, want ErrInvalidOpenID", err)
	}

	// Upstream is_valid:false must fail.
	isValid = false
	badURL := validCallbackURL(srv.URL, returnTo, steamID, "invalid")
	if _, err := client.ValidateCallback(t.Context(), badURL, returnTo); !errors.Is(err, steam.ErrInvalidOpenID) {
		t.Fatalf("is_valid:false got err=%v, want ErrInvalidOpenID", err)
	}
	isValid = true

	// Mismatched expectedReturnTo must fail.
	mismatchURL := validCallbackURL(srv.URL, "http://evil.example/cb", steamID, "mismatch")
	if _, err := client.ValidateCallback(t.Context(), mismatchURL, returnTo); !errors.Is(err, steam.ErrInvalidOpenID) {
		t.Fatalf("return_to mismatch got err=%v, want ErrInvalidOpenID", err)
	}
}

func TestPlayerSummary(t *testing.T) {
	isValid := true
	srv := newMockOpenIDServer(t, &isValid)

	client := steam.NewClient(steam.Config{
		APIKey:     "steam-test-key",
		APIBaseURL: srv.URL,
		HTTP:       httpclient.New(httpclient.Options{}),
	})

	p, err := client.PlayerSummary(t.Context(), "76561198000000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.SteamID != "76561198000000001" || p.PersonaName != "GoryMoon" || p.ProfileURL != "https://steamcommunity.com/id/gorymoon/" {
		t.Fatalf("unexpected player summary: %+v", p)
	}

	if _, err := client.PlayerSummary(t.Context(), "76561198000000099"); !errors.Is(err, steam.ErrProfileNotFound) {
		t.Errorf("empty players: got %v, want ErrProfileNotFound", err)
	}

	noKey := steam.NewClient(steam.Config{
		APIBaseURL: srv.URL,
		HTTP:       httpclient.New(httpclient.Options{}),
	})
	if _, err := noKey.PlayerSummary(t.Context(), "76561198000000001"); err == nil {
		t.Error("expected error when APIKey is empty")
	}

	// Empty steamID short-circuits without hitting the upstream API.
	var hits atomic.Int32
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer apiSrv.Close()
	emptyClient := steam.NewClient(steam.Config{
		APIKey:     "steam-test-key",
		APIBaseURL: apiSrv.URL,
		HTTP:       httpclient.New(httpclient.Options{}),
	})
	if _, err := emptyClient.PlayerSummary(t.Context(), "   "); !errors.Is(err, steam.ErrProfileNotFound) {
		t.Errorf("empty steamID got err=%v, want ErrProfileNotFound", err)
	}
	if hits.Load() != 0 {
		t.Errorf("expected 0 HTTP requests for empty steamID, got %d", hits.Load())
	}
}

func TestValidateCallbackRejectsAttackerAssertionBeforeOutboundHTTP(t *testing.T) {
	var attackerHits atomic.Int32
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attackerHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer attacker.Close()

	var providerHits atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer provider.Close()

	const returnTo = "http://localhost:8000/auth/steam/callback"
	const steamID = "76561198000000001"
	client := steam.NewClient(steam.Config{
		OpenIDProviderURL: provider.URL + "/openid",
		ClaimedIDPattern:  regexp.MustCompile(`^` + regexp.QuoteMeta(provider.URL) + `/openid/id/([0-9]{17,20})$`),
		NonceStore:        openid.NewSimpleNonceStore(),
		HTTP:              httpclient.New(httpclient.Options{}),
	})

	// 1. Non-id_res mode rejected.
	nonce := time.Now().UTC().Format("2006-01-02T15:04:05Z") + "mode1"
	q := url.Values{
		"openid.mode":           {"cancel"},
		"openid.op_endpoint":    {provider.URL + "/openid/login"},
		"openid.claimed_id":     {provider.URL + "/openid/id/" + steamID},
		"openid.return_to":      {returnTo},
		"openid.response_nonce": {nonce},
	}
	if _, err := client.ValidateCallback(t.Context(), returnTo+"?"+q.Encode(), returnTo); !errors.Is(err, steam.ErrInvalidOpenID) {
		t.Errorf("cancel mode got err=%v, want ErrInvalidOpenID", err)
	}

	// 2. Attacker op_endpoint rejected before any HTTP call.
	q.Set("openid.mode", "id_res")
	q.Set("openid.op_endpoint", attacker.URL+"/openid/login")
	if _, err := client.ValidateCallback(t.Context(), returnTo+"?"+q.Encode(), returnTo); !errors.Is(err, steam.ErrInvalidOpenID) {
		t.Errorf("attacker op_endpoint got err=%v, want ErrInvalidOpenID", err)
	}

	// 3. Attacker claimed_id rejected before any HTTP discovery call.
	q.Set("openid.op_endpoint", provider.URL+"/openid/login")
	q.Set("openid.claimed_id", attacker.URL+"/openid/id/"+steamID)
	if _, err := client.ValidateCallback(t.Context(), returnTo+"?"+q.Encode(), returnTo); !errors.Is(err, steam.ErrInvalidOpenID) {
		t.Errorf("attacker claimed_id got err=%v, want ErrInvalidOpenID", err)
	}

	if attackerHits.Load() != 0 || providerHits.Load() != 0 {
		t.Errorf("expected 0 outbound HTTP calls, got attacker=%d provider=%d", attackerHits.Load(), providerHits.Load())
	}
}
