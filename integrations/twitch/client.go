package twitch

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nicklaw5/helix/v2"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/sync/singleflight"

	"app/models"
)

// DefaultScopes are requested on standard Twitch login. Moderator-specific scopes
// (moderation:read, user:read:moderated_channels) are requested incrementally later.
var DefaultScopes = []string{
	"channel:read:subscriptions",
	"user:read:subscriptions",
}

var (
	ErrUnauthorized        = errors.New("twitch: unauthorized")
	ErrMissingToken        = errors.New("twitch: missing access token")
	ErrMissingRefreshToken = errors.New("twitch: missing refresh token")
	ErrTokenRefreshFailed  = errors.New("twitch: failed to refresh access token")
	ErrMissingChannelOwner = errors.New("twitch: channel has no owner")
)

type Config struct {
	ClientID     string
	ClientSecret string
	OAuthBaseURL string
	HelixBaseURL string
	HTTPClient   *http.Client
	PersistToken func(ctx context.Context, user *models.TwitchUser, tok *TokenResponse) error
}

type Client struct {
	clientID     string
	clientSecret string
	oauthBaseURL string
	helixBaseURL string
	httpClient   *http.Client
	persistToken func(ctx context.Context, user *models.TwitchUser, tok *TokenResponse) error
	refreshGroup singleflight.Group
}

type TokenResponse struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresIn    int      `json:"expires_in"`
	Scopes       []string `json:"scopes"`
}

type User struct {
	ID              string `json:"id"`
	Login           string `json:"login"`
	DisplayName     string `json:"display_name"`
	BroadcasterType string `json:"broadcaster_type"`
	ProfileImageURL string `json:"profile_image_url"`
}

func NewClient(cfg Config) *Client {
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	oauthBase := cmp.Or(strings.TrimRight(cfg.OAuthBaseURL, "/"), helix.AuthBaseURL)
	helixBase := cmp.Or(strings.TrimRight(cfg.HelixBaseURL, "/"), helix.DefaultAPIBaseURL)

	if oauthBase != helix.AuthBaseURL {
		cloned := *httpClient
		base := cloned.Transport
		if base == nil {
			base = http.DefaultTransport
		}
		cloned.Transport = &prefixRewriteTransport{
			from: helix.AuthBaseURL,
			to:   oauthBase,
			base: base,
		}
		httpClient = &cloned
	}

	persistToken := cfg.PersistToken
	if persistToken == nil {
		persistToken = persistTwitchToken
	}

	return &Client{
		clientID:     strings.TrimSpace(cfg.ClientID),
		clientSecret: strings.TrimSpace(cfg.ClientSecret),
		oauthBaseURL: oauthBase,
		helixBaseURL: helixBase,
		httpClient:   httpClient,
		persistToken: persistToken,
	}
}

func (c *Client) AuthorizeURL(state, redirectURI string, scopes []string) (string, error) {
	if len(scopes) == 0 {
		scopes = DefaultScopes
	}

	hc, err := c.newHelixClient(context.Background(), "", redirectURI)
	if err != nil {
		return "", fmt.Errorf("twitch: initialize helix client: %w", err)
	}

	authURL := hc.GetAuthorizationURL(&helix.AuthorizationURLParams{
		ResponseType: "code",
		Scopes:       scopes,
		State:        state,
	})
	if c.oauthBaseURL != helix.AuthBaseURL {
		authURL = strings.Replace(authURL, helix.AuthBaseURL, c.oauthBaseURL, 1)
	}

	return authURL, nil
}

func (c *Client) ExchangeCode(ctx context.Context, code, redirectURI string) (*TokenResponse, error) {
	hc, err := c.newHelixClient(ctx, "", redirectURI)
	if err != nil {
		return nil, fmt.Errorf("twitch: initialize helix client: %w", err)
	}

	resp, err := hc.RequestUserAccessToken(code)
	if err != nil {
		return nil, fmt.Errorf("twitch: exchange code: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("twitch: exchange code returned HTTP %d: %s", resp.StatusCode, resp.ErrorMessage)
	}
	if resp.Data.AccessToken == "" {
		return nil, errors.New("twitch: exchange code response missing access_token")
	}

	scopes := resp.Data.Scopes
	if scopes == nil {
		scopes = []string{}
	}

	return &TokenResponse{
		AccessToken:  resp.Data.AccessToken,
		RefreshToken: resp.Data.RefreshToken,
		ExpiresIn:    resp.Data.ExpiresIn,
		Scopes:       scopes,
	}, nil
}

func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, ErrMissingRefreshToken
	}

	hc, err := c.newHelixClient(ctx, "", "")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTokenRefreshFailed, err)
	}

	resp, err := hc.RefreshUserAccessToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTokenRefreshFailed, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: HTTP %d: %s", ErrTokenRefreshFailed, resp.StatusCode, resp.ErrorMessage)
	}
	if resp.Data.AccessToken == "" {
		return nil, fmt.Errorf("%w: response missing access_token", ErrTokenRefreshFailed)
	}

	scopes := resp.Data.Scopes
	if scopes == nil {
		scopes = []string{}
	}

	return &TokenResponse{
		AccessToken:  resp.Data.AccessToken,
		RefreshToken: resp.Data.RefreshToken,
		ExpiresIn:    resp.Data.ExpiresIn,
		Scopes:       scopes,
	}, nil
}

