//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"
)

// Selector IDs are interned by Objective-C for the lifetime of the process.
// Resolve them lazily, after callers have loaded the required frameworks.
var selectorNames selectorCache

type selectorCache struct {
	mu    sync.RWMutex
	names map[string]objc.SEL
}

func sel(name string) objc.SEL {
	return selectorNames.lookup(name)
}

func (c *selectorCache) lookup(name string) objc.SEL {
	c.mu.RLock()
	selector, found := c.names[name]
	c.mu.RUnlock()
	if found {
		return selector
	}

	// Interning is idempotent; concurrent cold callers may resolve the same name.
	// Keep the Objective-C runtime lock outside our cache lock.
	registered := objc.RegisterName(name)
	c.mu.Lock()
	defer c.mu.Unlock()
	if selector, found = c.names[name]; found {
		return selector
	}
	if c.names == nil {
		c.names = make(map[string]objc.SEL)
	}
	c.names[name] = registered
	return registered
}
