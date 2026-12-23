package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// ViewField is one field of a struct, as a view spells it.
type ViewField struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// ViewProperty is one bindable name from the manifest. Fields is what a struct
// holds, for a property of one or of rows of one.
type ViewProperty struct {
	Name   string      `json:"name"`
	Type   string      `json:"type"`
	Fields []ViewField `json:"fields,omitempty"`
}

// ViewStruct is a struct beside the views, which could be a list's rows.
type ViewStruct struct {
	Name   string      `json:"name"`
	Fields []ViewField `json:"fields"`
}

// ViewManifest lists the names the project's Go code registers.
type ViewManifest struct {
	Properties []ViewProperty `json:"properties"`
	Actions    []string       `json:"actions"`
	// ActionArgs names the struct an action takes, by action.
	ActionArgs map[string]string `json:"actionArgs,omitempty"`
	Structs    []ViewStruct      `json:"structs,omitempty"`
	// Slots lists the methods a go-element can show.
	Slots []string `json:"slots,omitempty"`
}

// ReadViewManifest loads the manifest in directory. A project without one
// returns nil and no error.
func ReadViewManifest(directory string) (*ViewManifest, error) {
	data, err := os.ReadFile(filepath.Join(directory, viewdoc.ViewManifestFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var manifest ViewManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("%s is invalid: %w", viewdoc.ViewManifestFile, err)
	}
	return &manifest, nil
}

func (m *ViewManifest) property(name string) (ViewProperty, bool) {
	for _, property := range m.Properties {
		if property.Name == name {
			return property, true
		}
	}
	return ViewProperty{}, false
}

func (m *ViewManifest) propertiesOf(kind string) []string {
	var names []string
	for _, property := range m.Properties {
		if viewdoc.KindFits(kind, property.Type) {
			names = append(names, property.Name)
		}
	}
	return names
}

// SetBinding binds a target as one undoable edit; an empty source unbinds it.
func (d *Document) SetBinding(id, target, source, mode string) error {
	n := d.Node(id)
	if n == nil {
		return fmt.Errorf("component %q does not exist", id)
	}
	if source == "" {
		return d.setNodeEntry(id, "Unbind "+target, "bindings", target, nil)
	}
	i := slices.IndexFunc(viewdoc.BindingTargetsFor(n.Type), func(t viewdoc.BindingTarget) bool { return t.Name == target })
	if i < 0 {
		return fmt.Errorf("a %s cannot bind %q", n.Type, target)
	}
	switch {
	case mode == viewdoc.BindingTwoWay && !viewdoc.BindingTargetsFor(n.Type)[i].TwoWay:
		return fmt.Errorf("%s can only bind one-way", target)
	case mode != viewdoc.BindingOneWay && mode != viewdoc.BindingTwoWay:
		return fmt.Errorf("mode must be %s or %s, not %q", viewdoc.BindingOneWay, viewdoc.BindingTwoWay, mode)
	}
	return d.setNodeEntry(id, "Bind "+target, "bindings", target, viewdoc.Binding{Source: source, Mode: mode})
}

// SetEvent maps an event to an action as one undoable edit; an empty action
// clears it.
func (d *Document) SetEvent(id, event, action string) error {
	n := d.Node(id)
	if n == nil {
		return fmt.Errorf("component %q does not exist", id)
	}
	if action == "" {
		return d.setNodeEntry(id, "Clear "+event+" action", "events", event, nil)
	}
	if !slices.ContainsFunc(viewdoc.EventTargetsFor(n.Type), func(e viewdoc.EventTarget) bool { return e.Name == event }) {
		return fmt.Errorf("a %s has no %s event", n.Type, event)
	}
	return d.setNodeEntry(id, "Set "+event+" action", "events", event, action)
}

// rowPickEntries are the bindings and events of a list that only work when a
// person can pick a row, so wiring one turns Selectable on in the same edit.
var rowPickEntries = []string{"value", "change", "click"}

// setNodeEntry rewrites one entry of a map stored in Node.Extra. Other entries
// stay verbatim, and the field disappears with its last entry. A field that does
// not decode is left alone rather than replaced.
func (d *Document) setNodeEntry(id, label, field, name string, value any) error {
	var failed error
	err := d.Update(id, label, func(n *viewdoc.Node) { failed = setEntry(n, field, name, value) })
	if err != nil {
		return err
	}
	return failed
}

// bindingIssue is a problem with one entry of a node's bindings or events. Name
// is empty when the whole field is unreadable.
type bindingIssue struct {
	Field, Name, Message string
}

// bindingIssues reports references the running application would reject, so an
// out-of-date name is shown rather than silently dropped.
func bindingIssues(n *viewdoc.Node, manifest *ViewManifest, views []string, rowEvent bool) []bindingIssue {
	var issues []bindingIssue
	report := func(field, name, format string, args ...any) {
		issues = append(issues, bindingIssue{field, name, fmt.Sprintf(format, args...)})
	}
	bindings, err := n.Bindings()
	if err != nil {
		report("bindings", "", "%v", err)
	}
	targets := viewdoc.BindingTargetsFor(n.Type)
	issues = append(issues, listIssues(n, manifest)...)
	for _, name := range sortedKeys(bindings) {
		binding := bindings[name]
		i := slices.IndexFunc(targets, func(t viewdoc.BindingTarget) bool { return t.Name == name })
		if i < 0 {
			report("bindings", name, "A %s cannot bind %q", n.Type, name)
			continue
		}
		target := targets[i]
		property, known := manifest.property(binding.Source)
		switch {
		case !known:
			report("bindings", name, "%q is not in %s", binding.Source, viewdoc.ViewManifestFile)
		case !viewdoc.KindFits(target.Kind, property.Type):
			report("bindings", name, "%q is a %s, but %s needs a %s", binding.Source, property.Type, name, target.Kind)
		}
		switch {
		case binding.Mode == viewdoc.BindingTwoWay && !target.TwoWay:
			report("bindings", name, "%s can only bind one-way", name)
		case binding.Mode != viewdoc.BindingOneWay && binding.Mode != viewdoc.BindingTwoWay:
			report("bindings", name, "Mode must be %s or %s, not %q", viewdoc.BindingOneWay, viewdoc.BindingTwoWay, binding.Mode)
		}
	}
	events, err := n.Events()
	if err != nil {
		report("events", "", "%v", err)
	}
	available := viewdoc.EventTargetsFor(n.Type)
	for _, name := range sortedKeys(events) {
		if !slices.ContainsFunc(available, func(e viewdoc.EventTarget) bool { return e.Name == name }) {
			report("events", name, "A %s has no %s event", n.Type, name)
		} else if view, opens := viewdoc.OpenedView(events[name]); opens {
			if !slices.Contains(views, view) {
				report("events", name, "There is no view called %q%s", view, hints.DidYouMean(view, views))
			}
		} else if !slices.Contains(manifest.Actions, events[name]) {
			report("events", name, "%q is not in %s", events[name], viewdoc.ViewManifestFile)
		} else if takes := manifest.ActionArgs[events[name]]; takes != "" && !rowEvent && !withNamed(n, name) {
			report("events", name, "%q takes a %s, and only a row of a list gives it one", events[name], takes)
		}
	}
	return issues
}

// withNamed reports an event whose node says where its action's value comes from.
func withNamed(n *viewdoc.Node, event string) bool {
	var with map[string]string
	if raw, ok := n.Extra["with"]; ok && json.Unmarshal(raw, &with) == nil {
		return with[event] != ""
	}
	return false
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// UpdateDatabase applies an undoable schema change. Invalid schemas remain
// editable and savable; the Database inspector reports them.
func (d *Document) UpdateDatabase(label string, mutate func(*viewdoc.DatabaseSchema) error) error {
	if mutate == nil {
		return fmt.Errorf("database update is nil")
	}
	return d.edit(label, func(next *Document) error {
		schema, err := next.Project.Database()
		if err != nil {
			return err
		}
		if err := mutate(&schema); err != nil {
			return err
		}
		return next.Project.SetDatabase(schema)
	})
}
