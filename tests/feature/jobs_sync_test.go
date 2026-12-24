package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/integrations/mojang"
	"app/integrations/twitch"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestSyncDispatcherDispatchesOnlyMatchingEnabledAutoSyncChannels(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	daily := client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.AutoSync = true
		c.SyncOption = models.SyncOptionDaily
	})
	_ = client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.AutoSync = true
		c.SyncOption = models.SyncOptionWeekly
	})
	_ = client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = false
		c.AutoSync = true
		c.SyncOption = models.SyncOptionDaily
	})
	_ = client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.AutoSync = false
		c.SyncOption = models.SyncOptionDaily
	})
	ownerless := models.Channel{
		Enabled:    true,
		AutoSync:   true,
		SyncOption: models.SyncOptionDaily,
		TokenValid: true,
	}
	if err := model.Create(client.Context(), &ownerless); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.SyncDispatcher{Option: models.SyncOptionDaily}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SyncChannel](1)
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncChannel]) bool {
		return job.Job.ChannelID == daily.ID && job.Queue == jobs.QueueSync
	})
}

func TestSyncChannelHappyPathPrimeGraceOwnerAndCustomEntries(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	ctx := client.Context()

	t0 := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	client.TravelTo(t0)

	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "owner-uid" })
	activeSub := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "sub-active" })
	lapsedSub := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "sub-lapsed" })
	alreadyInvalid := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "sub-invalid" })
	resubbed := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "sub-resub" })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/helix/subscriptions" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"broadcaster_id": "owner-uid", "user_id": "sub-active", "tier": "1000"},
				{"broadcaster_id": "owner-uid", "user_id": "sub-resub", "tier": "2000"},
			},
		})
	}))
	defer srv.Close()

	services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
		ClientID:     "tw-id",
		ClientSecret: "tw-secret",
		OAuthBaseURL: srv.URL + "/oauth2",
		HelixBaseURL: srv.URL + "/helix",
	})

	prevErr := "temporary error"
	ch := client.Create(factories.Channel.For(owner, "owner"), func(c *models.Channel) {
		c.ListDirty = false
		c.TokenValid = true
		c.LastSyncError = &prevErr
	})
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	oldInvalidAt := t0.Add(-18 * time.Hour)

	ownerEntry := client.Create(factories.ListEntry.For(ch).For(owner, "user"), func(e *models.ListEntry) {
		e.Valid = false
		e.InvalidatedAt = &oldInvalidAt
	})
	activeEntry := client.Create(factories.ListEntry.For(ch).For(activeSub, "user"), func(e *models.ListEntry) {
		e.Valid = true
	})
	lapsedEntry := client.Create(factories.ListEntry.For(ch).For(lapsedSub, "user"), func(e *models.ListEntry) {
		e.Valid = true
	})
	alreadyInvalidEntry := client.Create(factories.ListEntry.For(ch).For(alreadyInvalid, "user"), func(e *models.ListEntry) {
		e.Valid = false
		e.InvalidatedAt = &oldInvalidAt
	})
	resubEntry := client.Create(factories.ListEntry.For(ch).For(resubbed, "user"), func(e *models.ListEntry) {
		e.Valid = false
		e.InvalidatedAt = &oldInvalidAt
	})
	customEntry := models.ListEntry{
		ChannelID: ch.ID,
		Username:  "custom_player",
		Valid:     true,
	}
	if err := model.Create(ctx, &customEntry); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.SyncChannel{ChannelID: ch.ID}).AssertSucceeded()

	client.Refresh(&ownerEntry)
	if !ownerEntry.Valid || ownerEntry.InvalidatedAt != nil {
		t.Errorf("owner entry must remain valid with nil invalidated_at, got valid=%v invalidated=%v", ownerEntry.Valid, ownerEntry.InvalidatedAt)
	}

	client.Refresh(&activeEntry)
	if !activeEntry.Valid || activeEntry.InvalidatedAt != nil {
		t.Errorf("active sub should stay valid")
	}

	client.Refresh(&lapsedEntry)
	if lapsedEntry.Valid || lapsedEntry.InvalidatedAt == nil || !lapsedEntry.InvalidatedAt.Equal(t0) {
		t.Errorf("lapsed sub expected valid=false invalidated_at=%v, got valid=%v invalidated=%v", t0, lapsedEntry.Valid, lapsedEntry.InvalidatedAt)
	}

	client.Refresh(&alreadyInvalidEntry)
	if alreadyInvalidEntry.Valid || alreadyInvalidEntry.InvalidatedAt == nil || !alreadyInvalidEntry.InvalidatedAt.Equal(oldInvalidAt) {
		t.Errorf("already-invalid sub must preserve original invalidated_at=%v, got %v", oldInvalidAt, alreadyInvalidEntry.InvalidatedAt)
	}

	client.Refresh(&resubEntry)
	if !resubEntry.Valid || resubEntry.InvalidatedAt != nil {
		t.Errorf("resubbed entry should reset valid=true and invalidated_at=nil")
	}

	client.Refresh(&customEntry)
	if !customEntry.Valid || customEntry.InvalidatedAt != nil {
		t.Errorf("custom entry must not be touched by Twitch sync")
	}

	client.Refresh(&ch)
	if !ch.ListDirty || !ch.TokenValid || ch.LastSyncedAt == nil || ch.LastSyncError != nil {
		t.Errorf("expected channel dirty=true token_valid=true last_synced_at set last_sync_error=nil, got dirty=%v token=%v synced=%v err=%v", ch.ListDirty, ch.TokenValid, ch.LastSyncedAt, ch.LastSyncError)
	}

	runs, err := model.Query[models.SyncRun]().WhereEq("channel_id", ch.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != models.SyncStatusSucceeded || runs[0].ItemsProcessed != 5 || runs[0].ItemsChanged != 3 {
		t.Fatalf("unexpected sync_runs: %+v", runs)
	}

	broadcasts.AssertBroadcasted(func(e events.SubSyncDone, b broadcasttest.Broadcast) bool {
		return e.ChannelSqid == sqid &&
			e.Status == "succeeded" &&
			e.TokenValid &&
			e.ItemsProcessed == 5 &&
			e.ItemsChanged == 3 &&
			b.Channels[0] == broadcast.Private("channel."+sqid)
	})
	broadcasts.AssertBroadcastedTimes[events.AdminSyncRunUpdated](2)
}

