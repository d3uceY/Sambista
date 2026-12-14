package web

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"sambista/internal/samba"
)

type countingResources struct {
	samba.Manager
	calls atomic.Int64
}

func (m *countingResources) Resources(context.Context) (samba.ResourceView, error) {
	m.calls.Add(1)
	return samba.ResourceView{Ready: true}, nil
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestResourceCacheSamplesOnlyWhilePolled(t *testing.T) {
	mgr := &countingResources{}
	c := newResourceCache(mgr.Resources)
	if got := mgr.calls.Load(); got != 1 {
		t.Fatalf("startup samples = %d, want 1", got)
	}
	time.Sleep(30 * time.Millisecond)
	if got := mgr.calls.Load(); got != 1 {
		t.Fatalf("unpolled cache kept sampling: %d calls", got)
	}

	c.refresh = 10 * time.Millisecond
	c.idle = 40 * time.Millisecond
	c.wake = 2 * time.Millisecond
	c.touch()
	waitFor(t, "sampling after touch", func() bool { return mgr.calls.Load() >= 4 })

	waitFor(t, "idle stop", func() bool {
		c.mu.RLock()
		defer c.mu.RUnlock()
		return !c.running
	})
	stopped := mgr.calls.Load()
	time.Sleep(60 * time.Millisecond)
	if got := mgr.calls.Load(); got != stopped {
		t.Fatalf("cache kept sampling after idle timeout: %d -> %d", stopped, got)
	}

	c.touch()
	waitFor(t, "sampling after second touch", func() bool { return mgr.calls.Load() > stopped })
	waitFor(t, "second idle stop", func() bool {
		c.mu.RLock()
		defer c.mu.RUnlock()
		return !c.running
	})
}
