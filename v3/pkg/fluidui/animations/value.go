package animations

import "math"

// Value is a small observable scalar, the Go counterpart of a motion value.
// It is deliberately not goroutine-safe: UI values belong to the UI goroutine.
type Value struct {
	value     float64
	listeners []valueListener
	nextID    int
}

type valueListener struct {
	id int
	fn func(float64)
}

// NewValue returns an observable value.
func NewValue(value float64) *Value { return &Value{value: value} }

// Get returns the current value.
func (v *Value) Get() float64 {
	if v == nil {
		return 0
	}
	return v.value
}

// Set changes the value and notifies listeners when the numeric value changed.
func (v *Value) Set(value float64) {
	if v == nil || value == v.value || math.IsNaN(value) {
		return
	}
	v.value = value
	for _, listener := range append([]valueListener{}, v.listeners...) {
		listener.fn(value)
	}
}

// OnChange subscribes to future changes and returns an unsubscribe function.
func (v *Value) OnChange(fn func(float64)) func() {
	if v == nil || fn == nil {
		return func() {}
	}
	v.nextID++
	id := v.nextID
	v.listeners = append(v.listeners, valueListener{id: id, fn: fn})
	return func() {
		for i, listener := range v.listeners {
			if listener.id == id {
				v.listeners = append(v.listeners[:i], v.listeners[i+1:]...)
				return
			}
		}
	}
}

// Derived is a value mapped from another value. Its subscription is released
// with Stop (or the returned unsubscribe callback).
type Derived struct {
	source *Value
	value  *Value
	fn     func(float64) float64
	stop   func()
}

// Derive maps source through fn and keeps the result live until Stop.
func (v *Value) Derive(fn func(float64) float64) *Derived {
	if v == nil || fn == nil {
		return &Derived{value: NewValue(0)}
	}
	d := &Derived{source: v, value: NewValue(fn(v.Get())), fn: fn}
	d.stop = v.OnChange(func(next float64) { d.value.Set(fn(next)) })
	return d
}

// Get returns the derived value.
func (d *Derived) Get() float64 {
	if d == nil || d.value == nil {
		return 0
	}
	return d.value.Get()
}

// Value returns the observable derived value.
func (d *Derived) Value() *Value {
	if d == nil {
		return nil
	}
	return d.value
}

// Stop unsubscribes from the source. It is safe to call more than once.
func (d *Derived) Stop() {
	if d == nil || d.stop == nil {
		return
	}
	d.stop()
	d.stop = nil
}

// SpringValue is an observable scalar following a target through a spring. Call
// Step from the host clock; it reports whether the value changed.
type SpringValue struct {
	value   *Value
	spring  Spring
	solver  *SpringSolver
	start   float64
	running bool
}

// NewSpringValue starts at initial and settles immediately until Set is called.
func NewSpringValue(initial float64, spring Spring) *SpringValue {
	return &SpringValue{value: NewValue(initial), spring: spring.normalized()}
}

// Value returns the observable current value.
func (s *SpringValue) Value() *Value {
	if s == nil {
		return nil
	}
	return s.value
}

// Set retargets from the current displayed value and velocity.
func (s *SpringValue) Set(target float64, now float64) {
	if s == nil || math.IsNaN(target) || math.IsInf(target, 0) {
		return
	}
	current := s.value.Get()
	velocity := 0.0
	if s.solver != nil && s.running && now >= s.start {
		current, velocity = s.solver.Sample(now - s.start)
	}
	s.solver = NewSpringSolver(s.spring, current, target, velocity)
	s.start, s.running = now, true
}

// Step samples at now and reports whether it changed the observable value.
func (s *SpringValue) Step(now float64) bool {
	if s == nil || !s.running || s.solver == nil {
		return false
	}
	if now < s.start {
		return false
	}
	elapsed := now - s.start
	value, _ := s.solver.Sample(elapsed)
	s.value.Set(value)
	if s.solver.Settled(elapsed) {
		s.value.Set(s.solver.To())
		s.running = false
		return true
	}
	return true
}

// Settled reports whether the spring is at rest.
func (s *SpringValue) Settled() bool { return s == nil || !s.running }
