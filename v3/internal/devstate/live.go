package devstate

import (
	"encoding/json"
	"errors"
	"sync"
)

// Property is a named property as a running build shows it: what Constructor's State
// panel lists and an agent reads.
type Property struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Value is the property's JSON. It is absent for a secret, and for a value that
	// cannot be written out, when Note says why.
	Value  json.RawMessage `json:"value,omitempty"`
	Secret bool            `json:"secret,omitempty"`
	Note   string          `json:"note,omitempty"`
}

// Live is a running build's named properties, to read and to change while it runs.
// Changing one goes through the property's own Set, so its watchers, bindings and
// the window follow, as they do when a control changes it.
type Live interface {
	Properties() []Property
	SetProperty(name string, value json.RawMessage) error
}

// ErrNoProperties is the answer of a build that lists no properties: a production
// build, or one whose package ui has not started.
var ErrNoProperties = errors.New("this build lists no named properties: it is not a development build")

var (
	liveMu sync.Mutex
	live   Live
)

// SetLive is how package ui offers its properties.
func SetLive(l Live) {
	liveMu.Lock()
	defer liveMu.Unlock()
	live = l
}

// Properties lists the running build's named properties, sorted by name.
func Properties() ([]Property, error) {
	l := liveNow()
	if l == nil {
		return nil, ErrNoProperties
	}
	return l.Properties(), nil
}

// SetProperty changes a named property of the running build. value is JSON of the
// property's type.
func SetProperty(name string, value json.RawMessage) error {
	l := liveNow()
	if l == nil {
		return ErrNoProperties
	}
	return l.SetProperty(name, value)
}

func liveNow() Live {
	liveMu.Lock()
	defer liveMu.Unlock()
	return live
}

var (
	windowMu   sync.Mutex
	keepWindow func(ui any, window string)
)

// SetKeepWindow is how package ui offers to keep a window's widgets across a rebuild.
func SetKeepWindow(keep func(ui any, window string)) {
	windowMu.Lock()
	defer windowMu.Unlock()
	keepWindow = keep
}

// KeepWindow has a window's widgets kept across a rebuild, under the window's name.
// ui is the window's *fluidui.UI. The window package calls it as the window's view is
// made; it does nothing in a build where package ui offered nothing.
func KeepWindow(ui any, window string) {
	windowMu.Lock()
	keep := keepWindow
	windowMu.Unlock()
	if keep != nil {
		keep(ui, window)
	}
}
