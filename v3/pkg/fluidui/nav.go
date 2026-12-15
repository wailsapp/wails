package fluidui

import (
	"slices"
	"sync"
	"weak"
)

// Nav is where the user is, and where they have been: a Ref[string] with history,
// for Pages or anything else that follows a name.
//
//	nav := fluidui.NewNav("notes")
//	fluidui.Button("back", "Back").OnClick(nav.Back)
//
// Set goes to a new place and clears what was ahead, as a link in a browser does.
// Setting the current place does nothing. Back and Forward move through what is
// behind and ahead, and do nothing at either end. Like a Property it is safe to use
// from any goroutine.
type Nav struct {
	mu      sync.Mutex
	entries []string
	at      int
	// current tells watchers. It can run behind entries for a moment between two
	// goroutines, so Get and what watchers hear read entries.
	current Property[string]
}

// NewNav returns a Nav at start, with no history.
func NewNav(start string) *Nav {
	n := &Nav{entries: []string{start}}
	n.current.value = start
	return n
}

// Get returns the current place.
func (n *Nav) Get() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.entries[n.at]
}

// Set goes to place.
func (n *Nav) Set(place string) { n.setFrom(place, 0) }

// Watch calls fn after each move, on the goroutine that made it. The returned
// function stops watching.
func (n *Nav) Watch(fn func(string)) (cancel func()) {
	return n.watchChanges(func(place string, _ uint64) { fn(place) })
}

// Back goes to the previous place, if there is one.
func (n *Nav) Back() { n.step(-1) }

// Forward goes to the place Back left, if there is one.
func (n *Nav) Forward() { n.step(1) }

// CanBack reports whether there is somewhere to go back to.
func (n *Nav) CanBack() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.at > 0
}

// CanForward reports whether there is somewhere to go forward to.
func (n *Nav) CanForward() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.at < len(n.entries)-1
}

func (n *Nav) step(by int) {
	n.mu.Lock()
	at := n.at + by
	if at < 0 || at >= len(n.entries) {
		n.mu.Unlock()
		return
	}
	n.at = at
	place := n.entries[at]
	n.mu.Unlock()
	n.current.set(place, 0)
}

func (n *Nav) setFrom(place string, cause uint64) {
	n.mu.Lock()
	if n.entries[n.at] == place {
		n.mu.Unlock()
		return
	}
	n.entries = append(n.entries[:n.at+1], place)
	n.at++
	n.mu.Unlock()
	n.current.set(place, cause)
}

func (n *Nav) watchChanges(fn func(string, uint64)) (cancel func()) {
	return n.current.watch(func(_ string, change uint64) { fn(n.Get(), change) })
}

func (n *Nav) recording() recordedRef { return navRecording{n} }

// navRecording names a Nav. Its current place is recorded, as any property is, but
// what is kept across a rebuild is where it is and where it has been.
type navRecording struct{ n *Nav }

func (r navRecording) label(name string) {
	r.n.current.record(name)
	keepNav(name, r.n)
}
func (r navRecording) labelled() string { return r.n.current.labelled() }
func (r navRecording) Secret() bool     { return r.n.current.Secret() }
func (r navRecording) MarkSecret()      { r.n.current.MarkSecret() }

// history returns where the Nav has been and where it is.
func (n *Nav) history() (entries []string, at int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Clone(n.entries), n.at
}

// restore puts the Nav back where a history says, as a rebuild under wails3 dev does.
func (n *Nav) restore(entries []string, at int) {
	if len(entries) == 0 || at < 0 || at >= len(entries) {
		return
	}
	n.mu.Lock()
	n.entries, n.at = slices.Clone(entries), at
	n.mu.Unlock()
	n.current.set(entries[at], 0)
}

func (n *Nav) shownIn(view *UI) { n.current.shownIn(view) }

func (n *Nav) windows() []weak.Pointer[UI] { return n.current.windows() }
