package abuse

import (
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestReservationsShareConcurrentBudget(t *testing.T) {
	limiter := New(5, 15*time.Minute)
	now := time.Unix(0, 0)
	limiter.now = func() time.Time { return now }
	var wg sync.WaitGroup
	var allowed atomic.Int32
	for range 20 {
		wg.Go(func() {
			if _, wait := limiter.Reserve("account"); wait == 0 {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 5 || limiter.Delay("account") != 15*time.Minute {
		t.Fatalf("allowed %d, delay %s", allowed.Load(), limiter.Delay("account"))
	}
	release, wait := limiter.Reserve("different account")
	if wait != 0 {
		t.Fatal("account budgets were shared")
	}
	release()
	now = now.Add(14 * time.Minute)
	if _, wait := limiter.Reserve("account"); wait != time.Minute {
		t.Fatalf("retry extended the budget window: %s", wait)
	}
	now = now.Add(time.Minute)
	if _, wait := limiter.Reserve("account"); wait != 0 {
		t.Fatal("expired budget remained exhausted")
	}
}

func TestCapacityAndExpiredReservations(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.capacity = 2
	now := time.Unix(0, 0)
	limiter.now = func() time.Time { return now }
	release, _ := limiter.Reserve("a")
	limiter.Reserve("b")
	if _, wait := limiter.Reserve("c"); wait <= 0 {
		t.Fatal("new counter admitted beyond capacity")
	}
	now = now.Add(time.Minute)
	limiter.Reserve("a")
	release()
	if _, wait := limiter.Reserve("a"); wait != time.Minute {
		t.Fatal("late release changed a different window")
	}
	if _, wait := limiter.Reserve("c"); wait != 0 || len(limiter.entries) != 2 {
		t.Fatal("expired entries were not reclaimed")
	}
}

func TestProxyTrust(t *testing.T) {
	peers, err := ParseProxyTrust([]string{"10.0.0.0/24", "2001:db8::1"})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		remote string
		values []string
		want   string
	}{
		"direct":   {"192.0.2.1:1234", []string{"192.0.2.2"}, "192.0.2.1"},
		"trusted":  {"10.0.0.2:1234", []string{"192.0.2.2"}, "192.0.2.2"},
		"multiple": {"10.0.0.2:1234", []string{"192.0.2.2", "192.0.2.3"}, "10.0.0.2"},
		"invalid":  {"10.0.0.2:1234", []string{"192.0.2.2:1234"}, "10.0.0.2"},
		"missing":  {"10.0.0.2:1234", nil, "10.0.0.2"},
		"ipv6":     {"[2001:db8::1]:1234", []string{"::ffff:192.0.2.2"}, "192.0.2.2"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tc.remote
			for _, value := range tc.values {
				req.Header.Add("X-Real-IP", value)
			}
			if got := peers.SourceIP(req); got != tc.want {
				t.Fatalf("source IP %q, want %q", got, tc.want)
			}
		})
	}
	if _, err := ParseProxyTrust([]string{"proxy.local"}); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}
