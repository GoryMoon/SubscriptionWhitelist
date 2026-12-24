package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/integrations/twitch"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestReverbPrivateChannelAuthorizationMatrix(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test-app",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	ctx := client.Context()
	ids := services.From(ctx).IDs

	owner := client.Create(factories.TwitchUser)
	manager := client.Create(factories.TwitchUser)
	moderator := client.Create(factories.TwitchUser)
	outsider := client.Create(factories.TwitchUser)
	admin := client.Create(factories.TwitchUser.State(factories.Admin))

	ch := client.Create(factories.Channel.For(owner, "owner"))
	client.Create(factories.ChannelMember.For(ch).For(manager, "user"), func(m *models.ChannelMember) {
		m.Role = models.ChannelRoleManager
	})
	client.Create(factories.ChannelMember.For(ch).For(moderator, "user"), func(m *models.ChannelMember) {
		m.Role = models.ChannelRoleModerator
	})

	chSqid, _ := ids.EncodeChannel(ch.ID)
	unknownChSqid, _ := ids.EncodeChannel(999999)
	ownerSqid, _ := ids.EncodeUser(owner.ID)
	outsiderSqid, _ := ids.EncodeUser(outsider.ID)

	authPost := func(user *models.TwitchUser, channelName string) int {
		c := client
		if user != nil {
			c = client.ActingAs(user)
		}
		res := c.Post("/broadcasting/auth", url.Values{
			"socket_id":    {"1234.5678"},
			"channel_name": {channelName},
		})
		return res.Status
	}

	cases := []struct {
		name    string
		user    *models.TwitchUser
		channel string
		want    int
	}{
		// Guests
		{"guest channel", nil, "private-channel." + chSqid, 403},
		{"guest user", nil, "private-users." + ownerSqid, 403},
		{"guest admin", nil, "private-admin.ops", 403},

		// private-channel.{channel_sqid}
		{"owner channel", &owner, "private-channel." + chSqid, 200},
		{"manager channel", &manager, "private-channel." + chSqid, 200},
		{"moderator channel", &moderator, "private-channel." + chSqid, 200},
		{"admin channel", &admin, "private-channel." + chSqid, 200},
		{"outsider channel", &outsider, "private-channel." + chSqid, 403},
		{"unknown channel", &admin, "private-channel." + unknownChSqid, 403},

		// private-users.{user_sqid}
		{"self user channel", &owner, "private-users." + ownerSqid, 200},
		{"other user channel", &owner, "private-users." + outsiderSqid, 403},

		// private-admin.ops
		{"admin ops", &admin, "private-admin.ops", 200},
		{"owner admin ops denied", &owner, "private-admin.ops", 403},
		{"outsider admin ops denied", &outsider, "private-admin.ops", 403},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := authPost(tc.user, tc.channel); got != tc.want {
				t.Errorf("%s: POST /broadcasting/auth %s got %d, want %d", tc.name, tc.channel, got, tc.want)
			}
		})
	}
}

func TestPublicListTrafficTicksCoalesceAndIncludeRateLimits(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	broadcasts := broadcasttest.New(client)
	ctx := client.Context()

	ch1 := client.Create(factories.Channel)
	ch2 := client.Create(factories.Channel)
	sqid1, _ := services.From(ctx).IDs.EncodeChannel(ch1.ID)
	sqid2, _ := services.From(ctx).IDs.EncodeChannel(ch2.ID)

	// Burst of 3 hits across 2 channels (mix of cache miss and cache hit).
	client.Get("/api/" + sqid1 + "/csv").AssertOK()
	client.Get("/api/" + sqid1 + "/csv").AssertOK()
	client.Get("/api/" + sqid2 + "/nl").AssertOK()

	queued.AssertPushedTimes[jobs.FlushTrafficTicks](1)
	queued.AssertPushed(func(job queuetest.Job[jobs.FlushTrafficTicks]) bool {
		return job.Delay == 3*time.Second && job.Queue == jobs.QueueBroadcasts
	})

	client.Attempt(jobs.FlushTrafficTicks{}).AssertSucceeded()

	broadcasts.AssertBroadcasted(func(e events.ChannelTrafficTick, b broadcasttest.Broadcast) bool {
		return e.ChannelSqid == sqid1 && e.Hits == 2 && e.CacheHits == 1 && e.RateLimited == 0 && e.Endpoints["csv"] == 2 &&
			b.Channels[0] == broadcast.Private("channel."+sqid1)
	})
	broadcasts.AssertBroadcasted(func(e events.ChannelTrafficTick, b broadcasttest.Broadcast) bool {
		return e.ChannelSqid == sqid2 && e.Hits == 1 && e.CacheHits == 0 && e.RateLimited == 0 && e.Endpoints["nl"] == 1 &&
			b.Channels[0] == broadcast.Private("channel."+sqid2)
	})
	broadcasts.AssertBroadcasted(func(e events.AdminTrafficTick, b broadcasttest.Broadcast) bool {
		return e.Hits == 3 && e.CacheHits == 1 && e.RateLimited == 0 && len(e.Recent) == 3 &&
			b.Channels[0] == broadcast.Private("admin.ops")
	})

	// Second flush with no new traffic emits nothing.
	client.Attempt(jobs.FlushTrafficTicks{}).AssertSucceeded()
	broadcasts.AssertBroadcastedTimes[events.AdminTrafficTick](1)

	// Trigger a 429 and confirm hourly rollup + tick capture.
	ipClient := client.WithIP("198.51.100.7")
	for range 60 {
		ipClient.Get("/api/" + sqid1 + "/csv").AssertOK()
	}
	ipClient.Get("/api/" + sqid1 + "/csv").AssertTooManyRequests()

	client.Attempt(jobs.FlushTrafficTicks{}).AssertSucceeded()
	broadcasts.AssertBroadcasted(func(e events.ChannelTrafficTick, _ broadcasttest.Broadcast) bool {
		return e.ChannelSqid == sqid1 && e.RateLimited == 1
	})
	broadcasts.AssertBroadcasted(func(e events.AdminTrafficTick, _ broadcasttest.Broadcast) bool {
		return e.RateLimited == 1
	})

	hourly, err := model.Query[models.RequestStatHourly]().
		WhereEq("channel_id", ch1.ID).
		WhereEq("endpoint_group", "general").
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hourly.RateLimited != 1 {
		t.Fatalf("expected request_stats_hourly.rate_limited=1, got %d", hourly.RateLimited)
	}
}

