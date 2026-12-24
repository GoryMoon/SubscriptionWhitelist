package feature_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/support/patreonfilter"
	"app/tests"
)

type stubPatreonProvider struct {
	mu      sync.Mutex
	calls   atomic.Int32
	last    patreonfilter.Filter
	members []string
	delay   time.Duration
}

func (s *stubPatreonProvider) FetchMemberNames(_ context.Context, _ *models.Channel, filter patreonfilter.Filter) ([]string, error) {
	s.calls.Add(1)
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	s.mu.Lock()
	s.last = filter
	out := append([]string(nil), s.members...)
	s.mu.Unlock()
	return out, nil
}

func TestPublicListAllCanonicalAndLegacyRoutesOnBothPrefixes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	patreonStub := &stubPatreonProvider{members: []string{"PatOne", "PatTwo"}}
	services.From(ctx).Patreon = patreonStub

	legacyHash := "kKVO8Qo42qabGB0ApwaEn"
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = false // Disabled channels must still return 200 OK.
		c.LegacyHashid = &legacyHash
	})

	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Index-0 entry is invalid: regression test for v1 PHP sparse-key JSON object bug.
	client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
		e.Username = "expired_first"
		e.Valid = false
	})

	userAlice := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.DisplayName = "AliceTTV"
	})
	mcAlice := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) {
		m.UUID = "069a79f4-44e9-4726-a5be-fca90e38aaf5"
		m.Username = "AliceMC"
	})
	steamAlice := client.Create(factories.SteamUser.For(userAlice, "user"), func(s *models.SteamUser) {
		s.SteamID = "76561198000000001"
	})
	client.Create(factories.ListEntry.For(ch).For(userAlice, "user").For(mcAlice, "minecraft").For(steamAlice, "steam"), func(e *models.ListEntry) {
		e.Username = "alice"
		e.Valid = true
	})

	userBob := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.DisplayName = "bobmc" // Case-insensitive match with BobMC -> omit ":twitch".
	})
	mcBob := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) {
		m.UUID = "853c80ef-3c37-49fd-aa49-938b674adae6"
		m.Username = "BobMC"
	})
	steamBob := client.Create(factories.SteamUser.For(userBob, "user"), func(s *models.SteamUser) {
		s.SteamID = "76561198000000002"
	})
	client.Create(factories.ListEntry.For(ch).For(userBob, "user").For(mcBob, "minecraft").For(steamBob, "steam"), func(e *models.ListEntry) {
		e.Username = "bob"
		e.Valid = true
	})

	// Custom entry with no Twitch user and no Steam/MC.
	client.Create(factories.ListEntry.For(ch).State(factories.CustomEntry), func(e *models.ListEntry) {
		e.Username = "charlie"
		e.Valid = true
		e.UserID = nil
		e.User = nil
	})

	// Custom entry with MC only (no Twitch user) -> minecraft/twitch/nl omits ":twitch".
	mcDave := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) {
		m.UUID = "61699b2e-d327-4a01-9f1e-0ea8c3f06bc6"
		m.Username = "DaveMC"
	})
	daveEntry := client.Create(factories.ListEntry.For(ch).For(mcDave, "minecraft").State(factories.CustomEntry), func(e *models.ListEntry) {
		e.Username = "dave"
		e.Valid = true
		e.UserID = nil
		e.User = nil
	})
	if daveEntry.UserID != nil {
		if _, err := db.Table("list_entries").WhereEq("id", daveEntry.ID).Update(ctx, db.Values{"user_id": nil}); err != nil {
			t.Fatal(err)
		}
	}

	cases := []struct {
		canonical   string
		legacy      string
		contentType string
		body        string
	}{
		{"csv", "csv", "text/csv; charset=UTF-8", "alice,bob,charlie,dave"},
		{"nl", "nl", "text/plain; charset=UTF-8", "alice\nbob\ncharlie\ndave"},
		{"json", "json_array", "application/json; charset=UTF-8", `["alice","bob","charlie","dave"]`},
		{"minecraft/csv", "minecraft_csv", "text/csv; charset=UTF-8", "AliceMC,BobMC,DaveMC"},
		{"minecraft/nl", "minecraft_nl", "text/plain; charset=UTF-8", "AliceMC\nBobMC\nDaveMC"},
		{"minecraft/twitch/nl", "minecraft_twitch_nl", "text/plain; charset=UTF-8", "AliceMC:AliceTTV\nBobMC\nDaveMC"},
		{"minecraft/json", "minecraft_json_array", "application/json; charset=UTF-8", `["AliceMC","BobMC","DaveMC"]`},
		{"minecraft/uuid/csv", "minecraft_uuid_csv", "text/csv; charset=UTF-8", "069a79f4-44e9-4726-a5be-fca90e38aaf5,853c80ef-3c37-49fd-aa49-938b674adae6,61699b2e-d327-4a01-9f1e-0ea8c3f06bc6"},
		{"minecraft/uuid/nl", "minecraft_uuid_nl", "text/plain; charset=UTF-8", "069a79f4-44e9-4726-a5be-fca90e38aaf5\n853c80ef-3c37-49fd-aa49-938b674adae6\n61699b2e-d327-4a01-9f1e-0ea8c3f06bc6"},
		{"minecraft/uuid/json", "minecraft_uuid_json_array", "application/json; charset=UTF-8", `["069a79f4-44e9-4726-a5be-fca90e38aaf5","853c80ef-3c37-49fd-aa49-938b674adae6","61699b2e-d327-4a01-9f1e-0ea8c3f06bc6"]`},
		{"minecraft/allowlist", "minecraft_whitelist", "application/json; charset=UTF-8", `[{"uuid":"069a79f4-44e9-4726-a5be-fca90e38aaf5","name":"AliceMC"},{"uuid":"853c80ef-3c37-49fd-aa49-938b674adae6","name":"BobMC"},{"uuid":"61699b2e-d327-4a01-9f1e-0ea8c3f06bc6","name":"DaveMC"}]`},
		{"steam/csv", "steam_csv", "text/csv; charset=UTF-8", "76561198000000001,76561198000000002"},
		{"steam/nl", "steam_nl", "text/plain; charset=UTF-8", "76561198000000001\n76561198000000002"},
		{"steam/json", "steam_json_array", "application/json; charset=UTF-8", `["76561198000000001","76561198000000002"]`},
		{"patreon/csv", "patreon_csv", "text/csv; charset=UTF-8", "PatOne,PatTwo"},
		{"patreon/nl", "patreon_nl", "text/plain; charset=UTF-8", "PatOne\nPatTwo"},
		{"patreon/json", "patreon_json_array", "application/json; charset=UTF-8", `["PatOne","PatTwo"]`},
	}

	ipIdx := 0
	for _, prefix := range []string{"/list", "/api"} {
		for _, tc := range cases {
			for _, idVariant := range []struct {
				id   string
				path string
			}{
				{sqid, tc.canonical},
				{legacyHash, tc.legacy},
			} {
				ipIdx++
				// Use distinct client IPs so this matrix test doesn't trip the 60/min limiter.
				clientIP := "10.0." + strconv.Itoa(ipIdx/200) + "." + strconv.Itoa(ipIdx%200+1)
				urlPath := prefix + "/" + idVariant.id + "/" + idVariant.path
				res := client.WithIP(clientIP).
					WithHeader("Origin", "https://example.com").
					Get(urlPath).
					AssertOK().
					AssertHeader("Content-Type", tc.contentType).
					AssertHeader("Access-Control-Allow-Origin", "*")

				if got := res.Header.Get("ETag"); got != "" {
					t.Errorf("GET %s unexpectedly returned ETag %q", urlPath, got)
				}
				if got := res.Body; got != tc.body {
					t.Errorf("GET %s body = %q, want %q", urlPath, got, tc.body)
				}
			}
		}
	}
}

