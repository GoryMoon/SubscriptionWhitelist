package feature_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func mockUserSubscriptionCheck(t *testing.T, svc *services.Services, isSubbed *bool) {
	t.Helper()
	installMockTwitch(t, svc, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/helix/subscriptions/user" {
			if *isSubbed {
				bcID := r.URL.Query().Get("broadcaster_id")
				_, _ = w.Write([]byte(`{"data":[{"broadcaster_id":"` + bcID + `","broadcaster_name":"Streamer","tier":"1000","is_gift":false}]}`))
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"Not Found","status":404,"message":"not subscribed"}`))
			return
		}
		http.NotFound(w, r)
	})
}

func TestSubscriberRoutesRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Get("/subscriber").AssertRedirect("/login")
	client.Get("/subscriber/channels/search?q=test").AssertRedirect("/login")
	client.PostJSON("/subscriber/recheck", map[string]any{}).AssertStatus(http.StatusUnauthorized)
	client.PostJSON("/channel/streamer", map[string]any{"username": "Notch"}).AssertStatus(http.StatusUnauthorized)
	client.PatchJSON("/subscriber/entries/abc1234567", map[string]any{"username": "Notch"}).AssertStatus(http.StatusUnauthorized)
	client.Delete("/subscriber/entries/abc1234567").AssertRedirect("/login")
	client.PostJSON("/subscriber/entries/abc1234567/steam", map[string]any{}).AssertStatus(http.StatusUnauthorized)
	client.Delete("/subscriber/entries/abc1234567/steam").AssertRedirect("/login")
}

func TestSubscriberChannelSearchReturnsOnlyEnabledChannels(t *testing.T) {
	client := tests.New(t)

	viewer := client.Create(factories.TwitchUser)
	alpha := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "alpha_streamer"
		u.DisplayName = "AlphaStreamer"
		u.BroadcasterType = "partner"
	})
	client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &alpha.ID
		c.Enabled = true
	})

	disabled := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "alpha_disabled"
		u.DisplayName = "AlphaDisabled"
		u.BroadcasterType = "affiliate"
	})
	client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &disabled.ID
		c.Enabled = false
	})

	res := client.ActingAs(&viewer).
		GetJSON("/subscriber/channels/search?q=ALPHA").
		AssertOK()

	var body struct {
		Channels []struct {
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		} `json:"channels"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatalf("decode search json: %v", err)
	}
	if len(body.Channels) != 1 || body.Channels[0].Name != "alpha_streamer" {
		t.Fatalf("expected only alpha_streamer, got %+v", body.Channels)
	}
}

func TestChannelInviteStatesForGuestsAndAuthenticatedUsers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Not found
	client.Get("/channel/nobodyhere").
		AssertOK().
		AssertInertia("subscriber/ChannelInvite").
		AssertTitle("Join Allowlist - Sublist").
		AssertProp("inviteStatus", "not_found")

	// Disabled channel
	disabledOwner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "paused_stream"
		u.DisplayName = "PausedStream"
		u.BroadcasterType = "affiliate"
	})
	client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &disabledOwner.ID
		c.Enabled = false
	})
	client.Get("/channel/paused_stream").
		AssertOK().
		AssertInertia("subscriber/ChannelInvite").
		AssertProp("inviteStatus", "disabled")

	// Enabled channel
	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "cool_stream"
		u.DisplayName = "CoolStream"
		u.BroadcasterType = "partner"
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &owner.ID
		c.Enabled = true
	})

	// Guest sees public invite card with safe signInUrl returning to /channel/cool_stream
	client.Get("/channel/cool_stream").
		AssertOK().
		AssertInertia("subscriber/ChannelInvite").
		AssertProp("inviteStatus", "guest").
		AssertProp("channel.name", "cool_stream").
		AssertProp("signInUrl", "/auth/twitch/redirect?intended="+url.QueryEscape("/channel/cool_stream"))

	viewer := client.Create(factories.TwitchUser)
	subbed := false
	mockUserSubscriptionCheck(t, services.From(ctx), &subbed)

	// Not subscribed
	client.ActingAs(&viewer).
		Get("/channel/cool_stream").
		AssertOK().
		AssertInertia("subscriber/ChannelInvite").
		AssertProp("inviteStatus", "not_subscribed")

	// Eligible
	subbed = true
	client.ActingAs(&viewer).
		Get("/channel/cool_stream").
		AssertOK().
		AssertInertia("subscriber/ChannelInvite").
		AssertProp("inviteStatus", "eligible")

	// Already listed
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = &viewer.ID
		e.Username = "AlreadyHere"
		e.Valid = true
	})
	client.ActingAs(&viewer).
		Get("/channel/cool_stream").
		AssertOK().
		AssertInertia("subscriber/ChannelInvite").
		AssertProp("inviteStatus", "already_listed").
		AssertProp("existingEntry.username", "AlreadyHere")
}

