package patreonfilter

import (
	"net/url"
	"testing"
)

func TestParseDefaultsAndValues(t *testing.T) {
	f := Parse(url.Values{})
	if f.PaidOnly || f.IncludeFormer || f.TierID != "" || f.MinCents != -1 || f.MaxCents != -1 || f.LifetimeTotal {
		t.Fatalf("unexpected defaults: %+v", f)
	}

	got := Parse(url.Values{
		"py":  {"1"},
		"f":   {"2"},
		"min": {"500"},
		"max": {"1500"},
		"to":  {"1"},
	})
	if !got.PaidOnly || !got.IncludeFormer || got.MinCents != 500 || got.MaxCents != 1500 || !got.LifetimeTotal {
		t.Fatalf("unexpected parsed values: %+v", got)
	}
	if want := "py=1&f=1&min=500&max=1500&to=1"; got.CacheKey() != want {
		t.Errorf("CacheKey() = %q, want %q", got.CacheKey(), want)
	}
}

func TestTierTakesPrecedenceAndNormalizesCacheKey(t *testing.T) {
	withIgnored := Parse(url.Values{
		"py":  {"1"},
		"f":   {"0"},
		"t":   {"tier-gold"},
		"min": {"100"},
		"max": {"999"},
		"to":  {"1"},
	})
	clean := Parse(url.Values{
		"py": {"1"},
		"t":  {"tier-gold"},
	})

	if withIgnored.MinCents != -1 || withIgnored.MaxCents != -1 || withIgnored.LifetimeTotal {
		t.Fatalf("expected tier to reset ignored fields, got %+v", withIgnored)
	}
	if withIgnored.CacheKey() != clean.CacheKey() {
		t.Errorf("cache keys differ for equivalent tier filters: %q vs %q", withIgnored.CacheKey(), clean.CacheKey())
	}
	if want := "py=1&f=0&t=tier-gold"; clean.CacheKey() != want {
		t.Errorf("CacheKey() = %q, want %q", clean.CacheKey(), want)
	}
}

func TestZeroAndInvalidNumbersFallbackCleanly(t *testing.T) {
	f := Parse(url.Values{
		"py":  {"0"},
		"f":   {"abc"},
		"min": {"notanumber"},
		"max": {""},
		"to":  {"0"},
	})
	if f.PaidOnly || f.IncludeFormer || f.LifetimeTotal || f.MinCents != -1 || f.MaxCents != -1 {
		t.Fatalf("unexpected fallback values: %+v", f)
	}
}

func TestNegativeBoundsClampAndShareDefaultCacheKey(t *testing.T) {
	empty := Parse(url.Values{})
	neg := Parse(url.Values{
		"min": {"-99"},
		"max": {"-5"},
		"to":  {"1"},
	})

	if neg.MinCents != -1 || neg.MaxCents != -1 || neg.LifetimeTotal {
		t.Fatalf("expected negative min/max clamped and lifetime cleared, got %+v", neg)
	}
	if neg.CacheKey() != empty.CacheKey() {
		t.Errorf("cache key mismatch: got %q, want %q", neg.CacheKey(), empty.CacheKey())
	}
}
