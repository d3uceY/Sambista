package web

import (
	"context"
	"log"
	"sync"
	"time"

	"sambista/internal/samba"
)

const resourceRefreshInterval = 3 * time.Second

// resourceCache owns the background ticker. Requests read the last sample, so a
// frequent browser refresh never scans /proc itself.
type resourceCache struct {
	mgr     samba.Manager
	mu      sync.RWMutex
	view    samba.ResourceView
	have    bool
	lastErr string
}

func newResourceCache(mgr samba.Manager) *resourceCache {
	c := &resourceCache{mgr: mgr}
	c.sample()
	go c.loop()
	return c
}

func (c *resourceCache) loop() {
	ticker := time.NewTicker(resourceRefreshInterval)
	defer ticker.Stop()
	for range ticker.C {
		c.sample()
	}
}

func (c *resourceCache) sample() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	v, err := c.mgr.Resources(ctx)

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