func TestSyncChannelContinuationRequeuesRemainingBatchesUnderOneSyncRun(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	broadcasts := broadcasttest.New(client)
	ctx := client.Context()

	origBatch, origMax := actions.SyncChannelBatchSize, actions.SyncChannelMaxBatchesPerRun
	actions.SyncChannelBatchSize = 2
	actions.SyncChannelMaxBatchesPerRun = 2
	t.Cleanup(func() {
		actions.SyncChannelBatchSize = origBatch
		actions.SyncChannelMaxBatchesPerRun = origMax
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/helix/subscriptions" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer srv.Close()

	services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
		ClientID:     "tw-id",
		ClientSecret: "tw-secret",
		OAuthBaseURL: srv.URL + "/oauth2",
		HelixBaseURL: srv.URL + "/helix",
	})

	ch := client.Create(factories.Channel)
	for range 5 {
		client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
			e.Valid = true
		})
	}

	client.Attempt(jobs.SyncChannel{ChannelID: ch.ID}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SyncChannel](1)
	var cont jobs.SyncChannel
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncChannel]) bool {
		cont = job.Job
		return job.Delay == 5*time.Minute &&
			job.Queue == jobs.QueueSync &&
			job.Job.ChannelID == ch.ID &&
			len(job.Job.EntryIDs) == 1 &&
			job.Job.SyncRunID > 0
	})
	broadcasts.AssertNotBroadcasted[events.SubSyncDone]()

	client.Attempt(cont).AssertSucceeded()

	runs, err := model.Query[models.SyncRun]().WhereEq("channel_id", ch.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != models.SyncStatusSucceeded || runs[0].ItemsProcessed != 5 || runs[0].ItemsChanged != 5 {
		t.Fatalf("expected single completed sync_run with 5 processed/5 changed, got %+v", runs)
	}

	broadcasts.AssertBroadcastedTimes[events.SubSyncDone](1)
}

