//go:build !production

package fluidui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"weak"

	"github.com/wailsapp/wails/v3/internal/devstate"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

// Keeping state across a rebuild under wails3 dev.
//
// A property is named when it is bound to a control (title.value) or given a name
// with Named. Under wails3 dev each named property is listed here, by a weak
// reference, so that when a rebuild replaces this build its values can be handed to
// the next one; and a named property in the build that starts takes the value its
// name had, at the moment it is named, which is before the window's first frame.
// Nothing here runs without wails3 dev, and a production build has none of it.

// rebuildClient is this process's connection to wails3 dev, or nil without one.
var rebuildClient = devstate.Connect

// liveWanted reports a build whose properties an automation client may read and
// change while it runs, as Constructor's State panel and an agent do.
var liveWanted = sync.OnceValue(func() bool { return os.Getenv(viewtrace.AutomationEnv) != "" })

// listing reports whether named properties are listed at all: under wails3 dev, or
// with automation on.
func listing(client *devstate.Client) bool { return client != nil || liveWanted() }

func init() { devstate.SetLive(liveProperties{}) }

// rebuild is what this process keeps.
var rebuild = newRebuildState()

type rebuildState struct {
	mu        sync.Mutex
	byName    map[string]*keptValue
	owners    map[any]string  // what is kept, by its weak pointer, to its name
	shared    map[string]bool // names that two things have
	restored  map[string]bool // names whose value has been given back
	serving   bool
	collected []func(*devstate.Snapshot) // what else a snapshot holds: windows
	noted     map[string]bool
	recorded  bool // what was handed over is on the Timeline
}

type keptValue struct {
	owner any // a weak.Pointer to what is kept, which identifies it
	kind  string
	start json.RawMessage // its value when it was named
	alive func() bool
	// value returns the value to hand over, or why it cannot be. A secret, or what
	// has gone, returns neither.
	value  func() (v devstate.Value, why string, ok bool)
	secret func() bool
	// set changes it to a value given as JSON, through its own Set. cause is the
	// Timeline record that asked for it.
	set func(raw json.RawMessage, cause uint64) error
}

func newRebuildState() *rebuildState {
	return &rebuildState{byName: map[string]*keptValue{}, owners: map[any]string{}, shared: map[string]bool{}, restored: map[string]bool{}, noted: map[string]bool{}}
}

// keptProperty is a Property, whatever it holds: what keepNamed needs of it.
type keptProperty interface {
	Secret() bool
	keptType() string
	keptValue() (devstate.Value, string, bool)
	restoreKept(devstate.Value, uint64) string
	// weakly returns what identifies the property, and a way to reach it that does
	// not keep it alive.
	weakly() (owner any, held func() keptProperty)
}

func (p *Property[T]) keptValue() (devstate.Value, string, bool) { return encodeKept(p.Get()) }

func (p *Property[T]) keptType() string { return reflect.TypeFor[T]().String() }

// restoreKept sets the property to a handed-over value. cause is the Timeline record
// that set it, or 0.
func (p *Property[T]) restoreKept(v devstate.Value, cause uint64) string {
	var value T
	if why := decodeKept(v, &value); why != "" {
		return why
	}
	p.set(value, cause)
	return ""
}

func (p *Property[T]) weakly() (any, func() keptProperty) {
	w := weak.Make(p)
	return w, func() keptProperty {
		if p := w.Value(); p != nil {
			return p
		}
		return nil
	}
}

// keepNamed lists a named property, and gives it back the value its name had in the
// build this one replaced. p is a *Property, of any type: the hook in Property.label
// is not generic, so a production build, where it is empty, has nothing of it.
func keepNamed(name string, p any) {
	property, ok := p.(keptProperty)
	client := rebuildClient()
	if !ok || name == "" || !listing(client) {
		return
	}
	owner, held := property.weakly()
	kind := property.keptType()
	entry := &keptValue{owner: owner, kind: kind, alive: func() bool { return held() != nil }}
	if start, _, ok := property.keptValue(); ok {
		entry.start = start.JSON
	}
	entry.value = func() (devstate.Value, string, bool) {
		property := held()
		if property == nil || property.Secret() {
			return devstate.Value{}, "", false
		}
		return property.keptValue()
	}
	entry.secret = func() bool { p := held(); return p != nil && p.Secret() }
	entry.set = func(raw json.RawMessage, cause uint64) error {
		property := held()
		if property == nil {
			return fmt.Errorf("%s has gone", name)
		}
		if why := property.restoreKept(devstate.Value{Type: kind, JSON: raw}, cause); why != "" {
			return fmt.Errorf("%s is a %s, and %s is not one", name, kind, shortJSON(raw))
		}
		return nil
	}
	if !rebuild.list(client, name, entry) || property.Secret() || client == nil {
		return
	}
	if v, ok := rebuild.valueFor(client, name); ok && sameStart(v, entry) {
		if why := property.restoreKept(v, 0); why != "" {
			client.Note(name + ": " + why + ", so it started fresh")
			recordRebuild(viewtrace.PhaseRefused, name, why)
		}
	}
}