func TestChannelInviteJoinValidationAndOneClickSteam(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	queued := queuetest.New(client)

	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "join_host"
		u.DisplayName = "JoinHost"
		u.BroadcasterType = "partner"
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &owner.ID
		c.Enabled = true
		c.ListDirty = false
	})

	subbed := false
	mockUserSubscriptionCheck(t, services.From(ctx), &subbed)

	viewer := client.Create(factories.TwitchUser)

	// Unsubscribed rejected
	client.ActingAs(&viewer).
		From("/channel/join_host").
		PostJSON("/channel/join_host", map[string]any{"username": "Notch"}).
		AssertRedirect("/channel/join_host").
		AssertSessionHas("error", "You must be actively subscribed to this channel to join its allowlist.")
	client.AssertDatabaseEmpty("list_entries")

	subbed = true

	// Control character rejected
	client.ActingAs(&viewer).
		PostJSON("/channel/join_host", map[string]any{"username": "Bad\nName"}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Duplicate username rejected
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = nil
		e.Username = "TakenName"
	})
	client.ActingAs(&viewer).
		PostJSON("/channel/join_host", map[string]any{"username": "TakenName"}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Happy path join via username dispatches SyncMinecraftName & marks channel dirty
	client.ActingAs(&viewer).
		PostJSON("/channel/join_host", map[string]any{"username": "  Notch  "}).
		AssertRedirect("/subscriber")

	client.AssertDatabaseHas("list_entries", db.Values{
		"channel_id": ch.ID,
		"user_id":    viewer.ID,
		"username":   "Notch",
		"valid":      true,
	})
	client.AssertDatabaseHas("channels", db.Values{"id": ch.ID, "list_dirty": true})
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncMinecraftName]) bool {
		return job.Job.EntryID > 0
	})

	// One-click Steam join on a second user
	steamViewer := client.Create(factories.TwitchUser)
	steam := client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = steamViewer.ID
		s.Name = "SteamPlayer"
	})
	client.ActingAs(&steamViewer).
		PostJSON("/channel/join_host", map[string]any{"useSteam": true}).
		AssertRedirect("/subscriber")

	client.AssertDatabaseHas("list_entries", db.Values{
		"channel_id": ch.ID,
		"user_id":    steamViewer.ID,
		"steam_id":   steam.ID,
		"username":   "SteamPlayer",
	})

	// One-click Steam join with a taken Steam persona name flashes an error toast rather than silent 422
	dupSteamViewer := client.Create(factories.TwitchUser)
	client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = dupSteamViewer.ID
		s.Name = "TakenName"
	})
	client.ActingAs(&dupSteamViewer).
		From("/channel/join_host").
		PostJSON("/channel/join_host", map[string]any{"useSteam": true}).
		AssertRedirect("/channel/join_host").
		AssertSessionHas("error", "That username is already on this channel's allowlist.")
}

