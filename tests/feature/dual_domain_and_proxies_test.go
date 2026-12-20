package feature_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/services"
	"app/tests"
)

func TestLegacyDomainServesAPIAndHealthDirectlyAndRedirectsWebUI(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"PRIMARY_DOMAIN": "sublist.gorymoon.se",
		"LEGACY_DOMAIN":  "whitelist.gorymoon.se",
	}))
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	directPaths := []string{
		"/api/" + sqid + "/csv",
		"/list/" + sqid + "/csv",
		"/health",
		"/health/ready",
	}
	for _, path := range directPaths {
		req := httptest.NewRequest(http.MethodGet, "https://whitelist.gorymoon.se"+path, nil)
		req.Host = "whitelist.gorymoon.se"
		client.Do(req).AssertOK()
	}

	redirectCases := []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodGet, "/", "https://sublist.gorymoon.se/"},
		{http.MethodGet, "/channel/gorymoon?foo=bar&baz=1", "https://sublist.gorymoon.se/channel/gorymoon?foo=bar&baz=1"},
		{http.MethodHead, "/channel/gorymoon?ref=old", "https://sublist.gorymoon.se/channel/gorymoon?ref=old"},
	}
	for _, tc := range redirectCases {
		req := httptest.NewRequest(tc.method, "https://whitelist.gorymoon.se"+tc.path, nil)
		req.Host = "whitelist.gorymoon.se"
		res := client.Do(req).AssertStatus(http.StatusMovedPermanently)
		if got := res.Header.Get("Location"); got != tc.want {
			t.Errorf("%s %s Location = %q, want %q", tc.method, tc.path, got, tc.want)
		}
	}

	// Primary domain serves "/" normally.
	primaryReq := httptest.NewRequest(http.MethodGet, "https://sublist.gorymoon.se/", nil)
	primaryReq.Host = "sublist.gorymoon.se"
	client.Do(primaryReq).AssertOK()
}

func TestTrustedProxiesPreventXForwardedForSpoofing(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"TRUSTED_PROXIES": "10.0.0.0/8",
	}))
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Untrusted peer spoofing different X-Forwarded-For IPs must share the real peer IP bucket.
	for i := range 60 {
		req := httptest.NewRequest(http.MethodGet, "/api/"+sqid+"/csv", nil)
		req.RemoteAddr = "198.51.100.77:5555"
		req.Header.Set("X-Forwarded-For", "203.0.113."+strconv.Itoa(i+1))
		client.Do(req).AssertOK()
	}
	spoofed := httptest.NewRequest(http.MethodGet, "/api/"+sqid+"/csv", nil)
	spoofed.RemoteAddr = "198.51.100.77:5555"
	spoofed.Header.Set("X-Forwarded-For", "203.0.113.99")
	client.Do(spoofed).AssertTooManyRequests()

	// Trusted proxy peer honors X-Forwarded-For per client IP.
	for range 60 {
		req := httptest.NewRequest(http.MethodGet, "/api/"+sqid+"/csv", nil)
		req.RemoteAddr = "10.1.2.3:8080"
		req.Header.Set("X-Forwarded-For", "192.0.2.10")
		client.Do(req).AssertOK()
	}
	otherClient := httptest.NewRequest(http.MethodGet, "/api/"+sqid+"/csv", nil)
	otherClient.RemoteAddr = "10.1.2.3:8080"
	otherClient.Header.Set("X-Forwarded-For", "192.0.2.11")
	client.Do(otherClient).AssertOK()
}

func TestProductionTrustHostsAllowsConfiguredDomainsAndHealthReady(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":        "production",
		"APP_DEBUG":      "false",
		"APP_URL":        "https://sublist.gorymoon.se",
		"PRIMARY_DOMAIN": "sublist.gorymoon.se",
		"LEGACY_DOMAIN":  "whitelist.gorymoon.se",
	}))
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		host   string
		path   string
		status int
	}{
		{"sublist.gorymoon.se", "/", http.StatusOK},
		{"whitelist.gorymoon.se", "/api/" + sqid + "/csv", http.StatusOK},
		{"evil.example", "/", http.StatusBadRequest},
		{"127.0.0.1:8000", "/", http.StatusBadRequest},
		{"127.0.0.1:8000", "/health", http.StatusOK},
		{"127.0.0.1:8000", "/health/ready", http.StatusOK},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "https://"+tc.host+tc.path, nil)
		req.Host = tc.host
		client.Do(req).AssertStatus(tc.status)
	}
}
