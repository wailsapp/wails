package fluidui

import (
	"reflect"
	"slices"
	"sync"
	"weak"
)

// Value is a type that view files can bind to a control. A Property may hold any
// type; these are the ones a *.view.json can name.
type Value interface {
	~string | ~bool | ~float64 | ~[]string
}

// propertyTrace records a property's changes in a development build.
type propertyTrace interface {
	// Changed records a change, and returns the record's sequence number.
	Changed(before, after any, cause uint64) uint64
	MarkSecret()
	Name() string
}

// Property is observable application state, and the usual Ref. It may hold any
// type. The zero value is ready to use, and it is safe to use from any goroutine.
type Property[T any] struct {
	mu       sync.Mutex
	value    T
	nextID   int
	secret   bool
	trace    propertyTrace
	watchers map[int]func(T, uint64)
	shown    []weak.Pointer[UI]
}

// NewProperty returns a property holding value.
func NewProperty[T any](value T) *Property[T] { return &Property[T]{value: own(value)} }

// Get returns the current value. A slice is a copy of the slice; what its items
// point to is shared, as it is for a pointer or a map held directly.
func (p *Property[T]) Get() T {
	p.mu.Lock()
	defer p.mu.Unlock()
	return own(p.value)
}

// Set stores value and notifies watchers. Setting an equal value does nothing,
// which is what stops a two-way binding from echoing. A slice is copied, so later
// changes to the caller's slice cannot change the property.
func (p *Property[T]) Set(value T) { p.set(value, 0) }

// Update sets the value change returns from the current one, with nothing else able
// to change the property in between, so a read-modify-write is safe from any
// goroutine where Get followed by Set is not:
//
//	count.Update(func(n int) int { return n + 1 })
//
// change runs while the property is locked: it must be quick, and it must not use
// this property. It is given a copy, as Get gives. An equal result does nothing.
func (p *Property[T]) Update(change func(T) T) { p.update(change, 0) }

// set is Set with the recorded event that wrote the value, if a control did.
// Watchers receive the recorded change.
func (p *Property[T]) set(value T, cause uint64) {
	p.mu.Lock()
	p.commit(value, cause)
}

// update is set with a value worked out from the current one, while nothing else
// can change it. It is what lets two goroutines set different fields of a struct.
func (p *Property[T]) update(change func(T) T, cause uint64) {
	p.mu.Lock()
	changed := false
	defer func() {
		// change panicked: the property must not stay locked behind the panic.
		if !changed {
			p.mu.Unlock()
		}
	}()
	value := change(own(p.value))
	changed = true
	p.commit(value, cause)
}

// commit stores value, holding p.mu on entry and releasing it to notify watchers.
func (p *Property[T]) commit(value T, cause uint64) {
	if same(p.value, value) {
		p.mu.Unlock()
		return
	}
	var change uint64
	if p.trace != nil {
		change = p.trace.Changed(p.value, value, cause)
	}
	p.value = own(value)
	watchers := make([]func(T, uint64), 0, len(p.watchers))
	for _, watch := range p.watchers {
		watchers = append(watchers, watch)
	}
	p.mu.Unlock()
	for _, watch := range watchers {
		watch(own(value), change)
	}
}

// Watch calls fn after each change, on the goroutine that called Set. The
// returned function stops watching.
func (p *Property[T]) Watch(fn func(T)) (cancel func()) {
	return p.watch(func(value T, _ uint64) { fn(value) })
}

func (p *Property[T]) watch(fn func(T, uint64)) (cancel func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.watchers == nil {
		p.watchers = make(map[int]func(T, uint64))
	}
	id := p.nextID
	p.nextID++
	p.watchers[id] = fn
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.watchers, id)
	}
}

// Named gives the property a name, for development: under wails3 dev a named
// property keeps its value across a rebuild, unless the code gives it another
// starting value, and recordings and the app's automation know it by this name. The
// first name stands. A bound property that was never named is named after its
// control's ID and the bound target, such as title.value. It returns p, and a
// production build does nothing with the name.
func (p *Property[T]) Named(name string) *Property[T] {
	p.label(name)
	return p
}

// MarkSecret keeps the property's values out of development recordings, for
// secrets a password input does not show. A property bound to one is already
// secret. Production builds record nothing, so there it does nothing.
func (p *Property[T]) MarkSecret() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.secret = true
	if p.trace != nil {
		p.trace.MarkSecret()
	}
}

// Secret reports whether MarkSecret was called, or a password input was bound.
func (p *Property[T]) Secret() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.secret
}

func (p *Property[T]) label(name string) {
	p.record(name)
	// Under wails3 dev a named property keeps its value across a rebuild.
	keepNamed(name, p)
}

// record gives the property its name in development recordings.
func (p *Property[T]) record(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.trace == nil {
		p.trace = recordProperty(name, p.secret)
	}
}

func (p *Property[T]) labelled() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.trace == nil {
		return ""
	}
	return p.trace.Name()
}

func (p *Property[T]) shownIn(view *UI) {
	key := weak.Make(view)
	p.mu.Lock()
	defer p.mu.Unlock()
	if !slices.Contains(p.shown, key) {
		p.shown = append(slices.DeleteFunc(p.shown, func(gone weak.Pointer[UI]) bool { return gone.Value() == nil }), key)
	}
}

func (p *Property[T]) windows() []weak.Pointer[UI] {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.shown)
}

func (p *Property[T]) setFrom(value T, cause uint64) { p.set(value, cause) }

func (p *Property[T]) watchChanges(fn func(T, uint64)) (cancel func()) { return p.watch(fn) }

func (p *Property[T]) recording() recordedRef { return p }

// isSlice reports whether T is a slice: those need copying, and are not comparable.
func isSlice[T any]() bool { return reflect.TypeFor[T]().Kind() == reflect.Slice }

// same reports whether two values are equal, for any T. Empty slices are equal
// whether or not they are nil. A value Go cannot compare is compared by contents.
func same[T any](a, b T) bool {
	first, second := reflect.ValueOf(a), reflect.ValueOf(b)
	if isSlice[T]() {
		return first.Len() == 0 && second.Len() == 0 || reflect.DeepEqual(a, b)
	}
	if first.Comparable() && second.Comparable() {
		return any(a) == any(b)
	}
	return reflect.DeepEqual(a, b)
}

func own[T any](value T) T {
	if !isSlice[T]() {
		return value
	}
	original := reflect.ValueOf(value)
	if original.IsNil() {
		return value
	}
	copied := reflect.MakeSlice(original.Type(), original.Len(), original.Len())
	reflect.Copy(copied, original)
	return copied.Interface().(T)
}
