package steam

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/yohcop/openid-go"
	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
)

const (
	defaultOpenIDProviderURL = "https://steamcommunity.com/openid"
	defaultAPIBaseURL        = "https://api.steampowered.com"
	nonceTimestampLayout     = "2006-01-02T15:04:05Z"
	nonceMaxAge              = 15 * time.Minute
	nonceMaxSkew             = 5 * time.Minute
	discoveryCacheTTL        = 24 * time.Hour
	discoveryCacheMaxEntries = 1024
)

var (
	defaultClaimedIDPattern = regexp.MustCompile(`^https?://steamcommunity\.com/openid/id/([0-9]{17,20})$`)

	ErrInvalidOpenID   = errors.New("steam: invalid openid assertion")
	ErrProfileNotFound = errors.New("steam: player summary not found")
)

type Config struct {
	APIKey            string
	OpenIDProviderURL string
	OpenIDEndpointURL string
	APIBaseURL        string
	ClaimedIDPattern  *regexp.Regexp
	HTTP              *httpclient.Client
	OpenIDHTTP        *http.Client
	DiscoveryCache    openid.DiscoveryCache
	NonceStore        openid.NonceStore
}

type Client struct {
	apiKey            string
	openIDProviderURL string
	openIDEndpointURL string
	apiBaseURL        string
	claimedIDPattern  *regexp.Regexp
	http              *httpclient.Client
	openidConsumer    *openid.OpenID
	discoveryCache    openid.DiscoveryCache
	nonceStore        openid.NonceStore
}

type PlayerSummary struct {
	SteamID     string `json:"steamid"`
	PersonaName string `json:"personaname"`
	ProfileURL  string `json:"profileurl"`
	AvatarFull  string `json:"avatarfull"`
}

func NewClient(cfg Config) *Client {
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = httpclient.Timeout(15 * time.Second).UserAgent("Sublist/2.0")
	}
	openIDHTTP := cfg.OpenIDHTTP
	if openIDHTTP == nil {
		openIDHTTP = &http.Client{Timeout: 15 * time.Second}
	}
	discoveryCache := cfg.DiscoveryCache
	if discoveryCache == nil {
		discoveryCache = newBoundedDiscoveryCache(discoveryCacheTTL, discoveryCacheMaxEntries)
	}
	claimedPattern := cfg.ClaimedIDPattern
	if claimedPattern == nil {
		claimedPattern = defaultClaimedIDPattern
	}

	providerURL := cmp.Or(strings.TrimRight(cfg.OpenIDProviderURL, "/"), defaultOpenIDProviderURL)
	endpointURL := cmp.Or(strings.TrimSpace(cfg.OpenIDEndpointURL), providerURL+"/login")

	return &Client{
		apiKey:            strings.TrimSpace(cfg.APIKey),
		openIDProviderURL: providerURL,
		openIDEndpointURL: endpointURL,
		apiBaseURL:        cmp.Or(strings.TrimRight(cfg.APIBaseURL, "/"), defaultAPIBaseURL),
		claimedIDPattern:  claimedPattern,
		http:              httpClient,
		openidConsumer:    openid.NewOpenID(openIDHTTP),
		discoveryCache:    discoveryCache,
		nonceStore:        cfg.NonceStore,
	}
}

func (c *Client) AuthURL(returnTo, realm string) (string, error) {
	redirectURL, err := c.openidConsumer.RedirectURL(c.openIDProviderURL, returnTo, realm)

	if err != nil {
		return "", fmt.Errorf("steam: build openid redirect url: %w", err)
	}

	return redirectURL, nil
}

func (c *Client) ValidateCallback(ctx context.Context, fullURL, expectedReturnTo string) (string, error) {
	parsed, err := url.Parse(fullURL)
	if err != nil {
		return "", fmt.Errorf("%w: invalid callback url", ErrInvalidOpenID)
	}

	q := parsed.Query()
	if expectedReturnTo != "" && q.Get("openid.return_to") != expectedReturnTo {
		return "", fmt.Errorf("%w: return_to mismatch", ErrInvalidOpenID)
	}
	// Validate mode, op_endpoint, and claimed_id before invoking Verify so openid-go
	// never fetches attacker-supplied discovery URLs.
	if q.Get("openid.mode") != "id_res" {
		return "", fmt.Errorf("%w: unexpected openid.mode %q", ErrInvalidOpenID, q.Get("openid.mode"))
	}
	if q.Get("openid.op_endpoint") != c.openIDEndpointURL {
		return "", fmt.Errorf("%w: unexpected op_endpoint %q", ErrInvalidOpenID, q.Get("openid.op_endpoint"))
	}
	if !c.claimedIDPattern.MatchString(q.Get("openid.claimed_id")) {
		return "", fmt.Errorf("%w: unexpected claimed id %q", ErrInvalidOpenID, q.Get("openid.claimed_id"))
	}

	nonceStore := c.nonceStore
	if nonceStore == nil {
		nonceStore = &cacheNonceStore{ctx: ctx}
	}

	claimedID, err := c.openidConsumer.Verify(fullURL, c.discoveryCache, nonceStore)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidOpenID, err)
	}

	matches := c.claimedIDPattern.FindStringSubmatch(claimedID)
	if len(matches) != 2 {
		return "", fmt.Errorf("%w: unexpected claimed id %q", ErrInvalidOpenID, claimedID)
	}

	return matches[1], nil
}