func TestSyncCLICommandsQueueAndInlineExecution(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	ctx := client.Context()

	owner := client.Create(factories.TwitchUser, func(u *models.TwitchUser) { u.Name = "streamerx" })
	ch := client.Create(factories.Channel.For(owner, "owner"))
	sqid, _ := services.From(ctx).IDs.EncodeChannel(ch.ID)

	mc := client.Create(factories.MinecraftUser)
	unlinked := client.Create(factories.ListEntry.For(ch))
	_ = client.Create(factories.ListEntry.For(ch).For(mc, "minecraft"))

	// Lookup by Twitch name, Sqid, and numeric ID.
	client.Command("sync:channel StreamerX").AssertSuccessful()
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncChannel]) bool {
		return job.Job.ChannelID == ch.ID
	})

	client.Command("sync:mc-names " + sqid).AssertSuccessful()
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncAllMinecraftNames]) bool {
		return job.Job.ChannelID == ch.ID && len(job.Job.EntryIDs) == 1 && job.Job.EntryIDs[0] == unlinked.ID
	})

	client.Command("sync:mc-uuids").AssertSuccessful()
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncMinecraftUuids]) bool {
		return len(job.Job.MinecraftUserIDs) == 0
	})

	client.Command("sync:mc-uuids " + sqid).AssertSuccessful()
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncMinecraftUuids]) bool {
		return len(job.Job.MinecraftUserIDs) == 1 && job.Job.MinecraftUserIDs[0] == mc.ID
	})

	// Inline --sync runs immediately without pushing to the queue.
	client.Command("sync:channel unknown_streamer_404").AssertFailed()

	emptyCh := client.Create(factories.Channel)
	emptySqid, _ := services.From(ctx).IDs.EncodeChannel(emptyCh.ID)
	client.Command("sync:mc-names " + emptySqid).AssertSuccessful()
}

func TestSyncChannelInlineFlagRunsWithoutQueueing(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database"))
	broadcasts := broadcasttest.New(client)
	ctx := client.Context()

	inlineSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/helix/subscriptions" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer inlineSrv.Close()

	services.From(ctx).Twitch = twitch.NewClient(twitch.Config{
		ClientID:     "tw-id",
		ClientSecret: "tw-secret",
		OAuthBaseURL: inlineSrv.URL + "/oauth2",
		HelixBaseURL: inlineSrv.URL + "/helix",
	})

	inlineCh := client.Create(factories.Channel)
	inlineSqid, _ := services.From(ctx).IDs.EncodeChannel(inlineCh.ID)
	client.Create(factories.ListEntry.For(inlineCh))

	client.Command("sync:channel --sync " + inlineSqid).AssertSuccessful()
	client.Refresh(&inlineCh)
	if inlineCh.LastSyncedAt == nil {
		t.Fatalf("expected inline --sync to update last_synced_at immediately")
	}
	client.AssertDatabaseCount("jobs", 0)
	broadcasts.AssertBroadcastedTimes[events.SubSyncDone](1)
}

func TestScheduleListRegistersAllSublistTasks(t *testing.T) {
	client := tests.New(t)
	res := client.Command("schedule:list").AssertSuccessful()

	out := res.Stdout + res.Stderr
	for _, task := range []string{
		"sync-channels-daily",
		"sync-channels-twice-weekly",
		"sync-channels-weekly",
		"sync-minecraft-uuids",
		"clean-request-stats",
	} {
		if !strings.Contains(out, task) {
			t.Errorf("schedule:list missing %q; output:\n%s", task, out)
		}
	}
}
