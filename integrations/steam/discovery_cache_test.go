package steam

import (
	"testing"
	"time"
)

type stubDiscoveredInfo struct {
	endpoint string
	localID  string
	claimed  string
}

func (s stubDiscoveredInfo) OpEndpoint() string { return s.endpoint }
func (s stubDiscoveredInfo) OpLocalID() string  { return s.localID }
func (s stubDiscoveredInfo) ClaimedID() string  { return s.claimed }

func TestBoundedDiscoveryCacheExpiryAndEviction(t *testing.T) {
	// TTL expiration removes stale entries on Get.
	ttlCache := newBoundedDiscoveryCache(25*time.Millisecond, 10)
	info := stubDiscoveredInfo{endpoint: "https://op.example/login", claimed: "id-1"}
	ttlCache.Put("id-1", info)
	if got := ttlCache.Get("id-1"); got == nil || got.ClaimedID() != "id-1" {
		t.Fatalf("expected live entry, got %v", got)
	}
	time.Sleep(40 * time.Millisecond)
	if got := ttlCache.Get("id-1"); got != nil {
		t.Fatalf("expected expired entry to return nil, got %v", got)
	}

	// Reaching maxEntries with expired entries prunes expired ones and keeps live ones.
	pruneCache := newBoundedDiscoveryCache(25*time.Millisecond, 2)
	pruneCache.Put("stale", stubDiscoveredInfo{claimed: "stale"})
	time.Sleep(40 * time.Millisecond)
	pruneCache.ttl = time.Hour
	pruneCache.Put("live-1", stubDiscoveredInfo{claimed: "live-1"})
	pruneCache.Put("live-2", stubDiscoveredInfo{claimed: "live-2"})
	if got := pruneCache.Get("stale"); got != nil {
		t.Errorf("expected stale entry pruned, got %v", got)
	}
	if got := pruneCache.Get("live-1"); got == nil {
		t.Errorf("expected live-1 retained after pruning stale entry")
	}
	if got := pruneCache.Get("live-2"); got == nil {
		t.Errorf("expected live-2 present")
	}

	// Reaching maxEntries when all entries are live clears before inserting.
	capCache := newBoundedDiscoveryCache(time.Hour, 2)
	capCache.Put("a", stubDiscoveredInfo{claimed: "a"})
	capCache.Put("b", stubDiscoveredInfo{claimed: "b"})
	capCache.Put("c", stubDiscoveredInfo{claimed: "c"})
	if capCache.Get("a") != nil || capCache.Get("b") != nil {
		t.Errorf("expected previous entries evicted when full with live entries")
	}
	if got := capCache.Get("c"); got == nil || got.ClaimedID() != "c" {
		t.Errorf("expected new entry c to be stored, got %v", got)
	}
}
