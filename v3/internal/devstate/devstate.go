// Package devstate carries an application's state across a rebuild under wails3 dev.
//
// wails3 dev runs a Broker on a loopback port and names it, with a token, in the
// environment of each application it starts. An application built for development
// connects once it holds state worth keeping. When a rebuild starts the next build,
// that build asks for state; the broker asks the build still running for a Snapshot,
// and passes it on. Nothing is written to disk, so an application started by hand, a
// fresh wails3 dev, or a build that failed is handed nothing.
package devstate

import (
	"encoding/json"
)

// Env names the broker, as token@host:port. An application without it keeps nothing.
const Env = "WAILS_DEV_STATE"

// LaunchEnv numbers each start of the application in one wails3 dev run, so the
// broker can tell the build that is starting from the one it replaces.
const LaunchEnv = "WAILS_DEV_STATE_LAUNCH"

// Snapshot is what one build hands the next.
type Snapshot struct {
	// Properties are named properties, by name.
	Properties map[string]Value `json:"properties,omitempty"`
	// Windows hold widget state, by the window's name or title.
	Windows map[string]Window `json:"windows,omitempty"`
	// Dropped says what the build that was running could not hand over, and why.
	Dropped []string `json:"dropped,omitempty"`
}

// Empty reports a snapshot with nothing to restore.
func (s *Snapshot) Empty() bool {
	return s == nil || len(s.Properties) == 0 && len(s.Windows) == 0
}

// Value is one named value: its Go type, which must match for it to come back, its
// JSON, and the JSON it started from.
type Value struct {
	Type string          `json:"type"`
	JSON json.RawMessage `json:"json"`
	// Start is the value it had when it was named. It comes back only into a build
	// whose code gives it the same start: a default changed in code shows.
	Start json.RawMessage `json:"start,omitempty"`
}

// Window is the state of one window's widgets.
type Window struct {
	Focused string            `json:"focused,omitempty"`
	Widgets map[string]Widget `json:"widgets,omitempty"`
}

// Widget is what the user did to one widget: where it was scrolled, the caret and
// selection, and, for a widget bound to nothing, its value with the value the code
// gave it, which must be the same in the next build for the value to come back.
type Widget struct {
	Scroll    *[2]float64 `json:"scroll,omitempty"`
	Selection *[2]int     `json:"selection,omitempty"`
	Value     *Fields     `json:"value,omitempty"`
	Start     *Fields     `json:"start,omitempty"`
}

// Fields are the values a widget holds of its own.
type Fields struct {
	Text    string  `json:"text,omitempty"`
	Choice  string  `json:"choice,omitempty"`
	Checked bool    `json:"checked,omitempty"`
	Open    bool    `json:"open,omitempty"`
	Number  float64 `json:"number,omitempty"`
}

// message is one line of the protocol, in either direction.
type message struct {
	Type   string    `json:"type"`
	Token  string    `json:"token,omitempty"`
	Launch int       `json:"launch,omitempty"`
	ID     int       `json:"id,omitempty"`
	State  *Snapshot `json:"state,omitempty"`
	Reason string    `json:"reason,omitempty"`
	Text   string    `json:"text,omitempty"`
}

const (
	msgHello    = "hello"    // app → broker: token, launch
	msgWant     = "want"     // app → broker: the state for this launch, please
	msgState    = "state"    // broker → app: the state, or none with a reason
	msgSnapshot = "snapshot" // broker → app: collect a snapshot (id); app → broker: here it is
	msgNote     = "note"     // app → broker: a line for the developer
)