func TestSubscriberEditAutoInvalidatesUnsubscribedAndCleansOrphanMC(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	ids := services.From(ctx).IDs
	queued := queuetest.New(client)

	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "partner"
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &owner.ID
		c.Enabled = true
		c.ListDirty = false
	})
	viewer := client.Create(factories.TwitchUser)
	otherUser := client.Create(factories.TwitchUser)
	mc := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) {
		m.Username = "OldMC"
	})
	entry := client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = &viewer.ID
		e.MinecraftID = &mc.ID
		e.Username = "OldMC"
		e.Valid = true
	})
	entrySqid, _ := ids.EncodeEntry(entry.ID)

	subbed := true
	mockUserSubscriptionCheck(t, services.From(ctx), &subbed)

	// Cross-user edit denied
	client.ActingAs(&otherUser).
		PatchJSON("/subscriber/entries/"+entrySqid, map[string]any{"username": "Hijack"}).
		AssertStatus(http.StatusNotFound)

	// Unchanged username rejected
	client.ActingAs(&viewer).
		PatchJSON("/subscriber/entries/"+entrySqid, map[string]any{"username": "OldMC"}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Happy path edit updates username, clears stale MC, prunes orphan MC, dispatches SyncMinecraftName, marks dirty
	client.ActingAs(&viewer).
		From("/subscriber").
		PatchJSON("/subscriber/entries/"+entrySqid, map[string]any{"username": "NewMC"}).
		AssertRedirect("/subscriber")

	client.AssertDatabaseHas("list_entries", db.Values{"id": entry.ID, "username": "NewMC", "valid": true})
	client.AssertDatabaseMissing("minecraft_users", db.Values{"id": mc.ID})
	client.AssertDatabaseHas("channels", db.Values{"id": ch.ID, "list_dirty": true})
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncMinecraftName]) bool {
		return job.Job.EntryID == entry.ID
	})

	// v1 regression: editing while no longer subscribed marks entry invalid, sets invalidated_at, marks dirty, rejects edit
	if _, err := db.Table("channels").WhereEq("id", ch.ID).Update(ctx, db.Values{"list_dirty": false}); err != nil {
		t.Fatal(err)
	}
	subbed = false
	client.ActingAs(&viewer).
		From("/subscriber").
		PatchJSON("/subscriber/entries/"+entrySqid, map[string]any{"username": "ShouldFail"}).
		AssertRedirect("/subscriber").
		AssertSessionHas("error", "You are not subscribed to this channel, so your entry was marked expired and could not be updated.")

	reloaded, err := model.Find[models.ListEntry](ctx, entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Valid || reloaded.InvalidatedAt == nil || reloaded.Username != "NewMC" {
		t.Fatalf("expected entry invalidated with unchanged username NewMC, got valid=%v invalidatedAt=%v username=%q", reloaded.Valid, reloaded.InvalidatedAt, reloaded.Username)
	}
	client.AssertDatabaseHas("channels", db.Values{"id": ch.ID, "list_dirty": true})
}

func TestSubscriberSteamLinkUnlinkDeleteAndRecheck(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	ids := services.From(ctx).IDs

	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.BroadcasterType = "partner"
	})
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.OwnerUserID = &owner.ID
		c.Enabled = true
		c.GracePeriodHours = 24
		c.ListDirty = false
	})
	viewer := client.Create(factories.TwitchUser)
	otherUser := client.Create(factories.TwitchUser)
	steam := client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = viewer.ID
	})
	sharedMC := client.Create(factories.MinecraftUser)

	past := time.Now().UTC().Add(-2 * time.Hour)
	entry := client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = &viewer.ID
		e.MinecraftID = &sharedMC.ID
		e.Username = "ViewerMC"
		e.Valid = false
		e.InvalidatedAt = &past
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = &otherUser.ID
		e.MinecraftID = &sharedMC.ID
		e.Username = "OtherMC"
		e.Valid = true
	})
	entrySqid, _ := ids.EncodeEntry(entry.ID)

	// Index shows grace period state
	client.ActingAs(&viewer).
		Get("/subscriber").
		AssertOK().
		AssertInertia("subscriber/Index").
		AssertTitle("Subscriber - Sublist").
		AssertProp("entries.0.entrySqid", entrySqid).
		AssertProp("entries.0.inGracePeriod", true)

	// Link & unlink Steam
	client.ActingAs(&viewer).
		From("/subscriber").
		PostJSON("/subscriber/entries/"+entrySqid+"/steam", map[string]any{}).
		AssertRedirect("/subscriber")
	client.AssertDatabaseHas("list_entries", db.Values{"id": entry.ID, "steam_id": steam.ID})

	client.ActingAs(&viewer).
		From("/subscriber").
		Delete("/subscriber/entries/" + entrySqid + "/steam").
		AssertRedirect("/subscriber")
	reloaded, _ := model.Find[models.ListEntry](ctx, entry.ID)
	if reloaded.SteamID != nil {
		t.Fatalf("expected steam_id to be cleared, got %v", *reloaded.SteamID)
	}

	// Synchronous re-check flips expired -> valid
	subbed := true
	mockUserSubscriptionCheck(t, services.From(ctx), &subbed)
	client.ActingAs(&viewer).
		From("/subscriber").
		PostJSON("/subscriber/recheck", map[string]any{"entrySqid": entrySqid}).
		AssertRedirect("/subscriber").
		AssertSessionHas("status", "Subscription is active and verified")
	client.AssertDatabaseHas("list_entries", db.Values{"id": entry.ID, "valid": true})

	// Delete entry preserves shared MC row & denies cross-user delete
	client.ActingAs(&otherUser).
		Delete("/subscriber/entries/" + entrySqid).
		AssertStatus(http.StatusNotFound)
	client.ActingAs(&viewer).
		From("/subscriber").
		Delete("/subscriber/entries/" + entrySqid).
		AssertRedirect("/subscriber")
	client.AssertDatabaseMissing("list_entries", db.Values{"id": entry.ID})
	client.AssertDatabaseHas("minecraft_users", db.Values{"id": sharedMC.ID})
}

