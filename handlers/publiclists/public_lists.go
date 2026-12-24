package publiclists

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/jobs"
	"app/services"
)

func Show(spec actions.ListFormat) web.Handler {
	return func(r *web.Request) *web.Response {
		publicID := r.PathValue("id")
		channel, err := actions.FindChannelByPublicID(r, publicID)
		if errors.Is(err, sql.ErrNoRows) {
			return web.JSON(map[string]string{"message": "Id not found"}).WithStatus(http.StatusNotFound)
		}
		if err != nil {
			return web.Fail(err)
		}

		result, err := actions.RenderPublicList(r, channel, spec, r.URL.Query())
		if err != nil {
			return web.Fail(err)
		}

		if err := actions.RecordPublicListHit(r, channel.ID, string(spec.Key), spec.EndpointGroup, result.CacheHit, r.UserAgent(), r.IP()); err != nil {
			return web.Fail(err)
		}

		recordTraffic(r, channel.ID, string(spec.Key), spec.EndpointGroup, result.CacheHit, false, http.StatusOK)

		return web.Text(result.Body).WithHeader("Content-Type", result.ContentType)
	}
}

// RecordRateLimits wraps ThrottlePerMinute on public list routes to capture
// HTTP 429 responses in request_stats_hourly and the coalesced Reverb traffic
// buffer. Format is supplied per route (nil on the fallback route).
type RecordRateLimits struct {
	Format *actions.ListFormat
}

// Handle forwards the request and, when throttled with HTTP 429, records the
// rate-limited hit on a best-effort basis without altering the response.
func (m RecordRateLimits) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || res.Status != http.StatusTooManyRequests {
		return res
	}

	publicID := r.PathValue("id")
	channel, err := actions.FindChannelByPublicID(r, publicID)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.WarnContext(r, "failed to resolve channel for 429 stats", "public_id", publicID, "error", err)
		}
		return res
	}

	endpoint, group := "unknown", "unknown"
	if m.Format != nil {
		endpoint = string(m.Format.Key)
		group = m.Format.EndpointGroup
	}
	if err := actions.RecordPublicListRateLimited(r, channel.ID, group); err != nil {
		slog.WarnContext(r, "failed to record rate-limited stat", "channel_id", channel.ID, "error", err)
	}

	recordTraffic(r, channel.ID, endpoint, group, false, true, http.StatusTooManyRequests)
	return res
}

// recordTraffic appends a public list event (200 or 429) to the 3-second
// coalesced traffic window and schedules FlushTrafficTicks on the first event.
// Failures are logged and swallowed so metrics never break public list calls.
func recordTraffic(r *web.Request, channelID int64, endpoint, endpointGroup string, cacheHit, rateLimited bool, status int) {
	channelSqid, err := services.From(r).IDs.EncodeChannel(channelID)
	if err != nil {
		slog.WarnContext(r, "failed to encode channel sqid for traffic sample", "channel_id", channelID, "error", err)
		return
	}

	shouldSchedule, err := actions.RecordTrafficSample(r, channelID, events.TrafficSample{
		Timestamp:     date.Now(r).UTC(),
		ChannelSqid:   channelSqid,
		Endpoint:      endpoint,
		EndpointGroup: endpointGroup,
		CacheHit:      cacheHit,
		RateLimited:   rateLimited,
		UserAgent:     r.UserAgent(),
		Status:        status,
	})
	if err != nil {
		slog.WarnContext(r, "failed to record traffic sample", "channel_id", channelID, "error", err)
		return
	}

	if shouldSchedule {
		if _, err := queue.Delay(actions.TrafficFlushDelay).Dispatch(r, jobs.FlushTrafficTicks{}); err != nil {
			slog.WarnContext(r, "failed to schedule traffic tick flush", "error", err)
		}
	}
}

func InvalidEndpoint(r *web.Request) *web.Response {
	if strings.Trim(r.PathValue("fallback"), "/") == "" {
		return NotFound(r)
	}

	return web.JSON(map[string]string{"message": "Invalid endpoint"}).WithStatus(http.StatusNotFound)
}

func NotFound(*web.Request) *web.Response {
	return web.JSON(map[string]string{"message": "Not Found"}).WithStatus(http.StatusNotFound)
}
