package feature_test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"

	"app/database/factories"
	"app/integrations/patreon"
	"app/models"
	"app/services"
	"app/support/buildinfo"
	"app/tests"
)

func TestHomePageRendersForGuestsAndAuthenticatedUsers(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertTitle("Sublist").
		AssertProp("auth.user", nil)

	user := client.Create(factories.TwitchUser)
	client.ActingAs(&user).
		Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("auth.user.name", user.Name)
}

func TestHomePageReportsAggregatePublicStats(t *testing.T) {
	client := tests.New(t)

	enabled := client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.Requests = 93044175
	})
	disabled := client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = false
		c.Requests = 25
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = enabled.ID
		e.Username = "active_player"
		e.Valid = true
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = disabled.ID
		e.Username = "expired_player"
		e.Valid = false
	})

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("stats.activeChannels", 1).
		AssertProp("stats.activeEntries", 1).
		AssertProp("stats.totalRequests", 93044200)

	// Subsequent request should serve cached stats without reflecting uncached DB additions.
	client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.Requests = 500
	})
	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("stats.activeChannels", 1).
		AssertProp("stats.totalRequests", 93044200)
}

func TestAboutPageRendersBuildInfo(t *testing.T) {
	client := tests.New(t)

	meta := buildinfo.Info()
	client.Get("/about").
		AssertOK().
		AssertInertia("About").
		AssertTitle("About - Sublist").
		AssertProp("buildInfo.version", meta.Version).
		AssertProp("buildInfo.goVersion", runtime.Version()).
		AssertProp("buildInfo.laravelVersion", laravel.Version)
}

func TestPrivacyPageRendersRetentionAndContactEmail(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cfg := services.From(ctx).Config
	wantEncoded := base64.StdEncoding.EncodeToString([]byte(cfg.ContactEmail))

	res := client.Get("/privacy").
		AssertOK().
		AssertInertia("legal/Privacy").
		AssertTitle("Privacy Policy - Sublist").
		AssertProp("siteUrl", "https://"+cfg.PrimaryDomain).
		AssertProp("contactEmailEncoded", wantEncoded).
		AssertProp("rawStatsRetentionHours", cfg.RawStatsRetentionHours).
		AssertProp("hourlyStatsRetentionDays", cfg.HourlyStatsRetentionDays)

	if strings.Contains(res.Body, cfg.ContactEmail) {
		t.Fatalf("expected plaintext CONTACT_EMAIL %q to not appear in page payload", cfg.ContactEmail)
	}
}

func TestTermsPageRendersContactEmail(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cfg := services.From(ctx).Config
	wantEncoded := base64.StdEncoding.EncodeToString([]byte(cfg.ContactEmail))

	res := client.Get("/terms").
		AssertOK().
		AssertInertia("legal/Terms").
		AssertTitle("Terms of Service - Sublist").
		AssertProp("siteUrl", "https://"+cfg.PrimaryDomain).
		AssertProp("contactEmailEncoded", wantEncoded)

	if strings.Contains(res.Body, cfg.ContactEmail) {
		t.Fatalf("expected plaintext CONTACT_EMAIL %q to not appear in page payload", cfg.ContactEmail)
	}
}

func TestLegacyPrivacyTosRedirectsToPrivacy(t *testing.T) {
	client := tests.New(t)

	res := client.WithoutRedirects().Get("/privacy-tos").AssertStatus(http.StatusMovedPermanently)
	loc := res.Header.Get("Location")
	if loc != "/privacy" && !strings.HasSuffix(loc, "/privacy") {
		t.Fatalf("expected /privacy-tos to redirect to /privacy, got %q", loc)
	}
}

func TestLoginPageRedirectsAuthenticatedUsers(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("Login").
		AssertTitle("Sign In - Sublist")

	user := client.Create(factories.TwitchUser)
	client.ActingAs(&user).
		Get("/login").
		AssertRedirect("/dashboard")
}

func TestDashboardRequiresAuthAndReturnsRoleSummaries(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/dashboard").AssertRedirect("/login")

	viewer := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = ""
		u.Role = models.GlobalRoleUser
	})
	otherChannel := client.Create(factories.Channel)
	secondChannel := client.Create(factories.Channel)
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = otherChannel.ID
		e.UserID = &viewer.ID
		e.Username = "valid_player"
		e.Valid = true
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = secondChannel.ID
		e.UserID = &viewer.ID
		e.Username = "expired_player"
		e.Valid = false
	})

	client.ActingAs(&viewer).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertTitle("Dashboard - Sublist").
		AssertProp("isBroadcaster", false).
		AssertProp("isAdmin", false).
		AssertProp("subscriberSummary.entryCount", 2).
		AssertProp("subscriberSummary.validEntryCount", 1).
		AssertProp("subscriberSummary.steamLinked", false).
		AssertProp("broadcasterSummary", nil).
		AssertProp("adminSummary", nil)

	broadcaster := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "partner"
		u.Role = models.GlobalRoleUser
	})
	client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = broadcaster.ID
	})
	ownedCh := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &broadcaster.ID
		c.Enabled = true
		c.Requests = 42
		c.TokenValid = true
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ownedCh.ID
		e.Username = "bc_entry"
		e.Valid = true
	})
	ownedSqid, err := services.From(ctx).IDs.EncodeChannel(ownedCh.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&broadcaster).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("isBroadcaster", true).
		AssertProp("isAdmin", false).
		AssertProp("subscriberSummary.steamLinked", true).
		AssertProp("broadcasterSummary.channelSqid", ownedSqid).
		AssertProp("broadcasterSummary.enabled", true).
		AssertProp("broadcasterSummary.entryCount", 1).
		AssertProp("broadcasterSummary.validEntryCount", 1).
		AssertProp("broadcasterSummary.requests", 42).
		AssertProp("adminSummary", nil)

	admin := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = ""
		u.Role = models.GlobalRoleAdmin
	})
	client.ActingAs(&admin).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("isAdmin", true).
		AssertProp("broadcasterSummary", nil).
		AssertProp("adminSummary.totalChannels", 3).
		AssertProp("adminSummary.enabledChannels", 1).
		AssertProp("adminSummary.totalUsers", 6).
		AssertProp("adminSummary.totalEntries", 3)

	manager := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = ""
		u.Role = models.GlobalRoleUser
	})
	client.Create(factories.ChannelMember, func(m *models.ChannelMember) {
		m.ChannelID = ownedCh.ID
		m.UserID = manager.ID
		m.Role = models.ChannelRoleManager
	})
	client.ActingAs(&manager).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("isBroadcaster", false).
		AssertProp("broadcasterSummary.channelSqid", nil).
		AssertProp("broadcasterSummary.managedChannelCount", 1).
		AssertProp("adminSummary", nil)
}