func TestPublicListEmptyChannelReturnsValidJSONArrays(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	for _, ep := range []string{"json", "minecraft/json", "minecraft/uuid/json", "minecraft/allowlist", "steam/json", "patreon/json"} {
		res := client.Get("/api/" + sqid + "/" + ep).AssertOK()
		if got := res.Body; got != "[]" {
			t.Errorf("%s body = %q, want %q", ep, got, "[]")
		}
	}
}

func TestPublicListGracePeriodAndTimeTravel(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.GracePeriodHours = 24
	})
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	invAt := date.Now(ctx).Add(-2 * time.Hour)
	client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
		e.Username = "active_user"
		e.Valid = true
	})
	client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
		e.Username = "grace_user"
		e.Valid = false
		e.InvalidatedAt = &invAt
	})

	if got := client.Get("/api/" + sqid + "/csv").AssertOK().Body; got != "active_user,grace_user" {
		t.Fatalf("within grace period got %q, want %q", got, "active_user,grace_user")
	}

	// Expire both the grace window (22h left) and the 30m cache.
	client.Travel(25 * time.Hour)
	if got := client.Get("/api/" + sqid + "/csv").AssertOK().Body; got != "active_user" {
		t.Fatalf("after grace period got %q, want %q", got, "active_user")
	}
}

