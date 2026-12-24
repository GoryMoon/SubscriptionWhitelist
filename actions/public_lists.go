package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/conv"
	"app/support/patreonfilter"
)

const (
	listVersionTTL     = 7 * 24 * time.Hour
	standardListTTL    = 30 * time.Minute
	patreonListTTL     = 5 * time.Minute
	listComputeTimeout = 15 * time.Second

	contentTypeCSV   = "text/csv; charset=UTF-8"
	contentTypePlain = "text/plain; charset=UTF-8"
	contentTypeJSON  = "application/json; charset=UTF-8"
)

// ListFormatKey identifies a canonical public list endpoint format.
type ListFormatKey string

const (
	FormatCSV               ListFormatKey = "csv"
	FormatNL                ListFormatKey = "nl"
	FormatJSON              ListFormatKey = "json"
	FormatMinecraftCSV      ListFormatKey = "minecraft/csv"
	FormatMinecraftNL       ListFormatKey = "minecraft/nl"
	FormatMinecraftTwitchNL ListFormatKey = "minecraft/twitch/nl"
	FormatMinecraftJSON     ListFormatKey = "minecraft/json"
	FormatMinecraftUUIDCSV  ListFormatKey = "minecraft/uuid/csv"
	FormatMinecraftUUIDNL   ListFormatKey = "minecraft/uuid/nl"
	FormatMinecraftUUIDJSON ListFormatKey = "minecraft/uuid/json"
	FormatMinecraftAllow    ListFormatKey = "minecraft/allowlist"
	FormatSteamCSV          ListFormatKey = "steam/csv"
	FormatSteamNL           ListFormatKey = "steam/nl"
	FormatSteamJSON         ListFormatKey = "steam/json"
	FormatPatreonCSV        ListFormatKey = "patreon/csv"
	FormatPatreonNL         ListFormatKey = "patreon/nl"
	FormatPatreonJSON       ListFormatKey = "patreon/json"
)

// ListFormat describes a canonical public list endpoint format and its legacy alias.
type ListFormat struct {
	Key           ListFormatKey
	LegacyAlias   string
	ContentType   string
	TTL           time.Duration
	EndpointGroup string
	Relations     []string
	IsPatreon     bool
}