func TestProfilePageRequiresAuthAndOmitsSecrets(t *testing.T) {
	client := tests.New(t)

	client.Get("/profile").AssertRedirect("/login")

	avatarURL := "https://static-cdn.jtvnw.net/jtv_user_pictures/broadcaster.png"
	broadcaster := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "affiliate"
		u.AvatarURL = &avatarURL
	})
	steam := client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = broadcaster.ID
	})
	pat := client.Create(factories.PatreonUser, func(p *models.PatreonUser) {
		p.UserID = broadcaster.ID
		p.CampaignID = nil
		p.TokenValid = true
	})
	ownedCh := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &broadcaster.ID
		c.TokenValid = false
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ownedCh.ID
		e.UserID = &broadcaster.ID
		e.Username = "self_entry"
	})

	client.ActingAs(&broadcaster).
		Get("/profile").
		AssertOK().
		AssertInertia("profile/Index").
		AssertTitle("Profile - Sublist").
		AssertProp("user.name", broadcaster.Name).
		AssertProp("user.avatarUrl", avatarURL).
		AssertProp("user.channelTokenInvalid", true).
		AssertProp("steam.steamId", steam.SteamID).
		AssertProp("patreon.patreonId", pat.PatreonID).
		AssertProp("patreon.needsCampaign", true).
		AssertProp("entryCount", 1).
		AssertProp("hasOwnedChannel", true).
		AssertProp("ownedChannelEntryCount", 1).
		AssertProp("hasManagedChannels", false).
		AssertPropMissing("user.access_token").
		AssertPropMissing("user.refresh_token").
		AssertPropMissing("patreon.access_token").
		AssertPropMissing("patreon.refresh_token").
		AssertProp("auth.user.hasPatreon", true).
		AssertProp("auth.user.avatarUrl", avatarURL).
		AssertProp("auth.user.patreonNeedsCampaign", true).
		AssertProp("auth.user.channelTokenInvalid", true)

	manager := client.Create(factories.TwitchUser)
	client.Create(factories.ChannelMember, func(m *models.ChannelMember) {
		m.ChannelID = ownedCh.ID
		m.UserID = manager.ID
		m.Role = models.ChannelRoleManager
	})
	client.ActingAs(&manager).
		Get("/profile").
		AssertOK().
		AssertInertia("profile/Index").
		AssertProp("hasManagedChannels", true)
}

func TestSharedUserPatreonNeedsCampaignTogglesWithCampaignID(t *testing.T) {
	client := tests.New(t)

	broadcaster := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "partner"
	})
	campID := "camp-777"
	client.Create(factories.PatreonUser, func(p *models.PatreonUser) {
		p.UserID = broadcaster.ID
		p.CampaignID = &campID
		p.TokenValid = true
	})
	ownedCh := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &broadcaster.ID
		c.TokenValid = true
	})
	wantSqid, err := services.From(client.Context()).IDs.EncodeChannel(ownedCh.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&broadcaster).
		Get("/dashboard").
		AssertOK().
		AssertProp("auth.user.hasPatreon", true).
		AssertProp("auth.user.patreonNeedsCampaign", false).
		AssertProp("auth.user.ownedChannelSqid", wantSqid).
		AssertProp("auth.user.channelTokenInvalid", false)
}

func TestPatreonCampaignsPageIncludesSelectedCampaignID(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/oauth2/v2/campaigns" {
			_, _ = w.Write([]byte(`{"data":[{"id":"111","attributes":{"vanity":"one","creation_name":"One","patron_count":5,"url":"https://www.patreon.com/one","summary":"<p>First</p>","image_url":null},"relationships":{"creator":{"data":null}}}],"included":[],"meta":{"pagination":{"cursors":{"next":null}}}}`))
			return
		}
		http.NotFound(w, r)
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
	campID := "111"
	client.Create(factories.PatreonUser, func(p *models.PatreonUser) {
		p.UserID = broadcaster.ID
		p.CampaignID = &campID
		p.TokenValid = true
	})

	client.ActingAs(&broadcaster).
		Get("/profile/patreon/campaigns").
		AssertOK().
		AssertInertia("profile/PatreonCampaigns").
		AssertTitle("Select Patreon Campaign - Sublist").
		AssertProp("selectedCampaignId", "111").
		AssertPropCount("campaigns", 1)
}

func TestUnknownWebRouteRendersInertiaErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/this-route-does-not-exist").
		AssertStatus(http.StatusNotFound).
		AssertInertia("Error").
		AssertProp("error.status", http.StatusNotFound)
}
