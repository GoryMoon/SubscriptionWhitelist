package patreon

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"

	"app/models"
)

const (
	defaultOAuthBaseURL = "https://www.patreon.com"
	defaultAPIBaseURL   = "https://www.patreon.com/api/oauth2/v2"
)

var DefaultScopes = []string{"identity", "campaigns", "campaigns.members"}

var (
	ErrUnauthorized        = errors.New("patreon: unauthorized")
	ErrMissingToken        = errors.New("patreon: missing access token")
	ErrMissingRefreshToken = errors.New("patreon: missing refresh token")
	ErrTokenRefreshFailed  = errors.New("patreon: failed to refresh access token")
)

type Config struct {
	ClientID         string
	ClientSecret     string
	OAuthBaseURL     string
	APIBaseURL       string
	HTTP             *httpclient.Client
	OAuthHTTP        *http.Client
	PersistToken     func(ctx context.Context, user *models.PatreonUser, tok *TokenResponse) error
	MarkTokenInvalid func(ctx context.Context, user *models.PatreonUser)
}

type Client struct {
	clientID       string
	clientSecret   string
	oauthBaseURL   string
	apiBaseURL     string
	http           *httpclient.Client
	oauthHTTP      *http.Client
	persistToken   func(ctx context.Context, user *models.PatreonUser, tok *TokenResponse) error
	onTokenInvalid func(ctx context.Context, user *models.PatreonUser)
	refreshGroup   singleflight.Group
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
}

type Identity struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	ImageURL string `json:"image_url"`
}

func NewClient(cfg Config) *Client {
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = httpclient.Timeout(15 * time.Second).UserAgent("Sublist/2.0")
	}
	oauthHTTP := cfg.OAuthHTTP
	if oauthHTTP == nil {
		oauthHTTP = &http.Client{Timeout: 15 * time.Second}
	}

	persistToken := cfg.PersistToken
	if persistToken == nil {
		persistToken = persistPatreonToken
	}
	onTokenInvalid := cfg.MarkTokenInvalid
	if onTokenInvalid == nil {
		onTokenInvalid = markPatreonTokenInvalid
	}

	return &Client{
		clientID:       strings.TrimSpace(cfg.ClientID),
		clientSecret:   strings.TrimSpace(cfg.ClientSecret),
		oauthBaseURL:   cmp.Or(strings.TrimRight(cfg.OAuthBaseURL, "/"), defaultOAuthBaseURL),
		apiBaseURL:     cmp.Or(strings.TrimRight(cfg.APIBaseURL, "/"), defaultAPIBaseURL),
		http:           httpClient,
		oauthHTTP:      oauthHTTP,
		persistToken:   persistToken,
		onTokenInvalid: onTokenInvalid,
	}
}

func (c *Client) AuthorizeURL(state, redirectURI string, scopes []string) string {
	return c.oauthConfig(redirectURI, scopes).AuthCodeURL(state)
}

func (c *Client) ExchangeCode(ctx context.Context, code, redirectURI string) (*TokenResponse, error) {
	tok, err := c.oauthConfig(redirectURI, nil).Exchange(c.oauthContext(ctx), code)
	if err != nil {
		return nil, fmt.Errorf("patreon: exchange code: %w", err)
	}

	return tokenFromOAuth2(tok), nil
}

func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, ErrMissingRefreshToken
	}

	// Expiry in the past forces oauth2.TokenSource to perform an immediate refresh.
	expired := &oauth2.Token{
		RefreshToken: refreshToken,
		Expiry:       time.Unix(1, 0),
	}
	tok, err := c.oauthConfig("", nil).TokenSource(c.oauthContext(ctx), expired).Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTokenRefreshFailed, err)
	}
	return tokenFromOAuth2(tok), nil
}

func (c *Client) Identity(ctx context.Context, accessToken string) (*Identity, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, ErrMissingToken
	}

	res, err := c.http.
		AcceptJSON().
		Token(accessToken).
		QueryParam("fields[user]", "email,full_name,image_url").
		Get(ctx, c.apiBaseURL+"/identity")

	if err != nil {
		return nil, fmt.Errorf("patreon: fetch identity: %w", err)
	}
	if res.Status == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if !res.Successful() {
		return nil, fmt.Errorf("patreon: fetch identity returned HTTP %d: %s", res.Status, res.Text())
	}

	payload, err := res.JSON[struct {
		Data struct {
			ID         string `json:"id"`
			Attributes struct {
				Email    string `json:"email"`
				FullName string `json:"full_name"`
				ImageURL string `json:"image_url"`
			} `json:"attributes"`
		} `json:"data"`
	}]()
	if err != nil {
		return nil, fmt.Errorf("patreon: decode identity: %w", err)
	}
	if payload.Data.ID == "" {
		return nil, errors.New("patreon: identity response missing id")
	}

	return &Identity{
		ID:       payload.Data.ID,
		FullName: payload.Data.Attributes.FullName,
		Email:    payload.Data.Attributes.Email,
		ImageURL: payload.Data.Attributes.ImageURL,
	}, nil
}

