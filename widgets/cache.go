package widgets

import "sort"

type WidgetsCache struct {
	m        map[string]Widget
	lastUsed map[string]uint64
	frame    uint64
}

func New() *WidgetsCache {
	c := WidgetsCache{
		m:        make(map[string]Widget, 100),
		lastUsed: make(map[string]uint64, 100),
	}
	return &c
}

// SetFrame tells the cache which frame is being processed.
func (c *WidgetsCache) SetFrame(frame uint64) {
	c.frame = frame
}

func (c *WidgetsCache) Add(key string, val Widget) bool {
	if _, ok := c.Get(key); ok {
		return false
	}
	c.m[key] = val
	c.lastUsed[key] = c.frame
	return true
}

func (c *WidgetsCache) Get(key string) (Widget, bool) {
	v, ok := c.m[key]
	if ok {
		c.lastUsed[key] = c.frame
	}
	return v, ok
}

func (c *WidgetsCache) Map() map[string]Widget {
	return c.m
}

func (c *WidgetsCache) Len() int {
	return len(c.m)
}

// Prune removes widgets that have not been used for maxAge frames. If the cache
// is still larger than limit, it evicts the least recently used entries.
// It returns the number of evicted widgets.
func (c *WidgetsCache) Prune(maxAge uint64, limit int) int {
	removed := 0

	for key := range c.m {
		if c.frame-c.lastUsed[key] > maxAge {
			delete(c.m, key)
			delete(c.lastUsed, key)
			removed++
		}
	}

	if limit <= 0 || len(c.m) <= limit {
		return removed
	}

	type entry struct {
		key  string
		used uint64
	}
	entries := make([]entry, 0, len(c.m))
	for key := range c.m {
		entries = append(entries, entry{key: key, used: c.lastUsed[key]})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].used < entries[j].used })

	for _, e := range entries {
		if len(c.m) <= limit {
			break
		}
		delete(c.m, e.key)
		delete(c.lastUsed, e.key)
		removed++
	}
	return removed
}
