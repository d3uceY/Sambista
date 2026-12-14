package web

import (
	"context"
	"log"
	"sync"
	"time"

	"sambista/internal/samba"
)

const (
	resourceRefreshInterval = 4 * time.Second
	monitorRefreshInterval  = 4 * time.Second
	resourceIdleTimeout     = 8 * time.Second
	monitorIdleTimeout      = 8 * time.Second
	resourceWakeDelay       = 300 * time.Millisecond
)

// resourceCache owns the sampler for one request shape. Sampling starts when a
// browser polls and stops after a short quiet period, so an unwatched server
// does no /proc reads at all. Requests read the last sample, never /proc.
type resourceCache struct {
	fetch   func(context.Context) (samba.ResourceView, error)
	refresh time.Duration
	idle    time.Duration
	wake    time.Duration

	mu          sync.RWMutex
	view        samba.ResourceView
	have        bool
	lastErr     string
	lastRequest time.Time
	running     bool
}

func newResourceCache(fetch func(context.Context) (samba.ResourceView, error)) *resourceCache {
	c := &resourceCache{
		fetch: fetch, refresh: resourceRefreshInterval,
		idle: resourceIdleTimeout, wake: resourceWakeDelay,
	}
	c.sample()
	return c
}

// touch records a poll and wakes the sampler if it has stopped.
func (c *resourceCache) touch() {
	c.mu.Lock()
	c.lastRequest = time.Now()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.mu.Unlock()
	go c.loop()
}

func (c *resourceCache) loop() {
	// The first sample re-baselines the CPU counters (a long idle gap makes
	// the old delta meaningless); the quick second one gives a valid wake-up
	// delta instead of averaging over the idle gap.
	c.sample()
	time.Sleep(c.wake)
	c.sample()

	ticker := time.NewTicker(c.refresh)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		idle := time.Since(c.lastRequest) > c.idle
		if idle {
			c.running = false
			c.mu.Unlock()
			return
		}
		c.mu.Unlock()
		c.sample()
	}
}

func (c *resourceCache) sample() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	v, err := c.fetch(ctx)

	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		if c.lastErr != err.Error() {
			log.Printf("sambista: resource monitor: %v", err)
			c.lastErr = err.Error()
		}
		if !c.have {
			c.view = samba.ResourceView{Notice: "Resource usage could not be read."}
			c.have = true
		}
		return
	}
	c.lastErr = ""
	c.view = v
	c.have = true
}

func (c *resourceCache) latest() (samba.ResourceView, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.view, c.have
}
