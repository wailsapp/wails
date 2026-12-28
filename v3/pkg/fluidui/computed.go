package fluidui

import (
	"slices"
	"sync"
	"weak"
)

// computedRef is the Ref from Computed and Computed2. Nothing is held until
// something watches it, so one that nothing watches costs nothing and leaks
// nothing. While watched it keeps its last result, and a change that leaves the
// result equal tells nobody.
type computedRef[R any] struct {
	read    func() R
	sources []func(func(uint64)) (cancel func())
	// shows is the sources that know where they are shown.
	shows []shownRef

	// computing covers reading the sources and comparing the result, so that two
	// goroutines' changes cannot leave an older result standing.
	computing sync.Mutex
	mu        sync.Mutex
	value     R
	watched   bool
	nextID    int
	watchers  map[int]func(R, uint64)
	cancels   []func()
}

// Computed derives a read-only value from a Ref. f runs on whichever goroutine set
// the Ref or asked for the value, so it should do no more than compute. Set does
// nothing:
//
//	count := fluidui.Computed(notes, func(n []Note) string { return fmt.Sprint(len(n), " notes") })
func Computed[A, R any](a Ref[A], f func(A) R) Ref[R] {
	return &computedRef[R]{
		read:    func() R { return f(a.Get()) },
		sources: []func(func(uint64)) func(){onChange(a)},
		shows:   shownSources(a),
	}
}

// Computed2 is Computed for a value that depends on two Refs:
//
//	shown := fluidui.Computed2(notes, query, matching)
func Computed2[A, B, R any](a Ref[A], b Ref[B], f func(A, B) R) Ref[R] {
	return &computedRef[R]{
		read:    func() R { return f(a.Get(), b.Get()) },
		sources: []func(func(uint64)) func(){onChange(a), onChange(b)},
		shows:   shownSources(a, b),
	}
}

func shownSources(refs ...any) []shownRef {
	var shown []shownRef
	for _, ref := range refs {
		if source, ok := ref.(shownRef); ok {
			shown = append(shown, source)
		}
	}
	return shown
}

func onChange[T any](r Ref[T]) func(func(uint64)) func() {
	return func(changed func(uint64)) func() {
		return watchChanges(r, func(_ T, change uint64) { changed(change) })
	}
}

func (c *computedRef[R]) Get() R {
	c.mu.Lock()
	if c.watched {
		defer c.mu.Unlock()
		return own(c.value)
	}
	c.mu.Unlock()
	return c.read()
}

// Set does nothing: a computed value follows what it was computed from.
func (c *computedRef[R]) Set(R) {}

func (c *computedRef[R]) Watch(fn func(R)) (cancel func()) {
	return c.watchChanges(func(value R, _ uint64) { fn(value) })
}

func (c *computedRef[R]) watchChanges(fn func(R, uint64)) (cancel func()) {
	c.computing.Lock()
	defer c.computing.Unlock()
	c.mu.Lock()
	if c.watchers == nil {
		c.watchers = map[int]func(R, uint64){}
	}
	id := c.nextID
	c.nextID++
	c.watchers[id] = fn
	first := len(c.watchers) == 1
	c.mu.Unlock()
	if first {
		var cancels []func()
		for _, source := range c.sources {
			cancels = append(cancels, source(c.changed))
		}
		value := c.read()
		c.mu.Lock()
		c.value, c.watched, c.cancels = value, true, cancels
		c.mu.Unlock()
	}
	var once sync.Once
	return func() { once.Do(func() { c.stopWatching(id) }) }
}

func (c *computedRef[R]) stopWatching(id int) {
	c.mu.Lock()
	delete(c.watchers, id)
	var cancels []func()
	if len(c.watchers) == 0 {
		cancels, c.cancels = c.cancels, nil
		c.watched = false
		var zero R
		c.value = zero
	}
	c.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

// changed runs when a source changes, on the goroutine that changed it.
func (c *computedRef[R]) changed(change uint64) {
	c.computing.Lock()
	value := c.read()
	c.mu.Lock()
	if !c.watched || same(c.value, value) {
		c.mu.Unlock()
		c.computing.Unlock()
		return
	}
	c.value = value
	watchers := make([]func(R, uint64), 0, len(c.watchers))
	for _, watch := range c.watchers {
		watchers = append(watchers, watch)
	}
	c.mu.Unlock()
	c.computing.Unlock()
	for _, watch := range watchers {
		watch(own(value), change)
	}
}

func (c *computedRef[R]) setFrom(R, uint64) {}

func (c *computedRef[R]) recording() recordedRef { return nil }

func (c *computedRef[R]) shownIn(view *UI) {
	for _, source := range c.shows {
		source.shownIn(view)
	}
}

func (c *computedRef[R]) windows() []weak.Pointer[UI] {
	var windows []weak.Pointer[UI]
	for _, source := range c.shows {
		windows = slices.Concat(windows, source.windows())
	}
	return windows
}
