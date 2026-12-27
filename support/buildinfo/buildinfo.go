package buildinfo

import (
	"runtime"
	"runtime/debug"

	laravel "go.laravel.com"
)

// Version, Commit, and BuildTime are overridden at build time via -ldflags.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

type Metadata struct {
	Version        string `json:"version"`
	Commit         string `json:"commit"`
	ShortCommit    string `json:"shortCommit"`
	BuildTime      string `json:"buildTime"`
	Modified       bool   `json:"modified"`
	GoVersion      string `json:"goVersion"`
	LaravelVersion string `json:"laravelVersion"`
}

func Info() Metadata {
	meta := Metadata{
		Version:        Version,
		Commit:         Commit,
		BuildTime:      BuildTime,
		GoVersion:      runtime.Version(),
		LaravelVersion: laravel.Version,
	}

	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range bi.Settings {
			switch setting.Key {
			case "vcs.revision":
				if meta.Commit == "unknown" || meta.Commit == "" {
					meta.Commit = setting.Value
				}
			case "vcs.time":
				if meta.BuildTime == "unknown" || meta.BuildTime == "" {
					meta.BuildTime = setting.Value
				}
			case "vcs.modified":
				meta.Modified = setting.Value == "true"
			}
		}
	}

	if meta.Commit == "" {
		meta.Commit = "unknown"
	}
	if meta.BuildTime == "" {
		meta.BuildTime = "unknown"
	}
	if len(meta.Commit) > 7 && meta.Commit != "unknown" {
		meta.ShortCommit = meta.Commit[:7]
	} else {
		meta.ShortCommit = meta.Commit
	}

	return meta
}