func TestSafeRelativeIntendedRedirectOnTwitchOAuth(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	installMockTwitch(t, services.From(ctx), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"tok","refresh_token":"ref","expires_in":14400,"scope":["user:read:subscriptions"]}`))
		case "/helix/users":
			_, _ = w.Write([]byte(`{"data":[{"id":"7777","login":"returning","display_name":"Returning","broadcaster_type":""}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	// Open redirect attempt is ignored and falls back to /dashboard
	badAuth := client.WithoutRedirects().Get("/auth/twitch/redirect?intended=//evil.example/steal").AssertStatus(http.StatusFound)
	badLoc, _ := url.Parse(badAuth.Header.Get("Location"))
	badState := badLoc.Query().Get("state")
	badCB := client.WithoutRedirects().Get("/auth/twitch/callback?code=ok&state=" + url.QueryEscape(badState)).AssertStatus(http.StatusFound)
	if !strings.HasSuffix(badCB.Header.Get("Location"), "/dashboard") {
		t.Fatalf("expected open redirect to fall back to /dashboard, got %q", badCB.Header.Get("Location"))
	}

	// Safe relative path returns user directly to /channel/cool_stream
	goodAuth := client.WithoutRedirects().Get("/auth/twitch/redirect?intended=/channel/cool_stream").AssertStatus(http.StatusFound)
	goodLoc, _ := url.Parse(goodAuth.Header.Get("Location"))
	goodState := goodLoc.Query().Get("state")
	goodCB := client.WithoutRedirects().Get("/auth/twitch/callback?code=ok&state=" + url.QueryEscape(goodState)).AssertStatus(http.StatusFound)
	if !strings.HasSuffix(goodCB.Header.Get("Location"), "/channel/cool_stream") {
		t.Fatalf("expected safe redirect to /channel/cool_stream, got %q", goodCB.Header.Get("Location"))
	}
}

func TestSafeRelativeReturnRedirectOnSteamLink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.TwitchUser)

	// Open redirect attempt falls back to /profile
	client.ActingAs(&user).
		WithoutRedirects().
		Get("/auth/steam/link?return=//evil.example/steal").
		AssertStatus(http.StatusFound)
	badCB := client.ActingAs(&user).
		WithoutRedirects().
		Get("/auth/steam/callback?state=invalid-state").
		AssertStatus(http.StatusFound)
	if !strings.HasSuffix(badCB.Header.Get("Location"), "/profile") {
		t.Fatalf("expected Steam open redirect to fall back to /profile, got %q", badCB.Header.Get("Location"))
	}

	// Safe relative path returns to /subscriber
	client.ActingAs(&user).
		WithoutRedirects().
		Get("/auth/steam/link?return=/subscriber").
		AssertStatus(http.StatusFound)
	goodCB := client.ActingAs(&user).
		WithoutRedirects().
		Get("/auth/steam/callback?state=invalid-state").
		AssertStatus(http.StatusFound)
	if !strings.HasSuffix(goodCB.Header.Get("Location"), "/subscriber") {
		t.Fatalf("expected safe Steam return redirect to /subscriber, got %q", goodCB.Header.Get("Location"))
	}
}
