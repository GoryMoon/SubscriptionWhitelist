package publiclists

import (
	"errors"
	"maps"
	"net/http"

	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

// PublicListThrottle enforces 60 req/min/IP in the shared "public-lists" bucket
// and matches the v1 plain-text 429 body ("too many requests").
type PublicListThrottle struct{}

func (PublicListThrottle) Handle(r *web.Request, next web.Next) *web.Response {
	res := middleware.ThrottlePerMinute(60).
		WithBucket("public-lists").
		Handle(r, next)

	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](res.Cause()); ok {
		out := web.Text("too many requests").WithStatus(http.StatusTooManyRequests)
		maps.Copy(out.Header, tooMany.Header())
		return out
	}

	return res
}