func TestSyncChannelAuthFailureMarksTokenInvalidAndTransientErrorRetries(t *testing.T) {
	t.Run("auth failure fails permanently and marks token_valid false", func(t *testing.T) {
		client := tests.New(t)
		broadcasts := broadcasttest.New(client)
		ctx := client.Context()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/helix/subscriptions":
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{"status": 401, "message": "Invalid OAuth token"})
			case "/oauth2/token":
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"status": 400, "message": "Invalid refresh token"})
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
			ClientID:     "tw-id",
			ClientSecret: "tw-secret",
			OAuthBaseURL: srv.URL + "/oauth2",
			HelixBaseURL: srv.URL + "/helix",
		})

		ch := client.Create(factories.Channel)
		client.Create(factories.ListEntry.For(ch))

		client.Attempt(jobs.SyncChannel{ChannelID: ch.ID}).AssertFailedWith(twitch.ErrTokenRefreshFailed)

		client.Refresh(&ch)
		if ch.TokenValid || ch.LastSyncError == nil {
			t.Fatalf("expected token_valid=false and last_sync_error set, got token=%v err=%v", ch.TokenValid, ch.LastSyncError)
		}

		run, err := model.Query[models.SyncRun]().WhereEq("channel_id", ch.ID).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if run.Status != models.SyncStatusFailed || run.FinishedAt == nil {
			t.Fatalf("expected failed sync_run, got %+v", run)
		}

		broadcasts.AssertBroadcasted(func(e events.SubSyncDone, _ broadcasttest.Broadcast) bool {
			return e.Status == "failed" && !e.TokenValid && e.Error != ""
		})
	})

	t.Run("transient 500 stays retryable and Failed keeps token_valid true", func(t *testing.T) {
		client := tests.New(t)
		ctx := client.Context()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"status":500,"message":"boom"}`))
		}))
		defer srv.Close()

		services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
			ClientID:     "tw-id",
			ClientSecret: "tw-secret",
			OAuthBaseURL: srv.URL + "/oauth2",
			HelixBaseURL: srv.URL + "/helix",
		})

		ch := client.Create(factories.Channel)
		client.Create(factories.ListEntry.For(ch))

		client.Attempt(jobs.SyncChannel{ChannelID: ch.ID}).AssertFailed()

		client.Refresh(&ch)
		if !ch.TokenValid {
			t.Fatalf("transient 500 must not mark token_valid=false")
		}

		job := jobs.SyncChannel{ChannelID: ch.ID}
		if err := job.Failed(ctx, http.ErrServerClosed); err != nil {
			t.Fatal(err)
		}

		client.Refresh(&ch)
		if !ch.TokenValid || ch.LastSyncError == nil {
			t.Fatalf("Failed() on transient error should record last_sync_error while keeping token_valid=true")
		}
		run, err := model.Query[models.SyncRun]().WhereEq("channel_id", ch.ID).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if run.Status != models.SyncStatusFailed {
			t.Fatalf("expected sync_run failed, got %s", run.Status)
		}
	})
}

func TestSyncChannelDuplicateRunIsDeletedWithoutBlockingContinuation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	run, err := actions.StartSyncRun(ctx, "sync_channel", &ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Duplicate initial dispatch is skipped cleanly.
	client.Attempt(jobs.SyncChannel{ChannelID: ch.ID}).AssertDeleted()

	// Continuation carrying SyncRunID bypasses the duplicate guard.
	client.Attempt(jobs.SyncChannel{
		ChannelID: ch.ID,
		EntryIDs:  []int64{},
		SyncRunID: run.ID,
	}).AssertSucceeded()

	client.Refresh(run)
	if run.Status != models.SyncStatusSucceeded {
		t.Fatalf("expected continuation to finish sync_run, got %s", run.Status)
	}
}

func TestSyncChannelRetryAttemptReusesActiveSyncRun(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer srv.Close()

	services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
		ClientID:     "tw-id",
		ClientSecret: "tw-secret",
		OAuthBaseURL: srv.URL + "/oauth2",
		HelixBaseURL: srv.URL + "/helix",
	})

	ch := client.Create(factories.Channel)
	client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) { e.Valid = true })
	run, err := actions.StartSyncRun(ctx, "sync_channel", &ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Attempt #2 with SyncRunID==0 must reuse the active run instead of deleting itself.
	client.Attempt(jobs.SyncChannel{ChannelID: ch.ID}, queuetest.Number(2)).AssertSucceeded()

	runs, err := model.Query[models.SyncRun]().WhereEq("channel_id", ch.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != run.ID || runs[0].Status != models.SyncStatusSucceeded || runs[0].ItemsProcessed != 1 {
		t.Fatalf("expected retry to reuse and complete run %d, got %+v", run.ID, runs)
	}
}

func TestSyncUserChecksAllOrSingleChannelWithDBToken(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	subToken := crypt.NewEncrypted("sub-access-tok")
	sub := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.UID = "777"
		u.AccessToken = &subToken
	})
	owner1 := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "111" })
	owner2 := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.UID = "222" })

	ch1 := client.Create(factories.Channel.For(owner1, "owner"), func(c *models.Channel) {
		c.ListDirty = false
	})
	ch2 := client.Create(factories.Channel.For(owner2, "owner"), func(c *models.Channel) {
		c.ListDirty = false
	})

	e1 := client.Create(factories.ListEntry.For(ch1).For(sub, "user"), func(e *models.ListEntry) {
		e.Valid = true
	})
	e2 := client.Create(factories.ListEntry.For(ch2).For(sub, "user"), func(e *models.ListEntry) {
		e.Valid = true
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer sub-access-tok" {
			t.Errorf("expected subscriber bearer token, got %q", got)
		}
		if r.URL.Query().Get("broadcaster_id") == "111" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"broadcaster_id": "222", "tier": "1000"},
			},
		})
	}))
	defer srv.Close()

	services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
		ClientID:     "tw-id",
		ClientSecret: "tw-secret",
		OAuthBaseURL: srv.URL + "/oauth2",
		HelixBaseURL: srv.URL + "/helix",
	})

	// Single-channel re-check updates only ch1.
	client.Attempt(jobs.SyncUser{UserID: sub.ID, ChannelID: ch1.ID}).AssertSucceeded()

	client.Refresh(&e1)
	client.Refresh(&e2)
	client.Refresh(&ch1)
	client.Refresh(&ch2)
	if e1.Valid || e1.InvalidatedAt == nil || !ch1.ListDirty {
		t.Errorf("expected e1 invalidated and ch1 dirty")
	}
	if !e2.Valid || ch2.ListDirty {
		t.Errorf("expected e2 untouched and ch2 clean")
	}

	// All-channel check keeps e2 valid without dirtying ch2.
	client.Attempt(jobs.SyncUser{UserID: sub.ID}).AssertSucceeded()
	client.Refresh(&e2)
	client.Refresh(&ch2)
	if !e2.Valid || ch2.ListDirty {
		t.Errorf("expected e2 to remain valid and ch2 not marked dirty")
	}
}

func TestSyncMinecraftNameUpsertsPreservesSharedUUIDsAndHandlesRateLimit(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	ctx := client.Context()

	var status atomic.Int32
	status.Store(http.StatusOK)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := int(status.Load())
		if code != http.StatusOK {
			w.WriteHeader(code)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":   "069a79f444e94726a5befca90e38aaf5",
			"name": "Notch",
		})
	}))
	defer srv.Close()

	services.From(ctx).Mojang = mojang.NewClient(mojang.Config{
		APIBaseURL:     srv.URL,
		SessionBaseURL: srv.URL,
	})

	userA := client.Create(factories.TwitchUser)
	chA := client.Create(factories.Channel, func(c *models.Channel) { c.ListDirty = false })
	chB := client.Create(factories.Channel, func(c *models.Channel) { c.ListDirty = false })

	entryA := client.Create(factories.ListEntry.For(chA).For(userA, "user"), func(e *models.ListEntry) {
		e.Username = "notch"
	})
	entryB := models.ListEntry{
		ChannelID: chB.ID,
		Username:  "notch",
		Valid:     true,
	}
	if err := model.Create(ctx, &entryB); err != nil {
		t.Fatal(err)
	}

	// Happy path links both entries to the same canonical normalized UUID row.
	client.Attempt(jobs.SyncMinecraftName{EntryID: entryA.ID}).AssertSucceeded()
	client.Attempt(jobs.SyncMinecraftName{EntryID: entryB.ID}).AssertSucceeded()

	client.Refresh(&entryA)
	client.Refresh(&entryB)
	if entryA.MinecraftID == nil || entryB.MinecraftID == nil || *entryA.MinecraftID != *entryB.MinecraftID {
		t.Fatalf("expected shared minecraft_users row, got %v vs %v", entryA.MinecraftID, entryB.MinecraftID)
	}
	mcUser, err := model.Find[models.MinecraftUser](ctx, *entryA.MinecraftID)
	if err != nil {
		t.Fatal(err)
	}
	if mcUser.UUID != "069a79f4-44e9-4726-a5be-fca90e38aaf5" || mcUser.Username != "Notch" {
		t.Fatalf("unexpected minecraft_user: %+v", mcUser)
	}

	userSqid, _ := services.From(ctx).IDs.EncodeUser(userA.ID)
	chASqid, _ := services.From(ctx).IDs.EncodeChannel(chA.ID)
	chBSqid, _ := services.From(ctx).IDs.EncodeChannel(chB.ID)
	broadcasts.AssertBroadcasted(func(e events.MCUserSyncDone, b broadcasttest.Broadcast) bool {
		return e.Verified &&
			e.UserSqid == userSqid &&
			e.ChannelSqid == chASqid &&
			e.Username == "Notch" &&
			e.UUID == "069a79f4-44e9-4726-a5be-fca90e38aaf5" &&
			len(b.Channels) == 2 &&
			b.Channels[0] == broadcast.Private("users."+userSqid) &&
			b.Channels[1] == broadcast.Private("channel."+chASqid)
	})
	// Custom entry has no UserSqid so it broadcasts only to its channel.
	broadcasts.AssertBroadcasted(func(e events.MCUserSyncDone, b broadcasttest.Broadcast) bool {
		return e.Verified &&
			e.UserSqid == "" &&
			e.ChannelSqid == chBSqid &&
			e.Username == "Notch" &&
			len(b.Channels) == 1 &&
			b.Channels[0] == broadcast.Private("channel."+chBSqid)
	})
	broadcasts.AssertBroadcastedTimes[events.MCUserSyncDone](2)

	// 404 on entryA unlinks entryA but preserves shared minecraft_users row.
	status.Store(http.StatusNotFound)
	client.Attempt(jobs.SyncMinecraftName{EntryID: entryA.ID}).AssertSucceeded()
	client.Refresh(&entryA)
	if entryA.MinecraftID != nil {
		t.Fatalf("expected entryA unlinked after 404")
	}
	if count, err := model.Query[models.MinecraftUser]().WhereEq("id", mcUser.ID).Count(ctx); err != nil || count != 1 {
		t.Fatalf("shared minecraft_user must be preserved, count=%d err=%v", count, err)
	}

	// 404 on entryB unlinks entryB and deletes the now-orphaned minecraft_users row.
	client.Attempt(jobs.SyncMinecraftName{EntryID: entryB.ID}).AssertSucceeded()
	if count, err := model.Query[models.MinecraftUser]().WhereEq("id", mcUser.ID).Count(ctx); err != nil || count != 0 {
		t.Fatalf("orphaned minecraft_user should be deleted, count=%d err=%v", count, err)
	}

	// 404 on already-unlinked entryA leaves channel clean (no spurious cache eviction).
	if _, err := db.Table("channels").WhereEq("id", chA.ID).Update(ctx, db.Values{"list_dirty": false}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.SyncMinecraftName{EntryID: entryA.ID}).AssertSucceeded()
	client.Refresh(&chA)
	if chA.ListDirty {
		t.Fatalf("expected already-unlinked 404 not to mark channel dirty")
	}

	// Mojang 429 releases the job for 1 minute.
	status.Store(http.StatusTooManyRequests)
	client.Attempt(jobs.SyncMinecraftName{EntryID: entryA.ID}).AssertReleasedAfter(time.Minute)
}

func TestSyncAllMinecraftNamesChunksTenPerRequestAndMarksChannelDirty(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	ctx := client.Context()

	var batchCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		batchCalls.Add(1)
		var names []string
		if err := json.NewDecoder(r.Body).Decode(&names); err != nil {
			t.Errorf("decode batch request: %v", err)
		}
		if len(names) > mojang.MaxBatchSize {
			t.Errorf("batch exceeded Mojang max 10: %d", len(names))
		}
		resp := make([]map[string]string, 0, len(names))
		for _, name := range names {
			suffix := "000000000001"
			if len(name) >= 2 {
				suffix = "0000000000" + name[len(name)-2:]
			}
			resp = append(resp, map[string]string{
				"id":   "11111111222233334444" + suffix,
				"name": strings.ToUpper(name),
			})
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	services.From(ctx).Mojang = mojang.NewClient(mojang.Config{
		APIBaseURL:     srv.URL,
		SessionBaseURL: srv.URL,
	})

	ch := client.Create(factories.Channel, func(c *models.Channel) { c.ListDirty = false })
	for i := range 12 {
		client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
			e.Username = fmt.Sprintf("player%02d", i)
		})
	}

	existingRun, err := actions.StartSyncRun(ctx, "sync_all_mc_names", &ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Attempt #2 reuses existingRun instead of creating a duplicate sync_runs row.
	client.Attempt(jobs.SyncAllMinecraftNames{ChannelID: ch.ID}, queuetest.Number(2)).AssertSucceeded()

	if got := batchCalls.Load(); got != 2 {
		t.Fatalf("expected 2 chunked Mojang batch calls for 12 names, got %d", got)
	}

	linked, err := model.Query[models.ListEntry]().WhereEq("channel_id", ch.ID).WhereNotNull("minecraft_id").Count(ctx)
	if err != nil || linked != 12 {
		t.Fatalf("expected all 12 entries linked, got %d (err=%v)", linked, err)
	}

	client.Refresh(&ch)
	if !ch.ListDirty {
		t.Fatalf("expected channel marked dirty after SyncAllMinecraftNames")
	}

	runs, err := model.Query[models.SyncRun]().WhereEq("job_type", "sync_all_mc_names").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != existingRun.ID || runs[0].Status != models.SyncStatusSucceeded || runs[0].ItemsProcessed != 12 || runs[0].ItemsChanged != 12 {
		t.Fatalf("unexpected sync_runs: %+v", runs)
	}

	broadcasts.AssertBroadcastedTimes[events.MCSyncDone](1)
}

func TestSyncMinecraftUuidsMarksAllAffectedChannelsDirtyAndRequeuesOnCapOr429(t *testing.T) {
	t.Run("multi-channel dirty invalidation and 550-cap requeue", func(t *testing.T) {
		client := tests.New(t)
		queued := queuetest.New(client)
		broadcasts := broadcasttest.New(client)
		ctx := client.Context()

		origMax := actions.SyncMinecraftUUIDMaxRequestsPerRun
		actions.SyncMinecraftUUIDMaxRequestsPerRun = 2
		t.Cleanup(func() { actions.SyncMinecraftUUIDMaxRequestsPerRun = origMax })

		mc1 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "OldOne" })
		mc2 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "SameTwo" })
		mc3 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "OldThree" })

		ch1 := client.Create(factories.Channel, func(c *models.Channel) { c.ListDirty = false })
		ch2 := client.Create(factories.Channel, func(c *models.Channel) { c.ListDirty = false })
		client.Create(factories.ListEntry.For(ch1).For(mc1, "minecraft"))
		client.Create(factories.ListEntry.For(ch2).For(mc1, "minecraft"))
		client.Create(factories.ListEntry.For(ch2).For(mc3, "minecraft"))

		namesByUUID := map[string]string{
			strings.ReplaceAll(mc1.UUID, "-", ""): "NewOne",
			strings.ReplaceAll(mc2.UUID, "-", ""): "SameTwo",
			strings.ReplaceAll(mc3.UUID, "-", ""): "NewThree",
		}

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawID := strings.TrimPrefix(r.URL.Path, "/session/minecraft/profile/")
			name, ok := namesByUUID[rawID]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"id": rawID, "name": name})
		}))
		defer srv.Close()

		services.From(ctx).Mojang = mojang.NewClient(mojang.Config{
			APIBaseURL:     srv.URL,
			SessionBaseURL: srv.URL,
		})

		client.Attempt(jobs.SyncMinecraftUuids{}).AssertSucceeded()

		client.Refresh(&ch1)
		client.Refresh(&ch2)
		if !ch1.ListDirty || !ch2.ListDirty {
			t.Fatalf("expected BOTH ch1 and ch2 marked dirty (v1 bug #6 regression), got ch1=%v ch2=%v", ch1.ListDirty, ch2.ListDirty)
		}

		sqid1, _ := services.From(ctx).IDs.EncodeChannel(ch1.ID)
		sqid2, _ := services.From(ctx).IDs.EncodeChannel(ch2.ID)
		broadcasts.AssertBroadcasted(func(e events.MCSyncDone, _ broadcasttest.Broadcast) bool {
			return e.ChannelSqid == sqid1 && e.ItemsProcessed == 1 && e.ItemsChanged == 1
		})
		broadcasts.AssertBroadcasted(func(e events.MCSyncDone, _ broadcasttest.Broadcast) bool {
			return e.ChannelSqid == sqid2 && e.ItemsProcessed == 1 && e.ItemsChanged == 1
		})

		var cont jobs.SyncMinecraftUuids
		queued.AssertPushed(func(job queuetest.Job[jobs.SyncMinecraftUuids]) bool {
			cont = job.Job
			return job.Delay == 11*time.Minute && len(job.Job.MinecraftUserIDs) == 1 && job.Job.MinecraftUserIDs[0] == mc3.ID && job.Job.SyncRunID > 0
		})

		client.Attempt(cont).AssertSucceeded()
		client.Refresh(&mc3)
		if mc3.Username != "NewThree" {
			t.Fatalf("expected mc3 renamed to NewThree, got %q", mc3.Username)
		}

		run, err := model.Query[models.SyncRun]().WhereEq("job_type", "sync_mc_uuids").First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if run.Status != models.SyncStatusSucceeded || run.ItemsProcessed != 3 || run.ItemsChanged != 2 {
			t.Fatalf("unexpected sync_run: %+v", run)
		}
	})

	t.Run("mojang 429 requeues remaining UUIDs including the 429d one", func(t *testing.T) {
		client := tests.New(t)
		queued := queuetest.New(client)
		ctx := client.Context()

		mc1 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "One" })
		mc2 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "Two" })
		mc3 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "Three" })

		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 2 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			rawID := strings.TrimPrefix(r.URL.Path, "/session/minecraft/profile/")
			_ = json.NewEncoder(w).Encode(map[string]string{"id": rawID, "name": "One"})
		}))
		defer srv.Close()

		services.From(ctx).Mojang = mojang.NewClient(mojang.Config{
			APIBaseURL:     srv.URL,
			SessionBaseURL: srv.URL,
		})

		client.Attempt(jobs.SyncMinecraftUuids{}).AssertSucceeded()

		queued.AssertPushed(func(job queuetest.Job[jobs.SyncMinecraftUuids]) bool {
			return job.Delay == 11*time.Minute &&
				len(job.Job.MinecraftUserIDs) == 2 &&
				job.Job.MinecraftUserIDs[0] == mc2.ID &&
				job.Job.MinecraftUserIDs[1] == mc3.ID &&
				job.Job.SyncRunID > 0
		})
		_ = mc1
	})

	t.Run("mid-chunk error flushes dirty flags and sync_run progress", func(t *testing.T) {
		client := tests.New(t)
		ctx := client.Context()

		mc1 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "BeforeErr" })
		mc2 := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) { m.Username = "Boom" })
		ch := client.Create(factories.Channel, func(c *models.Channel) { c.ListDirty = false })
		client.Create(factories.ListEntry.For(ch).For(mc1, "minecraft"))
		client.Create(factories.ListEntry.For(ch).For(mc2, "minecraft"))

		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			rawID := strings.TrimPrefix(r.URL.Path, "/session/minecraft/profile/")
			_ = json.NewEncoder(w).Encode(map[string]string{"id": rawID, "name": "AfterRename"})
		}))
		defer srv.Close()

		services.From(ctx).Mojang = mojang.NewClient(mojang.Config{
			APIBaseURL:     srv.URL,
			SessionBaseURL: srv.URL,
		})

		client.Attempt(jobs.SyncMinecraftUuids{}).AssertFailed()

		client.Refresh(&ch)
		if !ch.ListDirty {
			t.Fatalf("expected channel dirty after earlier rename before mid-chunk error")
		}
		run, err := model.Query[models.SyncRun]().WhereEq("job_type", "sync_mc_uuids").First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if run.ItemsProcessed != 0 || run.ItemsChanged != 1 {
			t.Fatalf("expected progress 0/1 flushed before retry (no processed double-count), got %d/%d", run.ItemsProcessed, run.ItemsChanged)
		}

		// Retry attempt #2 renames mc2 (mc1 was already renamed on attempt #1),
		// finishing with exact counts: 2 processed, 2 changed (no double-count).
		client.Attempt(jobs.SyncMinecraftUuids{}, queuetest.Number(2)).AssertSucceeded()
		client.Refresh(&run)
		if run.Status != models.SyncStatusSucceeded || run.ItemsProcessed != 2 || run.ItemsChanged != 2 {
			t.Fatalf("expected final progress 2/2 after retry, got status=%s %d/%d", run.Status, run.ItemsProcessed, run.ItemsChanged)
		}
	})
}

func TestSyncJobsDeleteCleanlyWhenTargetDeleted(t *testing.T) {
	client := tests.New(t)

	client.Attempt(jobs.SyncChannel{ChannelID: 999999}).AssertDeleted()
	client.Attempt(jobs.SyncAllMinecraftNames{ChannelID: 999999}).AssertDeleted()
	client.Attempt(jobs.SyncUser{UserID: 999999}).AssertDeleted()
}

func TestCleanRequestStatsRespectsConfigurableRetentionWindows(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"REQUEST_STATS_RAW_RETENTION_HOURS":   "48",
		"REQUEST_STATS_HOURLY_RETENTION_DAYS": "30",
	}))
	ctx := client.Context()

	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	ch := client.Create(factories.Channel)

	oldRaw := models.RequestStat{ChannelID: ch.ID, CreatedAt: date.Now(ctx).Add(-49 * time.Hour)}
	freshRaw := models.RequestStat{ChannelID: ch.ID, CreatedAt: date.Now(ctx).Add(-47 * time.Hour)}
	if err := model.Create(ctx, &oldRaw); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &freshRaw); err != nil {
		t.Fatal(err)
	}

	if err := db.Table("request_stats_hourly").Insert(ctx, db.Values{
		"channel_id":     ch.ID,
		"bucket_hour":    now.Add(-31 * 24 * time.Hour).Truncate(time.Hour),
		"endpoint_group": "general",
		"hits":           5,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("request_stats_hourly").Insert(ctx, db.Values{
		"channel_id":     ch.ID,
		"bucket_hour":    now.Add(-29 * 24 * time.Hour).Truncate(time.Hour),
		"endpoint_group": "general",
		"hits":           10,
	}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.CleanRequestStats{}).AssertSucceeded()

	client.AssertDatabaseCount("request_stats", 1)
	client.AssertDatabaseCount("request_stats_hourly", 1)

	run, err := model.Query[models.SyncRun]().WhereEq("job_type", "clean_request_stats").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != models.SyncStatusSucceeded || run.ItemsProcessed != 2 || run.ItemsChanged != 2 {
		t.Fatalf("unexpected clean_request_stats sync_run: %+v", run)
	}
}