// navHistory is what a Nav hands over.
type navHistory struct {
	Entries []string `json:"entries"`
	At      int      `json:"at"`
}

// keepNav lists a named Nav, and puts it back where it was and where it had been.
func keepNav(name string, n *Nav) {
	client := rebuildClient()
	if name == "" || !listing(client) {
		return
	}
	owner := weak.Make(n)
	entry := &keptValue{owner: owner, kind: "fluidui.Nav", alive: func() bool { return owner.Value() != nil }, secret: func() bool { return false }}
	if entries, at := n.history(); len(entries) > 0 {
		if start, _, ok := encodeKept(navHistory{Entries: entries, At: at}); ok {
			entry.start = start.JSON
		}
	}
	entry.value = func() (devstate.Value, string, bool) {
		n := owner.Value()
		if n == nil {
			return devstate.Value{}, "", false
		}
		entries, at := n.history()
		return encodeKept(navHistory{Entries: entries, At: at})
	}
	// A Nav is changed by going to a place, as Set does, or to a whole history.
	entry.set = func(raw json.RawMessage, cause uint64) error {
		n := owner.Value()
		if n == nil {
			return fmt.Errorf("%s has gone", name)
		}
		var place string
		if json.Unmarshal(raw, &place) == nil {
			n.setFrom(place, cause)
			return nil
		}
		var history navHistory
		if err := json.Unmarshal(raw, &history); err != nil || len(history.Entries) == 0 || history.At < 0 || history.At >= len(history.Entries) {
			return fmt.Errorf("%s is a fluidui.Nav: give a place, or {\"entries\": [...], \"at\": n}", name)
		}
		n.restore(history.Entries, history.At)
		return nil
	}
	if !rebuild.list(client, name, entry) || client == nil {
		return
	}
	if v, ok := rebuild.valueFor(client, name); ok && sameStart(v, entry) {
		var history navHistory
		if why := decodeKept(v, &history); why != "" {
			client.Note(name + ": " + why + ", so it started fresh")
			recordRebuild(viewtrace.PhaseRefused, name, why)
			return
		}
		n.restore(history.Entries, history.At)
	}
}

// sameStart reports whether a handed-over value may come back: the code gave it the
// same start in both builds, so what changed it was the person using the app. A value
// of another type goes on, to be refused with the reason.
func sameStart(v devstate.Value, entry *keptValue) bool {
	return v.Type != entry.kind || v.Start == nil || bytes.Equal(v.Start, entry.start)
}

// list lists one named thing, reporting whether it is the first with its name. The
// first name something is given stands.
func (r *rebuildState) list(client *devstate.Client, name string, entry *keptValue) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, named := r.owners[entry.owner]; named {
		return false
	}
	r.owners[entry.owner] = name
	if other, taken := r.byName[name]; taken && other.alive() {
		// Two things with one name: which value belongs to which cannot be told, so
		// neither is handed over.
		r.shared[name] = true
		return false
	}
	r.byName[name] = entry
	r.serve(client)
	return true
}

// also adds what else a snapshot holds, such as a window's widgets.
func (r *rebuildState) also(client *devstate.Client, collect func(*devstate.Snapshot)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.collected = append(r.collected, collect)
	r.serve(client)
}

// serve answers wails3 dev's request for a snapshot. r.mu is held.
func (r *rebuildState) serve(client *devstate.Client) {
	if client != nil && !r.serving {
		r.serving = true
		client.Serve(r.collect)
	}
}

// collect is the snapshot this build hands the next.
func (r *rebuildState) collect() *devstate.Snapshot {
	r.mu.Lock()
	kept := make(map[string]*keptValue, len(r.byName))
	names := make([]string, 0, len(r.byName))
	for name, k := range r.byName {
		if !r.shared[name] {
			kept[name] = k
			names = append(names, name)
		}
	}
	shared := make([]string, 0, len(r.shared))
	for name := range r.shared {
		shared = append(shared, name)
	}
	collected := slices.Clone(r.collected)
	r.mu.Unlock()

	sort.Strings(names)
	sort.Strings(shared)
	snapshot := &devstate.Snapshot{Properties: map[string]devstate.Value{}}
	for _, name := range names {
		v, why, ok := kept[name].value()
		switch {
		case ok && bytes.Equal(v.JSON, kept[name].start):
			// Still what the code gave it: nothing to hand over.
		case ok:
			v.Start = kept[name].start
			snapshot.Properties[name] = v
		case why != "":
			snapshot.Dropped = append(snapshot.Dropped, name+": "+why)
		}
	}
	for _, name := range shared {
		snapshot.Dropped = append(snapshot.Dropped, name+": two properties have this name, so neither was kept; give one its own with Named")
	}
	for _, collect := range collected {
		collect(snapshot)
	}
	return snapshot
}

