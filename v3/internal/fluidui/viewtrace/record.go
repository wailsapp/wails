// Package viewtrace is the format and storage of a FluidUI recording: what
// happened in a development run, and what caused it. pkg/fluidui writes records here for
// any window, built in Go or from a view, and pkg/fluidui/view adds what only a view
// knows. Tools read them from a JSON Lines file, the view_trace MCP tool or this
// package's types.
//
// It imports nothing from the toolkit or pkg/fluidui, so anything may read it.
// Production builds of pkg/fluidui do not import it at all.
package viewtrace

// FileEnv names a file that a development run appends its records to. Recording
// is also on while WAILS_FLUIDUI_MCP is set.
const FileEnv = "WAILS_FLUIDUI_TRACE"

// Format is the version in a session record. It changes when a field's meaning does.
const Format = 1

// Kind says what a record describes.
type Kind string

const (
	KindSession   Kind = "session"   // recording began; Seq and Time restart from here
	KindEvent     Kind = "event"     // a control raised an event
	KindAction    Kind = "action"    // an action started or ended
	KindProperty  Kind = "property"  // a registered property changed
	KindControl   Kind = "control"   // a binding carried a changed property to a control
	KindComponent Kind = "component" // a component raised one of its own events
	KindReload    Kind = "reload"    // a view reloaded, or refused to
	KindRebuild   Kind = "rebuild"   // wails3 dev rebuilt the app, and handed over what it kept
	KindDropped   Kind = "dropped"   // file only: Dropped records never reached it
)

// Phase separates the records of one Kind.
type Phase string

const (
	PhaseStart     Phase = "start"     // action
	PhaseEnd       Phase = "end"       // action
	PhaseApplied   Phase = "applied"   // control, reload, rebuild: what was kept
	PhaseDeferred  Phase = "deferred"  // control: its text is the user's until blur
	PhaseUnchanged Phase = "unchanged" // reload: nothing on screen differs
	PhaseRefused   Phase = "refused"   // reload: the last good view stays; rebuild: a value not kept
)

// Attribution says how far to trust a property record's Cause.
type Attribution string

const (
	// Certain means Cause wrote the value: a control, through a two-way binding.
	Certain Attribution = "certain"
	// During means the change happened while Cause was running. It may have come
	// from Cause, or from a goroutine that only overlapped it.
	During Attribution = "during"
	// Background means nothing was running, so there is no Cause.
	Background Attribution = "background"
)

// Record is one line of a recording. Which fields are set depends on Kind.
type Record struct {
	Seq  uint64 `json:"seq"`
	Time int64  `json:"t"` // nanoseconds since recording began, on the monotonic clock
	Kind Kind   `json:"kind"`
	// View is the view file, empty for a window built in Go. A property change has
	// one only through its Cause.
	View string `json:"view,omitempty"`
	// Cause is the Seq of the record that led to this one. Following it rebuilds a
	// chain. It may have left the buffer. An action's end points at its start.
	Cause       uint64      `json:"cause,omitempty"`
	Attribution Attribution `json:"attribution,omitempty"` // property only
	// Also lists other records that were running as a During Cause was.
	Also []uint64 `json:"also,omitempty"`
	// Name is the property, the action, or the component's type.
	Name   string `json:"name,omitempty"`
	Node   string `json:"node,omitempty"`
	Event  string `json:"event,omitempty"`
	Phase  Phase  `json:"phase,omitempty"`
	Target string `json:"target,omitempty"` // control: the bound control property
	Action string `json:"action,omitempty"` // component: the action connected to it

	Value  *Value `json:"value,omitempty"` // event
	Before *Value `json:"before,omitempty"`
	After  *Value `json:"after,omitempty"`
	// Arg names the property an action's In came from, when it has a name.
	Arg string `json:"arg,omitempty"`
	// In is the argument an action was queued with, on its start record: only
	// fluidui.With gives an action one. Out is what it returned, on its end record, which
	// for a func() error is its error, the same as Error. A success has no Out.
	In  *Value `json:"in,omitempty"`
	Out *Value `json:"out,omitempty"`
	// Redacted means the values are secret and were not stored.
	Redacted bool `json:"redacted,omitempty"`

	Duration int64  `json:"durationNs,omitempty"` // action end: time inside the action
	Error    string `json:"error,omitempty"`
	Panic    string `json:"panic,omitempty"`
	Reason   string `json:"reason,omitempty"`  // reload, rebuild
	Dropped  uint64 `json:"dropped,omitempty"` // dropped

	Format int    `json:"format,omitempty"` // session
	Wall   string `json:"wall,omitempty"`   // session: the wall clock when Time was 0
	PID    int    `json:"pid,omitempty"`    // session
}

// Value is a value as it was, or the start of it if it was too long.
type Value struct {
	// Type is string, bool, float64 or []string, json for a struct, map or other
	// composite that encoding/json carries, or text for a description of anything
	// else. A json value cut short holds the start of its text as a string.
	Type string `json:"type"`
	// Data is what the Go type holds. A float64 that JSON cannot carry, such as
	// NaN, is its name as a string. Readers should accept any JSON here, since a
	// typed action's In and Out will be structured.
	Data any `json:"value"`
	// Length is set when Data was shortened: the whole value's bytes, or items for
	// a list.
	Length int `json:"length,omitempty"`
}

// Page is a read of the buffer.
type Page struct {
	Records []Record `json:"records"`
	// Next is the since to pass for the records after these.
	Next uint64 `json:"next"`
	// Latest is the newest Seq recorded so far.
	Latest uint64 `json:"latest"`
	// Missed counts records after since that the buffer no longer holds.
	Missed uint64 `json:"missed"`
	// Dropped counts every record the buffer has overwritten.
	Dropped uint64 `json:"dropped"`
	// Truncated counts every value and text that was shortened.
	Truncated uint64 `json:"truncated"`
	// Failed counts records lost to a failure inside the recorder.
	Failed   uint64 `json:"failed"`
	Capacity int    `json:"capacity"`
}
