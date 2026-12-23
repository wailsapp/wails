package reactive

// Memo caches a derived value. Dirty memos are evaluated on read, before a
// dependent effect observes them, including in diamond dependency graphs.
// Compute must be pure: it must not write signals or create effects/scopes.
type Memo[T any] struct {
	e              *effect
	source         source
	value          T
	dirty, running bool
}

func NewMemo[T any](s *Scope, compute func() T) *Memo[T] {
	m := &Memo[T]{dirty: true}
	e := &effect{scope: s}
	m.e = e
	e.fn = func() { m.value = compute() }
	e.invalidate = func() {
		if m.dirty || e.disposed {
			return
		}
		m.dirty = true
		m.source.changed()
	}
	if s.Closed() {
		e.disposed = true
		return m
	}
	if s.effects == nil {
		s.effects = make(map[*effect]struct{})
	}
	s.effects[e] = struct{}{}
	return m
}

func (m *Memo[T]) Get() T {
	if m.e.disposed {
		return m.value
	}
	if m.running {
		panic("reactive: cyclic memo")
	}
	if m.dirty {
		func() {
			m.running = true
			defer func() { m.running = false }()
			m.e.run()
			m.dirty = false
		}()
	}
	m.source.read(m.e.scope.g)
	return m.value
}