// PublicListFormats is the single ordered catalog of all supported public list endpoints.
var PublicListFormats = []ListFormat{
	// General
	{Key: FormatCSV, ContentType: contentTypeCSV, TTL: standardListTTL, EndpointGroup: "general"},
	{Key: FormatNL, ContentType: contentTypePlain, TTL: standardListTTL, EndpointGroup: "general"},
	{Key: FormatJSON, LegacyAlias: "json_array", ContentType: contentTypeJSON, TTL: standardListTTL, EndpointGroup: "general"},

	// Minecraft
	{Key: FormatMinecraftCSV, LegacyAlias: "minecraft_csv", ContentType: contentTypeCSV, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},
	{Key: FormatMinecraftNL, LegacyAlias: "minecraft_nl", ContentType: contentTypePlain, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},
	{Key: FormatMinecraftTwitchNL, LegacyAlias: "minecraft_twitch_nl", ContentType: contentTypePlain, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft", "user"}},
	{Key: FormatMinecraftJSON, LegacyAlias: "minecraft_json_array", ContentType: contentTypeJSON, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},
	{Key: FormatMinecraftUUIDCSV, LegacyAlias: "minecraft_uuid_csv", ContentType: contentTypeCSV, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},
	{Key: FormatMinecraftUUIDNL, LegacyAlias: "minecraft_uuid_nl", ContentType: contentTypePlain, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},
	{Key: FormatMinecraftUUIDJSON, LegacyAlias: "minecraft_uuid_json_array", ContentType: contentTypeJSON, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},
	{Key: FormatMinecraftAllow, LegacyAlias: "minecraft_whitelist", ContentType: contentTypeJSON, TTL: standardListTTL, EndpointGroup: "minecraft", Relations: []string{"minecraft"}},

	// Steam
	{Key: FormatSteamCSV, LegacyAlias: "steam_csv", ContentType: contentTypeCSV, TTL: standardListTTL, EndpointGroup: "steam", Relations: []string{"steam"}},
	{Key: FormatSteamNL, LegacyAlias: "steam_nl", ContentType: contentTypePlain, TTL: standardListTTL, EndpointGroup: "steam", Relations: []string{"steam"}},
	{Key: FormatSteamJSON, LegacyAlias: "steam_json_array", ContentType: contentTypeJSON, TTL: standardListTTL, EndpointGroup: "steam", Relations: []string{"steam"}},

	// Patreon
	{Key: FormatPatreonCSV, LegacyAlias: "patreon_csv", ContentType: contentTypeCSV, TTL: patreonListTTL, EndpointGroup: "patreon", IsPatreon: true},
	{Key: FormatPatreonNL, LegacyAlias: "patreon_nl", ContentType: contentTypePlain, TTL: patreonListTTL, EndpointGroup: "patreon", IsPatreon: true},
	{Key: FormatPatreonJSON, LegacyAlias: "patreon_json_array", ContentType: contentTypeJSON, TTL: patreonListTTL, EndpointGroup: "patreon", IsPatreon: true},
}

// PublicListResult holds the rendered response body and metadata for a public list call.
type PublicListResult struct {
	Body        string
	ContentType string
	CacheHit    bool
}

type allowlistEntry struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// RenderPublicList retrieves a channel's public list from cache or computes it under singleflight.
func RenderPublicList(ctx context.Context, channel *models.Channel, spec ListFormat, query url.Values) (PublicListResult, error) {
	svc := services.From(ctx)

	// Resolve the list version and filter to build the cache key.
	version, err := resolveListVersion(ctx, svc, channel)
	if err != nil {
		return PublicListResult{}, err
	}

	var filter patreonfilter.Filter
	cacheKey := fmt.Sprintf("list:%d:v%d:%s", channel.ID, version, spec.Key)
	if spec.IsPatreon {
		filter = patreonfilter.Parse(query)
		cacheKey += ":" + filter.CacheKey()
	}

	// Check cache in case another caller populated it right before entering singleflight.
	if body, ok, err := cache.Get[string](ctx, cacheKey); err != nil {
		return PublicListResult{}, err
	} else if ok {
		return PublicListResult{
			Body:        body,
			ContentType: spec.ContentType,
			CacheHit:    true,
		}, nil
	}

	type flightResult struct {
		body string
		hit  bool
	}

	// Coalesced singleflight waiters intentionally share hit: false (they missed
	// the cache, even though only the leader hits the database/Patreon API).
	val, err, _ := svc.ListFlight.Do(cacheKey, func() (any, error) {
		workCtx, cancel := detachedTimeout(ctx)
		defer cancel()

		// Re-check cache in case another caller populated it right before entering singleflight.
		if body, ok, err := cache.Get[string](workCtx, cacheKey); err != nil {
			return nil, err
		} else if ok {
			return flightResult{body: body, hit: true}, nil
		}

		body, err := computePublicList(workCtx, channel, spec, filter)
		if err != nil {
			return nil, err
		}

		if err := cache.Put(workCtx, cacheKey, body, spec.TTL); err != nil {
			return nil, err
		}

		return flightResult{body: body, hit: false}, nil
	})
	if err != nil {
		return PublicListResult{}, err
	}

	res := val.(flightResult)
	return PublicListResult{
		Body:        res.body,
		ContentType: spec.ContentType,
		CacheHit:    res.hit,
	}, nil
}

// RecordPublicListHit increments channel.requests, inserts a raw request_stats row,
// and upserts the hourly rollup bucket.
func RecordPublicListHit(ctx context.Context, channelID int64, endpoint, endpointGroup string, cacheHit bool, userAgent, ip string) error {
	now := date.Now(ctx).UTC()
	bucketHour := now.Truncate(time.Hour)

	if _, err := db.Table("channels").WhereEq("id", channelID).Increment(ctx, "requests", 1); err != nil {
		return err
	}

	stat := models.RequestStat{
		ChannelID: channelID,
		Endpoint:  conv.OptionalString(endpoint, 64),
		CacheHit:  cacheHit,
		Agent:     conv.OptionalString(userAgent, 0),
		IP:        conv.OptionalString(ip, 64),
		CreatedAt: now,
	}
	if err := model.Create(ctx, &stat); err != nil {
		return err
	}

	_, err := db.Table("request_stats_hourly").UpsertSet(ctx,
		[]db.Values{{
			"channel_id":     channelID,
			"bucket_hour":    bucketHour,
			"endpoint_group": endpointGroup,
			"hits":           1,
			"cache_hits":     conv.BoolInt(cacheHit),
			"rate_limited":   0,
		}},
		[]string{"channel_id", "bucket_hour", "endpoint_group"},
		db.Values{
			"hits":       db.Raw("request_stats_hourly.hits + ?", db.Excluded("hits")),
			"cache_hits": db.Raw("request_stats_hourly.cache_hits + ?", db.Excluded("cache_hits")),
		},
	)
	return err
}

func resolveListVersion(ctx context.Context, svc *services.Services, channel *models.Channel) (int64, error) {
	if !channel.ListDirty {
		return currentListVersion(ctx, channel.ID)
	}

	val, err, _ := svc.ListFlight.Do(fmt.Sprintf("dirty:%d", channel.ID), func() (any, error) {
		workCtx, cancel := detachedTimeout(ctx)
		defer cancel()

		var ver int64
		lock := cache.Lock(fmt.Sprintf("list:dirty:%d", channel.ID), 10*time.Second)
		err := lock.BlockRun(workCtx, 5*time.Second, func(lockCtx context.Context) error {
			affected, err := db.Table("channels").
				WhereEq("id", channel.ID).
				WhereEq("list_dirty", true).
				Update(lockCtx, db.Values{"list_dirty": false})
			if err != nil {
				return err
			}
			if affected > 0 {
				ver, err = invalidateChannelListCache(lockCtx, channel.ID)
				if err != nil {
					// Best-effort revert so the next request retries cache invalidation
					// without holding a DB transaction open across Redis I/O.
					_, _ = db.Table("channels").
						WhereEq("id", channel.ID).
						Update(lockCtx, db.Values{"list_dirty": true})
				}
			} else {
				ver, err = currentListVersion(lockCtx, channel.ID)
			}
			return err
		})
		return ver, err
	})
	if err != nil {
		return 0, err
	}

	channel.ListDirty = false
	return val.(int64), nil
}

func invalidateChannelListCache(ctx context.Context, channelID int64) (int64, error) {
	key := listVersionKey(channelID)
	next := date.Now(ctx).UTC().UnixNano()
	cur, ok, err := cache.Get[int64](ctx, key)
	if err != nil {
		return 0, err
	}
	if ok && next <= cur {
		next = cur + 1
	}
	if err := cache.Put(ctx, key, next, listVersionTTL); err != nil {
		return 0, err
	}
	return next, nil
}

func currentListVersion(ctx context.Context, channelID int64) (int64, error) {
	ver, _, err := cache.Get[int64](ctx, listVersionKey(channelID))
	return ver, err
}

func listVersionKey(channelID int64) string {
	return fmt.Sprintf("list:ver:%d", channelID)
}

func computePublicList(ctx context.Context, channel *models.Channel, spec ListFormat, filter patreonfilter.Filter) (string, error) {
	if spec.IsPatreon {
		names, err := services.From(ctx).Patreon.FetchMemberNames(ctx, channel, filter)
		if err != nil {
			return "", err
		}
		return formatStrings(spec, names)
	}

	q := model.Query[models.ListEntry]().
		WhereEq("channel_id", channel.ID).
		OrderBy("id")

	if channel.GracePeriodHours <= 0 {
		q = q.WhereEq("valid", true)
	}

	if len(spec.Relations) > 0 {
		q = q.With(spec.Relations...)
	}

	entries, err := q.Get(ctx)
	if err != nil {
		return "", err
	}

	now := date.Now(ctx)
	valid := make([]models.ListEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsEffectivelyValid(now, channel.GracePeriodHours) {
			valid = append(valid, entry)
		}
	}

	switch spec.Key {
	case FormatCSV, FormatNL, FormatJSON:
		return formatStrings(spec, collectStrings(valid, func(e models.ListEntry) (string, bool) {
			return e.Username, true
		}))

	case FormatMinecraftCSV, FormatMinecraftNL, FormatMinecraftJSON:
		return formatStrings(spec, collectStrings(valid, func(e models.ListEntry) (string, bool) {
			if e.Minecraft == nil {
				return "", false
			}
			return e.Minecraft.Username, true
		}))

	case FormatMinecraftTwitchNL:
		names := collectStrings(valid, func(e models.ListEntry) (string, bool) {
			if e.Minecraft == nil {
				return "", false
			}
			mcName := e.Minecraft.Username
			if e.User == nil || strings.EqualFold(mcName, e.User.DisplayName) {
				return mcName, true
			}
			return mcName + ":" + e.User.DisplayName, true
		})
		return formatStrings(spec, names)

	case FormatMinecraftUUIDCSV, FormatMinecraftUUIDNL, FormatMinecraftUUIDJSON:
		return formatStrings(spec, collectStrings(valid, func(e models.ListEntry) (string, bool) {
			if e.Minecraft == nil {
				return "", false
			}
			return e.Minecraft.UUID, true
		}))

	case FormatMinecraftAllow:
		items := make([]allowlistEntry, 0, len(valid))
		for _, entry := range valid {
			if entry.Minecraft != nil {
				items = append(items, allowlistEntry{
					UUID: entry.Minecraft.UUID,
					Name: entry.Minecraft.Username,
				})
			}
		}
		b, err := json.Marshal(items)
		if err != nil {
			return "", err
		}
		return string(b), nil

	case FormatSteamCSV, FormatSteamNL, FormatSteamJSON:
		return formatStrings(spec, collectStrings(valid, func(e models.ListEntry) (string, bool) {
			if e.Steam == nil {
				return "", false
			}
			return e.Steam.SteamID, true
		}))

	default:
		return "", fmt.Errorf("actions: unsupported list format %q", spec.Key)
	}
}

func formatStrings(spec ListFormat, items []string) (string, error) {
	if items == nil {
		items = []string{}
	}

	switch spec.ContentType {
	case contentTypeCSV:
		return strings.Join(items, ","), nil
	case contentTypePlain:
		return strings.Join(items, "\n"), nil
	case contentTypeJSON:
		b, err := json.Marshal(items)
		if err != nil {
			return "", err
		}
		return string(b), nil
	default:
		return "", fmt.Errorf("actions: unknown content type %q for format %q", spec.ContentType, spec.Key)
	}
}

func collectStrings(entries []models.ListEntry, pick func(models.ListEntry) (string, bool)) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if s, ok := pick(entry); ok {
			out = append(out, s)
		}
	}
	return out
}

func detachedTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), listComputeTimeout)
}
