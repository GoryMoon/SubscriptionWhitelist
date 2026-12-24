package actions

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
	"app/services"
)

const (
	trafficLockKey      = "traffic:window:lock"
	trafficPendingKey   = "traffic:window:pending"
	trafficScheduledKey = "traffic:window:scheduled"
)

var (
	// TrafficFlushDelay is the coalescing window before FlushTrafficTicks emits
	// aggregated Reverb traffic events. Overridden only in tests if needed.
	TrafficFlushDelay = 3 * time.Second
	// TrafficMaxRecentSamples caps the recent request feed attached to each
	// AdminTrafficTick payload.
	TrafficMaxRecentSamples = 25
)

type trafficChannelDelta struct {
	Hits               int            `json:"hits"`
	CacheHits          int            `json:"cache_hits"`
	RateLimited        int            `json:"rate_limited"`
	Endpoints          map[string]int `json:"endpoints"`
	RateLimitedByGroup map[string]int `json:"rate_limited_by_group"`
}

type trafficAdminDelta struct {
	Hits        int                    `json:"hits"`
	CacheHits   int                    `json:"cache_hits"`
	RateLimited int                    `json:"rate_limited"`
	Recent      []events.TrafficSample `json:"recent"`
}

type trafficWindow struct {
	BucketAt time.Time                     `json:"bucket_at"`
	Channels map[int64]trafficChannelDelta `json:"channels"`
	Admin    trafficAdminDelta             `json:"admin"`
}

// RecordTrafficSample accumulates a public list hit (200 or 429) in the shared
// cache window under a short lock. It returns true only for the first hit in a
// window so the caller schedules a single delayed FlushTrafficTicks job.
func RecordTrafficSample(ctx context.Context, channelID int64, sample events.TrafficSample) (bool, error) {
	var shouldSchedule bool
	// Serialize concurrent writers across requests/replicas while updating the
	// cache-stored window and claiming the single flush marker.
	lock := cache.Lock(trafficLockKey, 5*time.Second)

	err := lock.BlockRun(ctx, 2*time.Second, func(lockCtx context.Context) error {
		win, ok, err := cache.Get[trafficWindow](lockCtx, trafficPendingKey)
		if err != nil {
			return err
		}
		if !ok || win.Channels == nil {
			win = trafficWindow{
				BucketAt: sample.Timestamp.UTC(),
				Channels: make(map[int64]trafficChannelDelta),
			}
		}

		ch := win.Channels[channelID]
		if ch.Endpoints == nil {
			ch.Endpoints = make(map[string]int)
		}
		if ch.RateLimitedByGroup == nil {
			ch.RateLimitedByGroup = make(map[string]int)
		}
		if sample.RateLimited {
			ch.RateLimited++
			win.Admin.RateLimited++
			group := sample.EndpointGroup
			if group == "" {
				group = "unknown"
			}
			ch.RateLimitedByGroup[group]++
		} else {
			ch.Hits++
			win.Admin.Hits++
			if sample.CacheHit {
				ch.CacheHits++
				win.Admin.CacheHits++
			}
		}
		if sample.Endpoint != "" {
			ch.Endpoints[sample.Endpoint]++
		}
		win.Channels[channelID] = ch

		// Keep only the newest TrafficMaxRecentSamples entries for the admin feed.
		win.Admin.Recent = append(win.Admin.Recent, sample)
		maxSamples := max(1, TrafficMaxRecentSamples)
		if len(win.Admin.Recent) > maxSamples {
			win.Admin.Recent = win.Admin.Recent[len(win.Admin.Recent)-maxSamples:]
		}

		if err := cache.Put(lockCtx, trafficPendingKey, win, 2*time.Minute); err != nil {
			return err
		}

		// Add succeeds only once per flush window, ensuring one delayed flush job.
		shouldSchedule, err = cache.Add(lockCtx, trafficScheduledKey, true, TrafficFlushDelay)
		return err
	})
	if err != nil {
		return false, err
	}

	return shouldSchedule, nil
}