// valueFor returns the value a name had in the build this one replaced, once.
func (r *rebuildState) valueFor(client *devstate.Client, name string) (devstate.Value, bool) {
	state := r.state(client)
	if state == nil {
		return devstate.Value{}, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := state.Properties[name]
	if !ok || r.restored[name] {
		return devstate.Value{}, false
	}
	r.restored[name] = true
	return v, true
}

// state is what the build this one replaced handed over, if anything.
func (r *rebuildState) state(client *devstate.Client) *devstate.Snapshot {
	state, reason := client.State()
	r.mu.Lock()
	first := !r.recorded
	r.recorded = true
	seen := reason == "" || r.noted[reason]
	if reason != "" {
		r.noted[reason] = true
	}
	r.mu.Unlock()
	if !seen {
		client.Note(reason)
	}
	if first && state != nil {
		if !state.Empty() {
			widgets := 0
			for _, window := range state.Windows {
				widgets += len(window.Widgets)
			}
			recordRebuild(viewtrace.PhaseApplied, "", fmt.Sprintf("kept %d values and %d widget states from the build before", len(state.Properties), widgets))
		}
		for _, line := range state.Dropped {
			name, why, _ := strings.Cut(line, ": ")
			recordRebuild(viewtrace.PhaseRefused, name, why)
		}
	}
	return state
}

// recordRebuild puts what a rebuild kept, or could not, on the Timeline.
func recordRebuild(phase viewtrace.Phase, name, reason string) {
	session := viewtrace.Current()
	if session == nil {
		return
	}
	defer session.Recorder.Guard()
	session.Recorder.Add(viewtrace.Record{Kind: viewtrace.KindRebuild, Phase: phase, Name: name, Reason: session.Recorder.Clip(reason)})
}

// encodeKept is a value as it is handed over: its type, and its JSON. A value that
// would not come back the same, such as one holding a pointer, a function or a field
// JSON leaves out, is not handed over, and the developer is told.
func encodeKept[T any](value T) (devstate.Value, string, bool) {
	kind := reflect.TypeFor[T]().String()
	data, err := json.Marshal(value)
	if err != nil {
		return devstate.Value{}, fmt.Sprintf("a %s cannot be written out (%v), so it was not kept", kind, err), false
	}
	var back T
	if err := json.Unmarshal(data, &back); err != nil || !same(value, back) {
		return devstate.Value{}, fmt.Sprintf("a %s does not come back the same once written out, so it was not kept", kind), false
	}
	return devstate.Value{Type: kind, JSON: data}, "", true
}

// decodeKept reads a handed-over value into v, or says why it cannot be.
func decodeKept[T any](kept devstate.Value, v *T) string {
	if kind := reflect.TypeFor[T]().String(); kind != kept.Type {
		return fmt.Sprintf("its type changed from %s to %s", kept.Type, kind)
	}
	decoder := json.NewDecoder(bytes.NewReader(kept.JSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return "its type changed"
	}
	return ""
}

// liveProperties offers this build's named properties to automation: Constructor's
// State panel and an agent's get_property and set_property.
type liveProperties struct{}

func (liveProperties) Properties() []devstate.Property {
	r := rebuild
	r.mu.Lock()
	names := make([]string, 0, len(r.byName))
	entries := make(map[string]*keptValue, len(r.byName))
	for name, entry := range r.byName {
		if !r.shared[name] && entry.alive() {
			names = append(names, name)
			entries[name] = entry
		}
	}
	r.mu.Unlock()
	sort.Strings(names)
	list := make([]devstate.Property, 0, len(names))
	for _, name := range names {
		entry := entries[name]
		p := devstate.Property{Name: name, Type: entry.kind}
		if entry.secret() {
			p.Secret = true
		} else if v, why, ok := entry.value(); ok {
			p.Value = v.JSON
		} else {
			p.Note = why
		}
		list = append(list, p)
	}
	return list
}

func (liveProperties) SetProperty(name string, value json.RawMessage) error {
	r := rebuild
	r.mu.Lock()
	entry, ok := r.byName[name]
	shared := r.shared[name]
	r.mu.Unlock()
	switch {
	case shared:
		return fmt.Errorf("two properties are named %s; give one its own with Named", name)
	case !ok || !entry.alive():
		return fmt.Errorf("no property is named %s", name)
	case entry.secret():
		return fmt.Errorf("%s is secret, so it cannot be changed from outside the app", name)
	}
	return entry.set(value, recordOutsideSet(name, value))
}

// recordOutsideSet puts a change asked for from outside the app, by Constructor's
// State panel or an agent, on the Timeline, as the cause of the property's change.
func recordOutsideSet(name string, value json.RawMessage) uint64 {
	session := viewtrace.Current()
	if session == nil {
		return 0
	}
	defer session.Recorder.Guard()
	recorder := session.Recorder
	return recorder.Add(viewtrace.Record{Kind: viewtrace.KindEvent, Node: name, Event: "set from outside", Value: recorder.Capture(shortJSON(value))})
}

// shortJSON is a value as an error quotes it.
func shortJSON(raw json.RawMessage) string {
	text := strings.TrimSpace(string(raw))
	if len(text) > 60 {
		text = text[:57] + "..."
	}
	return text
}
