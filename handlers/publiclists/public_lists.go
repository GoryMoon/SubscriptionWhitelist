package publiclists

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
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

		return web.Text(result.Body).WithHeader("Content-Type", result.ContentType)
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