// FlushTrafficTicks drains and clears the pending traffic window under lock,
// then broadcasts ChannelTrafficTick for each active channel and one
// AdminTrafficTick. No events are emitted when the window is empty.
func FlushTrafficTicks(ctx context.Context) (int, error) {
	var win trafficWindow
	var hasWindow bool

	// Hold the lock only long enough to snapshot and clear the cache keys so
	// broadcasts never block incoming public list requests.
	lock := cache.Lock(trafficLockKey, 5*time.Second)
	err := lock.BlockRun(ctx, 2*time.Second, func(lockCtx context.Context) error {
		var err error
		win, hasWindow, err = cache.Get[trafficWindow](lockCtx, trafficPendingKey)
		if err != nil {
			return err
		}
		if err := cache.Forget(lockCtx, trafficPendingKey); err != nil {
			return err
		}
		return cache.Forget(lockCtx, trafficScheduledKey)
	})
	if err != nil {
		return 0, err
	}
	if !hasWindow || (win.Admin.Hits == 0 && win.Admin.RateLimited == 0) {
		return 0, nil
	}

	svc := services.From(ctx)
	channelIDs := slices.Sorted(maps.Keys(win.Channels))
	sent := 0
	var errs []error

	// Deliver every channel tick and the admin tick even if one dispatch fails,
	// since the window was already drained from cache.
	for _, channelID := range channelIDs {
		ch := win.Channels[channelID]
		for _, group := range slices.Sorted(maps.Keys(ch.RateLimitedByGroup)) {
			if err := recordPublicListRateLimited(ctx, channelID, group, ch.RateLimitedByGroup[group], win.BucketAt); err != nil {
				errs = append(errs, err)
			}
		}

		endpoints := ch.Endpoints
		if endpoints == nil {
			endpoints = map[string]int{}
		}
		channelSqid, err := svc.IDs.EncodeChannel(channelID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := event.Dispatch(ctx, events.ChannelTrafficTick{
			ChannelSqid: channelSqid,
			BucketAt:    win.BucketAt,
			Hits:        ch.Hits,
			CacheHits:   ch.CacheHits,
			RateLimited: ch.RateLimited,
			Endpoints:   endpoints,
		}); err != nil {
			errs = append(errs, err)
			continue
		}
		sent++
	}

	recent := win.Admin.Recent
	if recent == nil {
		recent = []events.TrafficSample{}
	}
	if err := event.Dispatch(ctx, events.AdminTrafficTick{
		BucketAt:    win.BucketAt,
		Hits:        win.Admin.Hits,
		CacheHits:   win.Admin.CacheHits,
		RateLimited: win.Admin.RateLimited,
		Recent:      recent,
	}); err != nil {
		errs = append(errs, err)
	} else {
		sent++
	}

	return sent, errors.Join(errs...)
}

// recordPublicListRateLimited increments request_stats_hourly.rate_limited for
// bucketAt's UTC hour bucket (falling back to now when zero) by delta when
// public list requests receive HTTP 429.
func recordPublicListRateLimited(ctx context.Context, channelID int64, endpointGroup string, delta int, bucketAt time.Time) error {
	if delta <= 0 {
		return nil
	}
	if bucketAt.IsZero() {
		bucketAt = date.Now(ctx)
	}
	bucketHour := bucketAt.UTC().Truncate(time.Hour)

	_, err := db.Table("request_stats_hourly").UpsertSet(ctx,
		[]db.Values{{
			"channel_id":     channelID,
			"bucket_hour":    bucketHour,
			"endpoint_group": endpointGroup,
			"hits":           0,
			"cache_hits":     0,
			"rate_limited":   delta,
		}},
		[]string{"channel_id", "bucket_hour", "endpoint_group"},
		db.Values{
			"rate_limited": db.Raw("request_stats_hourly.rate_limited + ?", db.Excluded("rate_limited")),
		},
	)
	return err
}