func TestPublicListCacheInvalidationAndStatsRecording(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	client.Refresh(&ch)
	initialUpdatedAt := ch.UpdatedAt

	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
		e.Username = "first"
		e.Valid = true
	})

	// First request: cache miss.
	if got := client.WithHeader("User-Agent", "TestAgent/1.0").Get("/api/" + sqid + "/csv").AssertOK().Body; got != "first" {
		t.Fatalf("first body = %q, want %q", got, "first")
	}

	// Add second entry without marking dirty -> cache hit still returns "first".
	client.Create(factories.ListEntry.For(ch), func(e *models.ListEntry) {
		e.Username = "second"
		e.Valid = true
	})
	if got := client.WithHeader("User-Agent", "TestAgent/1.0").Get("/api/" + sqid + "/csv?ignored=123").AssertOK().Body; got != "first" {
		t.Fatalf("cached body = %q, want %q", got, "first")
	}

	// Mark list_dirty = true -> next request invalidates version & recomputes.
	if _, err := db.Table("channels").WhereEq("id", ch.ID).Update(ctx, db.Values{"list_dirty": true}); err != nil {
		t.Fatal(err)
	}
	if got := client.WithHeader("User-Agent", "TestAgent/1.0").Get("/api/" + sqid + "/csv").AssertOK().Body; got != "first,second" {
		t.Fatalf("refreshed body = %q, want %q", got, "first,second")
	}

	reloaded, err := model.Find[models.Channel](ctx, ch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ListDirty {
		t.Error("expected list_dirty to be cleared after refresh")
	}
	if reloaded.Requests != 3 {
		t.Errorf("channel.requests = %d, want 3", reloaded.Requests)
	}
	if !reloaded.UpdatedAt.Equal(initialUpdatedAt) {
		t.Errorf("channel.updated_at changed from %v to %v on read hits", initialUpdatedAt, reloaded.UpdatedAt)
	}

	stats, err := model.Query[models.RequestStat]().
		WhereEq("channel_id", ch.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 3 {
		t.Fatalf("request_stats count = %d, want 3", len(stats))
	}
	wantHits := []bool{false, true, false}
	for i, st := range stats {
		if st.Endpoint == nil || *st.Endpoint != "csv" {
			t.Errorf("stats[%d].Endpoint = %v, want %q", i, st.Endpoint, "csv")
		}
		if st.Agent == nil || *st.Agent != "TestAgent/1.0" {
			t.Errorf("stats[%d].Agent = %v, want %q", i, st.Agent, "TestAgent/1.0")
		}
		if st.CacheHit != wantHits[i] {
			t.Errorf("stats[%d].CacheHit = %v, want %v", i, st.CacheHit, wantHits[i])
		}
	}

	hourly, err := model.Query[models.RequestStatHourly]().
		WhereEq("channel_id", ch.ID).
		WhereEq("endpoint_group", "general").
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hourly.Hits != 3 || hourly.CacheHits != 1 {
		t.Errorf("hourly = (hits:%d, cache_hits:%d), want (3, 1)", hourly.Hits, hourly.CacheHits)
	}
}

func TestPublicListSingleflightCoalescesPatreonMisses(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	stub := &stubPatreonProvider{
		members: []string{"Supporter"},
		delay:   40 * time.Millisecond,
	}
	services.From(ctx).Patreon = stub

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 6
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/"+sqid+"/patreon/json?py=1&t=gold&min=500", nil)
			req.RemoteAddr = "10.99.0." + strconv.Itoa(idx+1) + ":1234"
			res := client.Do(req).AssertOK()
			if got := res.Body; got != `["Supporter"]` {
				t.Errorf("worker %d body = %q, want %q", idx, got, `["Supporter"]`)
			}
		}(i)
	}
	wg.Wait()

	if calls := stub.calls.Load(); calls != 1 {
		t.Errorf("expected singleflight to coalesce into 1 Patreon call, got %d", calls)
	}

	// Equivalent tier query (without ignored min) must hit cache.
	client.WithIP("10.99.0.50").Get("/api/" + sqid + "/patreon/json?py=1&t=gold").AssertOK()
	if calls := stub.calls.Load(); calls != 1 {
		t.Errorf("expected equivalent tier filter to hit cache, got %d calls", calls)
	}

	// Different py value must miss cache.
	client.WithIP("10.99.0.51").Get("/api/" + sqid + "/patreon/json?py=0&t=gold").AssertOK()
	if calls := stub.calls.Load(); calls != 2 {
		t.Errorf("expected different filter to miss cache, got %d calls", calls)
	}
}