func (c *Client) PlayerSummary(ctx context.Context, steamID string) (*PlayerSummary, error) {
	trimmed := strings.TrimSpace(steamID)
	if trimmed == "" {
		return nil, ErrProfileNotFound
	}

	endpoint := c.apiBaseURL + "/ISteamUser/GetPlayerSummaries/v0002/"
	res, err := c.http.
		AcceptJSON().
		Query(url.Values{
			"key":      {c.apiKey},
			"steamids": {trimmed},
		}).
		Get(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("steam: fetch player summary: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("steam: fetch player summary: %w", err)
	}

	payload, err := res.JSON[struct {
		Response struct {
			Players []PlayerSummary `json:"players"`
		} `json:"response"`
	}]()
	if err != nil {
		return nil, fmt.Errorf("steam: decode player summary: %w", err)
	}
	if len(payload.Response.Players) == 0 {
		return nil, ErrProfileNotFound
	}

	player := payload.Response.Players[0]
	return &player, nil
}

// cacheNonceStore persists seen OpenID 2.0 nonces in Laravel's configured cache store
// (Redis in production, memory in tests) so replay protection works across replicas.
type cacheNonceStore struct {
	ctx context.Context
}

func (s *cacheNonceStore) Accept(endpoint, nonce string) error {
	if len(nonce) < len(nonceTimestampLayout) {
		return errors.New("openid nonce too short")
	}

	ts, err := time.Parse(nonceTimestampLayout, nonce[:len(nonceTimestampLayout)])
	if err != nil {
		return fmt.Errorf("invalid openid nonce timestamp: %w", err)
	}

	now := time.Now().UTC()
	if ts.Before(now.Add(-nonceMaxAge)) {
		return errors.New("openid nonce expired")
	}
	if ts.After(now.Add(nonceMaxSkew)) {
		return errors.New("openid nonce timestamp is in the future")
	}

	sum := sha256.Sum256([]byte(endpoint + "\x00" + nonce))
	key := "steam:openid:nonce:" + hex.EncodeToString(sum[:])

	added, err := cache.Add(s.ctx, key, true, nonceMaxAge+nonceMaxSkew)
	if err != nil {
		return fmt.Errorf("store openid nonce: %w", err)
	}
	if !added {
		return errors.New("openid nonce already used")
	}

	return nil
}

type discoveryCacheEntry struct {
	info      openid.DiscoveredInfo
	expiresAt time.Time
}

// boundedDiscoveryCache prevents unbounded memory growth from openid-go's
// default SimpleDiscoveryCache by expiring entries and capping map size.
type boundedDiscoveryCache struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxEntries int
	entries    map[string]discoveryCacheEntry
}

func newBoundedDiscoveryCache(ttl time.Duration, maxEntries int) *boundedDiscoveryCache {
	return &boundedDiscoveryCache{
		ttl:        ttl,
		maxEntries: maxEntries,
		entries:    make(map[string]discoveryCacheEntry),
	}
}

func (c *boundedDiscoveryCache) Put(id string, info openid.DiscoveredInfo) {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= c.maxEntries {
		for k, v := range c.entries {
			if !v.expiresAt.After(now) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= c.maxEntries {
			clear(c.entries)
		}
	}

	c.entries[id] = discoveryCacheEntry{
		info:      info,
		expiresAt: now.Add(c.ttl),
	}
}

func (c *boundedDiscoveryCache) Get(id string) openid.DiscoveredInfo {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[id]
	if !ok {
		return nil
	}
	if !entry.expiresAt.After(now) {
		delete(c.entries, id)
		return nil
	}
	return entry.info
}