func (c *Client) RevokeToken(ctx context.Context, accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return nil
	}

	hc, err := c.newHelixClient(ctx, "", "")
	if err != nil {
		return fmt.Errorf("twitch: initialize helix client: %w", err)
	}

	resp, err := hc.RevokeUserAccessToken(accessToken)
	if err != nil {
		return fmt.Errorf("twitch: revoke token: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("twitch: revoke token returned HTTP %d: %s", resp.StatusCode, resp.ErrorMessage)
	}

	return nil
}

func (c *Client) CurrentUser(ctx context.Context, accessToken string) (*User, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, ErrMissingToken
	}

	hc, err := c.newHelixClient(ctx, accessToken, "")
	if err != nil {
		return nil, fmt.Errorf("twitch: initialize helix client: %w", err)
	}

	resp, err := hc.GetUsers(&helix.UsersParams{})
	if err != nil {
		return nil, fmt.Errorf("twitch: fetch current user: %w", err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("twitch: fetch current user returned HTTP %d: %s", resp.StatusCode, resp.ErrorMessage)
	}
	if len(resp.Data.Users) == 0 {
		return nil, errors.New("twitch: current user response was empty")
	}

	u := resp.Data.Users[0]
	return &User{
		ID:              u.ID,
		Login:           u.Login,
		DisplayName:     u.DisplayName,
		BroadcasterType: u.BroadcasterType,
		ProfileImageURL: u.ProfileImageURL,
	}, nil
}

// newHelixClient builds a lightweight per-operation helix.Client sharing the pooled
// http.Client so concurrent calls with different user tokens stay race-free.
func (c *Client) newHelixClient(ctx context.Context, accessToken, redirectURI string) (*helix.Client, error) {
	return helix.NewClientWithContext(ctx, &helix.Options{
		ClientID:        c.clientID,
		ClientSecret:    c.clientSecret,
		RedirectURI:     strings.TrimSpace(redirectURI),
		UserAccessToken: accessToken,
		UserAgent:       "Sublist/2.0",
		APIBaseURL:      c.helixBaseURL,
		HTTPClient:      c.httpClient,
	})
}

type refreshResult struct {
	tok    *TokenResponse
	leader *models.TwitchUser
}

func (c *Client) refreshUserToken(ctx context.Context, user *models.TwitchUser) error {
	if user == nil || user.RefreshToken == nil || strings.TrimSpace(user.RefreshToken.Value) == "" {
		return ErrMissingRefreshToken
	}

	doRefresh := func(workCtx context.Context) (*TokenResponse, error) {
		tok, err := c.RefreshToken(workCtx, user.RefreshToken.Value)
		if err != nil {
			return nil, err
		}

		if err := c.persistToken(workCtx, user, tok); err != nil {
			return nil, err
		}

		return tok, nil
	}

	if user.ID == 0 {
		_, err := doRefresh(ctx)
		return err
	}

	key := fmt.Sprintf("twitch:%d", user.ID)
	v, err, shared := c.refreshGroup.Do(key, func() (any, error) {
		workCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()

		tok, err := doRefresh(workCtx)
		if err != nil {
			return nil, err
		}
		return &refreshResult{tok: tok, leader: user}, nil
	})
	if err != nil {
		return err
	}

	if shared {
		if res, ok := v.(*refreshResult); ok && res != nil && res.tok != nil && res.leader != user {
			user.AccessToken = new(crypt.NewEncrypted(res.tok.AccessToken))
			if res.tok.RefreshToken != "" {
				user.RefreshToken = new(crypt.NewEncrypted(res.tok.RefreshToken))
			}
		}
	}

	return nil
}

func persistTwitchToken(ctx context.Context, user *models.TwitchUser, tok *TokenResponse) error {
	values := db.Values{"access_token": tok.AccessToken}
	if tok.RefreshToken != "" {
		values["refresh_token"] = tok.RefreshToken
	}
	if err := model.Update(ctx, user, values); err != nil {
		return fmt.Errorf("twitch: persist refreshed token for user %d: %w", user.ID, err)
	}
	return nil
}

func (c *Client) withTokenRefresh(ctx context.Context, tokenOwner *models.TwitchUser, call func(hc *helix.Client) (int, error)) error {
	if tokenOwner == nil || tokenOwner.AccessToken == nil || strings.TrimSpace(tokenOwner.AccessToken.Value) == "" {
		return ErrMissingToken
	}

	for attempt := range 2 {
		hc, err := c.newHelixClient(ctx, tokenOwner.AccessToken.Value, "")
		if err != nil {
			return fmt.Errorf("twitch: initialize helix client: %w", err)
		}

		status, err := call(hc)
		if err != nil {
			return err
		}
		if status == http.StatusUnauthorized {
			if attempt == 0 {
				if err := c.refreshUserToken(ctx, tokenOwner); err != nil {
					return err
				}
				continue
			}
			return ErrUnauthorized
		}
		return nil
	}

	return ErrUnauthorized
}

// prefixRewriteTransport redirects helix/v2's package-level AuthBaseURL calls
// without mutating helix.AuthBaseURL globally, keeping parallel tests isolated.
type prefixRewriteTransport struct {
	from string
	to   string
	base http.RoundTripper
}

func (t *prefixRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	full := req.URL.String()
	if rest, ok := strings.CutPrefix(full, t.from); ok {
		parsed, err := url.Parse(t.to + rest)
		if err != nil {
			return nil, err
		}
		cloned := req.Clone(req.Context())
		cloned.URL = parsed
		cloned.Host = parsed.Host
		return t.base.RoundTrip(cloned)
	}
	return t.base.RoundTrip(req)
}
