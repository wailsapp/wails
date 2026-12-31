//go:build !production

package view

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// tracer connects Bindings to the recording. Its session is nil when recording is
// off, and every hook starts by checking that. The toolkit records events, actions,
// properties and what reaches controls; what is left here is what only a view knows.
type tracer struct{ session *viewtrace.Session }

func newTracer() tracer { return tracer{viewtrace.Current()} }

func (t tracer) recording() bool { return t.session != nil }

// tracedNode is what an event needs to know about the node that raised it.
type tracedNode struct {
	node     *viewdoc.Node
	password bool
}

// viewTrace records one view.
type viewTrace struct {
	tracer
	view  string
	nodes map[string]*tracedNode // by widget ID
}

func newViewTrace(bindings *Bindings, view string) viewTrace {
	return viewTrace{tracer: bindings.trace, view: view}
}

// loaded runs each time a view is parsed, before any of its values can reach a
// record. What it finds secret is scrubbed from what was recorded earlier, which
// is everything for the first view: the file only starts after it. That first
// time, it also reads the other views beside it, whose windows may open later.
func (t *viewTrace) loaded(v *View, files fs.FS, name string) {
	if t.session == nil {
		return
	}
	defer t.session.Recorder.Guard()
	secret := map[string]bool{}
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		secret[node.ID] = viewdoc.IsPassword(node)
		return true
	})
	for _, binding := range v.bindings {
		if secret[binding.node.ID] {
			binding.property.markSecret()
		}
	}
	for _, binding := range v.bindings {
		if binding.property.secret() {
			secret[binding.node.ID] = true
		}
	}
	t.session.Recorder.Scrub(func(record *viewtrace.Record) bool {
		return record.Kind == viewtrace.KindEvent && record.View == t.view && secret[record.Node]
	})
	if !t.session.FirstView() {
		return
	}
	others, _ := fs.Glob(files, path.Join(path.Dir(name), "*.view.json"))
	for _, other := range others {
		if other != name {
			_, _ = parseView(files, other, v.source.bindings, true)
		}
	}
	t.session.Follow()
}

// index learns the nodes of what populate just built.
func (t *viewTrace) index(v *View) {
	if t.session == nil {
		return
	}
	nodes := map[string]*tracedNode{}
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		nodes[viewdoc.WidgetID(node.ID)] = &tracedNode{node: node, password: viewdoc.IsPassword(node)}
		return true
	})
	t.nodes = nodes
}

// describe tells the toolkit how an event looks in the recording: by the node that
// raised it, with the value that node reports. What is not part of a node, or a tool
// drawing a project without its application, is not recorded.
func (t *viewTrace) describe(v *View, event fluidui.Event) (fluidui.EventName, bool) {
	owner, _, _ := strings.Cut(event.ID, "::")
	traced := t.nodes[owner]
	if traced == nil || t.session == nil {
		return fluidui.EventName{}, false
	}
	named := fluidui.EventName{Node: traced.node.ID, Secret: traced.password}
	if value, reported := v.eventValue(traced.node, event); reported {
		named.Value = value
	}
	return named, true
}

// component records a component event, and the action its node runs for the same
// control event, if there is one.
func (t *viewTrace) component(v *View, event wiredEvent, raised ComponentEvent) {
	if t.session == nil {
		return
	}
	defer t.session.Recorder.Guard()
	record := viewtrace.Record{Kind: viewtrace.KindComponent, View: t.view, Cause: t.session.Recorder.Current(), Name: raised.Component, Node: raised.Node, Event: raised.Event}
	for _, other := range v.events {
		if other.node == event.node && other.name == event.name && other.actionName != "" {
			record.Action = other.actionName
		}
	}
	t.session.Recorder.Add(record)
}

// reload records the outcome of applyReload, after adopt has run.
func (t *viewTrace) reload(v *View, result *reload, err error) {
	if t.session == nil {
		return
	}
	defer t.session.Recorder.Guard()
	record := viewtrace.Record{Kind: viewtrace.KindReload, View: t.view, Phase: viewtrace.PhaseApplied, Reason: "the view was read again"}
	switch {
	case err != nil:
		record.Phase, record.Reason = viewtrace.PhaseRefused, t.session.Recorder.Clip(fmt.Sprint(err))
	case result.registered:
		record.Reason = "a component was registered"
	}
	// adopt leaves the window in place when nothing on screen would change.
	if err == nil && v.window != result.view.window {
		record.Phase = viewtrace.PhaseUnchanged
	}
	t.session.Recorder.Add(record)
}