func TestPublicListNotFoundErrorPayloads(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	for _, prefix := range []string{"/list", "/api"} {
		client.Get(prefix + "/doesnotexist/csv").AssertNotFound().AssertJSON(map[string]string{"message": "Id not found"})
		client.Get(prefix + "/" + sqid + "/unknown_endpoint").AssertNotFound().AssertJSON(map[string]string{"message": "Invalid endpoint"})
		client.Get(prefix + "/").AssertNotFound().AssertJSON(map[string]string{"message": "Not Found"})
		client.Get(prefix + "/" + sqid + "/").AssertNotFound().AssertJSON(map[string]string{"message": "Not Found"})
	}
}

func TestPublicListRateLimiting(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	ipClient := client.WithIP("203.0.113.42")
	for range 60 {
		ipClient.Get("/api/" + sqid + "/csv").AssertOK()
	}

	res := ipClient.Get("/api/"+sqid+"/csv").
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Remaining", "0")

	if got := res.Header.Get("Retry-After"); got == "" {
		t.Error("expected Retry-After header on 429 response")
	}

	// Another IP is unaffected.
	client.WithIP("203.0.113.43").Get("/api/" + sqid + "/csv").AssertOK()

	// Legacy /list/* prefix also returns JSON on 429.
	listIP := client.WithIP("203.0.113.44")
	for range 60 {
		listIP.Get("/list/" + sqid + "/csv").AssertOK()
	}
	list429 := listIP.Get("/list/" + sqid + "/csv").AssertTooManyRequests()
	if ct := list429.Header.Get("Content-Type"); ct == "" || (ct != "application/json" && ct != "application/json; charset=UTF-8") {
		t.Errorf("GET /list/%s/csv 429 Content-Type = %q, want JSON", sqid, ct)
	}
}

func TestPublicListCORSPreflightOnBothPrefixes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	ch := client.Create(factories.Channel)
	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	for _, prefix := range []string{"/api", "/list"} {
		req := httptest.NewRequest(http.MethodOptions, prefix+"/"+sqid+"/csv", nil)
		req.Header.Set("Origin", "https://example.com")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)

		res := client.Do(req).AssertHeader("Access-Control-Allow-Origin", "*")
		if res.Status != http.StatusNoContent && res.Status != http.StatusOK {
			t.Errorf("OPTIONS %s/%s/csv status = %d, want 200 or 204", prefix, sqid, res.Status)
		}
	}
}
