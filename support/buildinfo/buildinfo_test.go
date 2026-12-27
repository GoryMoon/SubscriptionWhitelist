package buildinfo

import (
	"runtime"
	"testing"

	laravel "go.laravel.com"
)

func TestInfoTruncatesLongCommitAndPopulatesRuntimeVersions(t *testing.T) {
	origVersion, origCommit, origBuildTime := Version, Commit, BuildTime
	t.Cleanup(func() {
		Version, Commit, BuildTime = origVersion, origCommit, origBuildTime
	})

	Version = "2.1.0"
	Commit = "0123456789abcdef0123456789abcdef01234567"
	BuildTime = "2026-12-25T10:00:00Z"

	meta := Info()
	if meta.Version != "2.1.0" {
		t.Fatalf("Version = %q, want %q", meta.Version, "2.1.0")
	}
	if meta.Commit != Commit {
		t.Fatalf("Commit = %q, want %q", meta.Commit, Commit)
	}
	if meta.ShortCommit != "0123456" {
		t.Fatalf("ShortCommit = %q, want %q", meta.ShortCommit, "0123456")
	}
	if meta.BuildTime != "2026-12-25T10:00:00Z" {
		t.Fatalf("BuildTime = %q, want %q", meta.BuildTime, "2026-12-25T10:00:00Z")
	}
	if meta.GoVersion != runtime.Version() {
		t.Fatalf("GoVersion = %q, want %q", meta.GoVersion, runtime.Version())
	}
	if meta.LaravelVersion != laravel.Version {
		t.Fatalf("LaravelVersion = %q, want %q", meta.LaravelVersion, laravel.Version)
	}
}

func TestInfoHandlesEmptyCommitAndBuildTimeFallbacks(t *testing.T) {
	origVersion, origCommit, origBuildTime := Version, Commit, BuildTime
	t.Cleanup(func() {
		Version, Commit, BuildTime = origVersion, origCommit, origBuildTime
	})

	Version = "dev"
	Commit = ""
	BuildTime = ""

	meta := Info()
	if meta.Commit == "" {
		t.Fatal("expected non-empty Commit fallback")
	}
	if meta.BuildTime == "" {
		t.Fatal("expected non-empty BuildTime fallback")
	}
	if meta.Commit == "unknown" && meta.ShortCommit != "unknown" {
		t.Fatalf("ShortCommit = %q, want %q", meta.ShortCommit, "unknown")
	}
	if len(meta.ShortCommit) > 7 {
		t.Fatalf("ShortCommit %q exceeds 7 characters", meta.ShortCommit)
	}
}
