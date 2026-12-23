package fluidui

import "weak"

// Ref is a value a control can show and, where the control edits, write back. A
// *Property is the usual one; anything with these methods will do, such as a
// value kept in a database.
//
// Get and Set may be called from any goroutine. Set notifies watchers, on the
// goroutine that called it, and an equal value should not notify them. Watch
// returns a function that stops watching.
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}

// mappedRef is the Ref from Mapped.
type mappedRef[A, B any] struct {
	ref Ref[A]
	get func(A) B
	set func(B) A
}

// Mapped presents a Ref as another type, without keeping a copy. It is how a
// value of a type no control holds reaches one: a `type Mode string` reaches a
// Select as a Ref[string]. A nil set makes the result read-only, so its Set does
// nothing.
func Mapped[A, B any](r Ref[A], get func(A) B, set func(B) A) Ref[B] {
	return mappedRef[A, B]{ref: r, get: get, set: set}
}

func (m mappedRef[A, B]) Get() B { return m.get(m.ref.Get()) }

func (m mappedRef[A, B]) Set(value B) { m.setFrom(value, 0) }

func (m mappedRef[A, B]) Watch(fn func(B)) (cancel func()) {
	return m.ref.Watch(func(value A) { fn(m.get(value)) })
}

func (m mappedRef[A, B]) setFrom(value B, cause uint64) {
	if m.set != nil {
		setFrom(m.ref, m.set(value), cause)
	}
}

func (m mappedRef[A, B]) watchChanges(fn func(B, uint64)) (cancel func()) {
	return watchChanges(m.ref, func(value A, change uint64) { fn(m.get(value), change) })
}

func (m mappedRef[A, B]) recording() recordedRef { return recordingOf(m.ref) }

func (m mappedRef[A, B]) shownIn(view *UI) { noteShown(m.ref, view) }

func (m mappedRef[A, B]) windows() []weak.Pointer[UI] { return windowsShowing(m.ref) }

// recordedRef is a Ref that a development recording can name. Property is one, and
// a Mapped Ref speaks for what it maps.
type recordedRef interface {
	label(name string)
	labelled() string
	Secret() bool
	MarkSecret()
}

// causedRef is a Ref that can say which recorded event changed it.
type causedRef[T any] interface {
	setFrom(value T, cause uint64)
	watchChanges(fn func(T, uint64)) (cancel func())
	recording() recordedRef
}

// updatableRef is a Ref that can change its value without another goroutine's Set
// landing between reading the old value and writing the new one.
type updatableRef[T any] interface {
	update(change func(T) T, cause uint64)
}

// setFrom is Set, naming the recorded event that wrote the value.
func setFrom[T any](r Ref[T], value T, cause uint64) {
	if caused, ok := r.(causedRef[T]); ok {
		caused.setFrom(value, cause)
		return
	}
	r.Set(value)
}

// watchChanges is Watch, with the record of each change where the Ref keeps one.
func watchChanges[T any](r Ref[T], fn func(T, uint64)) (cancel func()) {
	if caused, ok := r.(causedRef[T]); ok {
		return caused.watchChanges(fn)
	}
	return r.Watch(func(value T) { fn(value, 0) })
}

// recordingOf returns the recorded side of a Ref, or nil for one that has none.
func recordingOf[T any](r Ref[T]) recordedRef {
	if caused, ok := r.(causedRef[T]); ok {
		return caused.recording()
	}
	return nil
}
