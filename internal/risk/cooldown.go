package risk

import (
	"sync"
	"time"
)

type Cooldown struct {
	mu     sync.RWMutex
	values map[string]time.Time
}

func NewCooldown() *Cooldown { return &Cooldown{values: map[string]time.Time{}} }

func (c *Cooldown) Block(key string, until time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if old := c.values[key]; old.After(until) {
		return
	}
	c.values[key] = until
}

func (c *Cooldown) Blocked(key string, now time.Time) bool {
	c.mu.RLock()
	until, ok := c.values[key]
	c.mu.RUnlock()
	return ok && now.Before(until)
}

func (c *Cooldown) Cleanup(now time.Time) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := 0
	for key, until := range c.values {
		if !now.Before(until) {
			delete(c.values, key)
			removed++
		}
	}
	return removed
}
