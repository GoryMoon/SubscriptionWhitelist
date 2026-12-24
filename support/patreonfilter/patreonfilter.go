package patreonfilter

import (
	"fmt"
	"net/url"
	"strings"

	"app/support/conv"
)

// Filter captures the Patreon query parameters supported by public Patreon list endpoints.
type Filter struct {
	TierID        string
	MinCents      int
	MaxCents      int
	PaidOnly      bool
	IncludeFormer bool
	LifetimeTotal bool
}

// Parse extracts a Filter from query values matching v1 PatreonHelper semantics.
// When TierID ("t") is non-empty it takes precedence over MinCents ("min"),
// MaxCents ("max"), and LifetimeTotal ("to").
func Parse(values url.Values) Filter {
	f := Filter{
		PaidOnly:      conv.ParseNonZeroInt(values.Get("py")),
		IncludeFormer: conv.ParseNonZeroInt(values.Get("f")),
		TierID:        strings.TrimSpace(values.Get("t")),
		MinCents:      conv.ParseIntDefault(values.Get("min"), -1),
		MaxCents:      conv.ParseIntDefault(values.Get("max"), -1),
		LifetimeTotal: conv.ParseNonZeroInt(values.Get("to")),
	}

	if f.MinCents < -1 {
		f.MinCents = -1
	}
	if f.MaxCents < -1 {
		f.MaxCents = -1
	}
	if f.MinCents == -1 && f.MaxCents == -1 {
		f.LifetimeTotal = false
	}

	if f.TierID != "" {
		f.MinCents = -1
		f.MaxCents = -1
		f.LifetimeTotal = false
	}

	return f
}

// CacheKey returns a deterministic key fragment representing the effective filter.
// Equivalent filters (including ignored min/max/to when TierID is set) yield the same key.
func (f Filter) CacheKey() string {
	py := conv.BoolInt(f.PaidOnly)
	former := conv.BoolInt(f.IncludeFormer)
	if f.TierID != "" {
		return fmt.Sprintf("py=%d&f=%d&t=%s", py, former, url.QueryEscape(f.TierID))
	}

	return fmt.Sprintf("py=%d&f=%d&min=%d&max=%d&to=%d", py, former, f.MinCents, f.MaxCents, conv.BoolInt(f.LifetimeTotal))
}
