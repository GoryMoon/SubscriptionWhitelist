package mojang

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/httpclient"

	"app/support/sliceutil"
)

const (
	defaultAPIBaseURL     = "https://api.mojang.com"
	defaultSessionBaseURL = "https://sessionserver.mojang.com"

	// MaxBatchSize is the maximum number of usernames Mojang accepts per POST /profiles/minecraft call.
	MaxBatchSize = 10
)

var (
	ErrNotFound    = errors.New("mojang: profile not found")
	ErrRateLimited = errors.New("mojang: rate limited")
)

type Config struct {
	APIBaseURL     string
	SessionBaseURL string
	HTTP           *httpclient.Client
}

type Client struct {
	apiBaseURL     string
	sessionBaseURL string
	http           *httpclient.Client
}

type Profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewClient(cfg Config) *Client {
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = httpclient.Timeout(15 * time.Second).UserAgent("Sublist/2.0")
	}

	return &Client{
		apiBaseURL:     cmp.Or(strings.TrimRight(cfg.APIBaseURL, "/"), defaultAPIBaseURL),
		sessionBaseURL: cmp.Or(strings.TrimRight(cfg.SessionBaseURL, "/"), defaultSessionBaseURL),
		http:           httpClient,
	}
}

// NormalizeUUID parses undashed (32-char) or hyphenated (36-char) Mojang UUIDs
// and returns the canonical lowercase 36-char hyphenated representation.
func NormalizeUUID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if parsed, err := uuid.Parse(trimmed); err == nil {
		return parsed.String()
	}
	return strings.ToLower(trimmed)
}

func (c *Client) ProfileByUsername(ctx context.Context, username string) (*Profile, error) {
	name := strings.TrimSpace(username)
	if name == "" {
		return nil, ErrNotFound
	}

	endpoint := c.apiBaseURL + "/users/profiles/minecraft/" + url.PathEscape(name)
	res, err := c.http.AcceptJSON().Get(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("mojang: lookup username %q: %w", name, err)
	}

	return decodeProfileResponse(res, name)
}

func (c *Client) ProfilesByUsernames(ctx context.Context, usernames []string) ([]Profile, error) {
	deduped := sliceutil.UniqueStringsFold(usernames)

	if len(deduped) == 0 {
		return []Profile{}, nil
	}

	// Fetch the UUIDs from the usernames in batches
	results := make([]Profile, 0, len(deduped))
	endpoint := c.apiBaseURL + "/profiles/minecraft"

	for start := 0; start < len(deduped); start += MaxBatchSize {
		end := min(start+MaxBatchSize, len(deduped))
		chunk := deduped[start:end]

		res, err := c.http.AcceptJSON().JSON(chunk).Post(ctx, endpoint)
		if err != nil {
			return results, fmt.Errorf("mojang: batch lookup: %w", err)
		}

		if res.Status == http.StatusNoContent {
			continue
		}
		if res.Status == http.StatusTooManyRequests {
			return results, ErrRateLimited
		}
		if !res.Successful() {
			return results, fmt.Errorf("mojang: batch lookup returned HTTP %d: %s", res.Status, res.Text())
		}

		profiles, err := res.JSON[[]Profile]()
		if err != nil {
			return results, fmt.Errorf("mojang: decode batch response: %w", err)
		}

		for _, p := range profiles {
			p.ID = NormalizeUUID(p.ID)
			results = append(results, p)
		}
	}

	return results, nil
}

// ProfileByUUID fetches the current profile (including latest username) from the
// sessionserver endpoint, replacing the retired /user/profiles/{uuid}/names API.
func (c *Client) ProfileByUUID(ctx context.Context, id string) (*Profile, error) {
	clean := undashedUUID(id)
	if clean == "" {
		return nil, ErrNotFound
	}

	endpoint := c.sessionBaseURL + "/session/minecraft/profile/" + url.PathEscape(clean)
	res, err := c.http.AcceptJSON().Get(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("mojang: lookup uuid %q: %w", clean, err)
	}

	return decodeProfileResponse(res, clean)
}

func decodeProfileResponse(res *httpclient.Response, target string) (*Profile, error) {
	switch res.Status {
	case http.StatusNoContent, http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusTooManyRequests:
		return nil, ErrRateLimited
	}
	if !res.Successful() {
		return nil, fmt.Errorf("mojang: lookup %q returned HTTP %d: %s", target, res.Status, res.Text())
	}

	profile, err := res.JSON[Profile]()
	if err != nil {
		return nil, fmt.Errorf("mojang: decode profile %q: %w", target, err)
	}
	profile.ID = NormalizeUUID(profile.ID)

	return &profile, nil
}

func undashedUUID(raw string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""))
}
