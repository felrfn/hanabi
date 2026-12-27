package api

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublicLookupRateLimitPrunesStaleKeys(t *testing.T) {
	s := &Server{publicHits: make(map[string][]time.Time)}
	request := httptest.NewRequest("GET", "/api/public/v1/refs/test", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	for i := 0; i < 60; i++ {
		if !s.allowPublicLookup(request) {
			t.Fatalf("request %d was unexpectedly rejected", i)
		}
	}
	if s.allowPublicLookup(request) {
		t.Fatal("request above the per-minute limit was allowed")
	}

	old := time.Now().Add(-2 * time.Minute)
	s.publicHits["198.51.100.1"] = []time.Time{old}
	s.publicLastSweep = old
	otherRequest := httptest.NewRequest("GET", "/api/public/v1/refs/test", nil)
	otherRequest.RemoteAddr = "192.0.2.11:1234"
	if !s.allowPublicLookup(otherRequest) {
		t.Fatal("request from another host was unexpectedly rejected")
	}
	if _, exists := s.publicHits["198.51.100.1"]; exists {
		t.Fatal("stale rate limit key was not pruned")
	}
}

func TestManualUpdateCheckRateLimitPrunesStaleKeys(t *testing.T) {
	s := &Server{updateChecks: make(map[string][]time.Time)}
	for i := 0; i < 3; i++ {
		if !s.allowManualUpdateCheck("admin") {
			t.Fatalf("check %d was unexpectedly rejected", i)
		}
	}
	if s.allowManualUpdateCheck("admin") {
		t.Fatal("check above the limit was allowed")
	}
	old := time.Now().Add(-10 * time.Minute)
	s.updateChecks["old-admin"] = []time.Time{old}
	s.updateLastSweep = old
	if !s.allowManualUpdateCheck("admin-2") {
		t.Fatal("check for another admin was unexpectedly rejected")
	}
	if _, exists := s.updateChecks["old-admin"]; exists {
		t.Fatal("stale update rate limit key was not pruned")
	}
}
