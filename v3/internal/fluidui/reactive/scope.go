// Package reactive supplies optional scoped state for retained Go interfaces.
// Except for Post, all operations belong to the UI update goroutine. There is
// no process-global graph: each root owns its dependencies and pending work.
package reactive

import (
	"sync"
	"sync/atomic"
)

// Scope owns effects, child scopes and cleanup callbacks. Disposing it releases
// subscriptions and discards posted work without invoking application effects.
type Scope struct {
	g        *graph
	parent   *Scope
	children map[*Scope]struct{}
	effects  map[*effect]struct{}
	cleanups []func()
	closed   atomic.Bool
}

type graph struct {
	current  *effect
	queue    []*effect
	flushing bool
	postsMu  sync.Mutex
	posts    []posted
}

type posted struct {
	owner *Scope
	fn    func()
}

type source struct{ readers map[*effect]struct{} }
type effect struct {
	scope            *Scope
	fn               func()
	invalidate       func()
	deps             map[*source]struct{}
	queued, disposed bool
}

// New creates an independent root. Flush it once per UI update, before layout.
func New() *Scope { return &Scope{g: &graph{}} }

// Child creates a lifetime within this scope. A closed parent creates a closed child.
func (s *Scope) Child() *Scope {
	c := &Scope{g: s.g, parent: s}
	if s.Closed() {
		c.closed.Store(true)
		return c
	}
	if s.children == nil {
		s.children = make(map[*Scope]struct{})
	}
	s.children[c] = struct{}{}
	return c
}

// Closed may be queried from background goroutines.
func (s *Scope) Closed() bool { return s.closed.Load() }

// Post queues work from any goroutine. It returns false after disposal. The
// host must continue updates (or arrange its own wakeup); Post never calls UI code.
func (s *Scope) Post(fn func()) bool {
	if fn == nil {
		return false
	}
	g := s.g
	g.postsMu.Lock()
	defer g.postsMu.Unlock()
	if s.Closed() {
		return false
	}
	g.posts = append(g.posts, posted{s, fn})
	return true
}

// Cleanup runs fn once on disposal, in reverse registration order. Registering
// on a disposed scope runs it immediately, on the caller's UI goroutine.
func (s *Scope) Cleanup(fn func()) {
	if fn == nil {
		return
	}
	if s.Closed() {
		fn()
		return
	}
	s.cleanups = append(s.cleanups, fn)
}

// Dispose releases children before this scope's cleanups. It is idempotent.
func (s *Scope) Dispose() {
	if s.closed.Swap(true) {
		return
	}
	s.discardPosts()
	for c := range s.children {
		c.Dispose()
	}
	for e := range s.effects {
		e.dispose()
	}
	if s.parent == nil {
		clear(s.g.queue)
		s.g.queue = nil
	}
	cleanups := s.cleanups
	s.cleanups = nil
	if s.parent != nil {
		delete(s.parent.children, s)
	}
	for i := len(cleanups) - 1; i >= 0; i-- {
		cleanups[i]()
	}
}

// Effect runs immediately, records signal reads, then runs at most once per
// flush round after its dependencies change. Dependencies are replaced on each
// run, so conditional reads stop subscribing to their previous branch.
func (s *Scope) Effect(fn func()) func() {
	if s.Closed() || fn == nil {
		return func() {}
	}
	e := &effect{scope: s, fn: fn}
	if s.effects == nil {
		s.effects = make(map[*effect]struct{})
	}
	s.effects[e] = struct{}{}
	e.run()
	return e.dispose
}

func (e *effect) detach() {
	for d := range e.deps {
		delete(d.readers, e)
	}
	e.deps = nil
}
func (e *effect) dispose() {
	e.disposed = true
	e.detach()
	delete(e.scope.effects, e)
	e.fn = nil
}
func (e *effect) run() {
	if e.disposed || e.scope.Closed() {
		return
	}
	e.detach()
	g := e.scope.g
	previous := g.current
	g.current = e
	defer func() { g.current = previous }()
	e.fn()
}
func (s *source) read(g *graph) {
	e := g.current
	if e == nil || e.disposed {
		return
	}
	if s.readers == nil {
		s.readers = make(map[*effect]struct{})
	}
	if e.deps == nil {
		e.deps = make(map[*source]struct{})
	}
	s.readers[e] = struct{}{}
	e.deps[s] = struct{}{}
}
func (s *source) changed() {
	for e := range s.readers {
		if e.invalidate != nil {
			e.invalidate()
			continue
		}
		if !e.queued && !e.disposed {
			e.queued = true
			e.scope.g.queue = append(e.scope.g.queue, e)
		}
	}
}

func (s *Scope) discardPosts() {
	g := s.g
	g.postsMu.Lock()
	defer g.postsMu.Unlock()
	kept := g.posts[:0]
	for _, p := range g.posts {
		if s.parent != nil && p.owner != s {
			kept = append(kept, p)
		}
	}
	clear(g.posts[len(kept):])
	g.posts = kept
}

func (s *Scope) drainPosts() int {
	g := s.g
	g.postsMu.Lock()
	posts := g.posts
	g.posts = nil
	g.postsMu.Unlock()
	n := 0
	for _, p := range posts {
		if !p.owner.Closed() {
			p.fn()
			n++
		}
	}
	return n
}

// Flush drains posted work and settles effects. Writes are batched until this
// call. Call on the root; recursively flushing is ignored. A feedback loop
// exceeding 10,000 settling rounds panics rather than hanging the host. A round
// runs the queued effects once, regardless of the number of independent bindings.
func (s *Scope) Flush() int {
	if s.parent != nil {
		panic("reactive: Flush requires a root scope")
	}
	g := s.g
	if s.Closed() || g.flushing {
		return 0
	}
	g.flushing = true
	defer func() { g.flushing = false }()
	n := s.drainPosts()
	for rounds := 0; len(g.queue) > 0; rounds++ {
		if rounds == 10000 {
			panic("reactive: effects did not settle")
		}
		for remaining := len(g.queue); remaining > 0 && len(g.queue) > 0; remaining-- {
			e := g.queue[0]
			g.queue[0] = nil
			g.queue = g.queue[1:]
			e.queued = false
			if !e.disposed {
				e.run()
				n++
			}
		}
	}
	return n
}

// Signal holds a comparable value. Equal writes do not notify readers.
type Signal[T comparable] struct {
	scope  *Scope
	source source
	value  T
}

func NewSignal[T comparable](s *Scope, value T) *Signal[T] {
	return &Signal[T]{scope: s, value: value}
}
func (s *Signal[T]) Get() T {
	if !s.scope.Closed() {
		s.source.read(s.scope.g)
	}
	return s.value
}

// Peek reads without subscribing the current effect.
func (s *Signal[T]) Peek() T { return s.value }

// Set is a UI-goroutine operation. Use scope.Post for background results.
func (s *Signal[T]) Set(value T) {
	if s.scope.Closed() || s.value == value {
		return
	}
	s.value = value
	s.source.changed()
}
func (s *Signal[T]) Update(fn func(T) T) { s.Set(fn(s.value)) }