func (c *Client) oauthConfig(redirectURI string, scopes []string) *oauth2.Config {
	if len(scopes) == 0 {
		scopes = DefaultScopes
	}
	return &oauth2.Config{
		ClientID:     c.clientID,
		ClientSecret: c.clientSecret,
		RedirectURL:  strings.TrimSpace(redirectURI),
		Scopes:       scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:   c.oauthBaseURL + "/oauth2/authorize",
			TokenURL:  c.oauthBaseURL + "/api/oauth2/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}
}

func (c *Client) oauthContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, c.oauthHTTP)
}

func tokenFromOAuth2(tok *oauth2.Token) *TokenResponse {
	scope, _ := tok.Extra("scope").(string)
	expiresIn := 0
	if !tok.Expiry.IsZero() {
		expiresIn = max(int(time.Until(tok.Expiry).Seconds()), 0)
	}
	return &TokenResponse{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		ExpiresIn:    expiresIn,
		Scope:        scope,
		TokenType:    tok.TokenType,
	}
}

type refreshResult struct {
	tok    *TokenResponse
	leader *models.PatreonUser
}

func (c *Client) refreshUserToken(ctx context.Context, user *models.PatreonUser) error {
	if user == nil || user.RefreshToken == nil || strings.TrimSpace(user.RefreshToken.Value) == "" {
		c.onTokenInvalid(ctx, user)
		return ErrMissingRefreshToken
	}

	doRefresh := func(workCtx context.Context) (*TokenResponse, error) {
		tok, err := c.RefreshToken(workCtx, user.RefreshToken.Value)
		if err != nil {
			if isTerminalOAuthError(err) {
				c.onTokenInvalid(workCtx, user)
			}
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

	key := fmt.Sprintf("patreon:%d", user.ID)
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

func isTerminalOAuthError(err error) bool {
	if errors.Is(err, ErrMissingRefreshToken) {
		return true
	}
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) && retrieveErr.Response != nil {
		return retrieveErr.Response.StatusCode == http.StatusBadRequest ||
			retrieveErr.Response.StatusCode == http.StatusUnauthorized
	}
	return false
}

func persistPatreonToken(ctx context.Context, user *models.PatreonUser, tok *TokenResponse) error {
	values := db.Values{
		"access_token": tok.AccessToken,
		"token_valid":  true,
	}
	if tok.RefreshToken != "" {
		values["refresh_token"] = tok.RefreshToken
	}
	if err := model.Update(ctx, user, values); err != nil {
		return fmt.Errorf("patreon: persist refreshed token for user %d: %w", user.ID, err)
	}
	return nil
}

func markPatreonTokenInvalid(ctx context.Context, user *models.PatreonUser) {
	if user == nil {
		return
	}
	_ = model.Update(ctx, user, db.Values{"token_valid": false})
}

// getWithRefresh retries once after refreshing the token on 401 (fixes v1 bug #5
// where returning -1 broke out of the retry loop instead of retrying).
func (c *Client) getWithRefresh(ctx context.Context, user *models.PatreonUser, path string, query url.Values) (*httpclient.Response, error) {
	if user == nil || user.AccessToken == nil || strings.TrimSpace(user.AccessToken.Value) == "" {
		return nil, ErrMissingToken
	}

	endpoint := c.apiBaseURL + path
	for attempt := range 2 {
		res, err := c.http.
			AcceptJSON().
			Token(user.AccessToken.Value).
			Query(query).
			Get(ctx, endpoint)

		if err != nil {
			return nil, fmt.Errorf("patreon: GET %s: %w", path, err)
		}

		if res.Status == http.StatusUnauthorized {
			if attempt == 0 {
				if err := c.refreshUserToken(ctx, user); err != nil {
					return nil, err
				}
				continue
			}
			c.onTokenInvalid(ctx, user)
			return nil, ErrUnauthorized
		}

		return res, nil
	}

	return nil, ErrUnauthorized
}

type paginationMeta struct {
	Pagination struct {
		Cursors struct {
			Next string `json:"next"`
		} `json:"cursors"`
	} `json:"pagination"`
}

func (m paginationMeta) nextCursor() string {
	return m.Pagination.Cursors.Next
}
