package feature_test

import (
	"testing"

	"go.laravel.com/config"

	"app/support/buildinfo"
	"app/tests"
)

func TestTheAPIReportsSublistVersion(t *testing.T) {
	client := tests.New(t)
	appName := config.From(client.Context()).App.Name

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{
		"name":       appName,
		"version":    buildinfo.Version,
		"commit":     buildinfo.Commit,
		"build_time": buildinfo.BuildTime,
	})
}
