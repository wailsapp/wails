// Package view loads native Wails views from *.view.json files and binds them to
// Go state. Business logic stays in Go: a view names properties and actions, and
// the application registers them.
//
// This package is experimental and is enabled by features.FluidUIEnabled.
package view

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// valueKind names a bound type. The names are also what views.manifest.json
// records, so viewgen must spell them the same way.
type valueKind string

const (
	stringValue valueKind = "string"
	boolValue   valueKind = "bool"
	numberValue valueKind = "float64"
	listValue   valueKind = "[]string"
)

var listType = reflect.TypeFor[[]string]()

// valueType returns the kind of T and the plain Go type that bindings carry, so
// a defined type such as `type Mode string` binds like its underlying type.
func valueType[T fluidui.Value]() (valueKind, reflect.Type) {
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Bool:
		return boolValue, reflect.TypeFor[bool]()
	case reflect.Float64:
		return numberValue, reflect.TypeFor[float64]()
	case reflect.Slice:
		return listValue, listType
	}
	return stringValue, reflect.TypeFor[string]()
}

// boundProperty is a registered property. ref is a fluidui.Ref of the plain type its kind
// names, whatever type the application declared, which is what the toolkit binds.
type boundProperty struct {
	kind       valueKind
	readOnly   bool
	ref        any
	rows       rowSource // what makes a list of it, if it holds rows
	get        func() any
	set        func(value any)
	markSecret func()
	secret     func() bool
	// whole marks a number that only takes whole numbers, as an int field does, so
	// that a field typed into does not give it 1.5.
	whole bool
	// typedOver marks a value a field shows as text, a number or a time, which a
	// form starts with: the field selects it as it takes focus, so that what is
	// typed replaces the 0 or today's date rather than following it.
	typedOver bool
	// money is the currency of a number that holds money, and locale the locale a
	// number is written in, which a field shows it and reads it in. See money.go.
	money, locale string
}

// Bindings names the properties and actions that views may reference. Names are
// registry keys such as preferences.name, resolved once when a view loads.
type Bindings struct {
	properties map[string]boundProperty
	actions    map[string]fluidui.Action
	typed      map[string]typedAction
	slots      map[string]func() fluidui.Element

	// standIns marks properties made up from a manifest. See ManifestBindings.
	standIns bool
	trace    tracer

	// data connects data files, in a project that has any, and loading lets one view
	// load at a time, because what it does replaces properties.
	data    DataProvider
	loading sync.Mutex
	// fromSources lists the names a source registered, which it may replace.
	fromSources map[string]bool
	// formats are the formats of each source's fields, by the name its rows are bound
	// by, as products.rows. See money.go.
	formats map[string]map[string]viewdoc.CellFormat
	// exports are the sources' CSV exports, which a view gives what it shows: see csv.go.
	exports sync.Map // action name → func(CSVExport) error

	mu         sync.Mutex
	components viewdoc.ProjectComponents
	nextID     int
	listeners  map[int]func()
	toasts     map[int]func(Toast) // the open views, which show a toast; see Bindings.Toast
	shown      map[string]bool     // the view files that have opened
	windows    map[string]*application.WebviewWindow
}

// NewBindings returns an empty registry.
func NewBindings() *Bindings {
	return &Bindings{properties: map[string]boundProperty{}, actions: map[string]fluidui.Action{}, typed: map[string]typedAction{}, slots: map[string]func() fluidui.Element{},
		components: viewdoc.ProjectComponents{}, listeners: map[int]func(){}, shown: map[string]bool{}, windows: map[string]*application.WebviewWindow{}, trace: newTracer()}
}

// RegisterComponent makes a serialised component available to every view using
// these bindings, exactly as if its file were in views/components. It can be
// called at any time from any goroutine: open views that use the type redraw, and
// registering a name again replaces it. The data is a component file, so a
// component written by a tool or an LLM can arrive while the application runs.
//
// Its events fire without any Go written for them; see View.OnComponentEvent. Its
// bindings can only name properties the application already registered.
//
// A component that is wrong in itself returns an error and changes nothing. One
// that is only wrong for a view using it, such as an unknown action, leaves that
// view as it was and reaches OnError.
func (b *Bindings) RegisterComponent(name string, data []byte) error {
	component, err := viewdoc.ParseProjectComponent(name, data)
	if err != nil {
		return err
	}
	if err := checkRegistered(name, component); err != nil {
		return err
	}
	b.mu.Lock()
	b.components[name] = component
	listeners := make([]func(), 0, len(b.listeners))
	for _, listener := range b.listeners {
		listeners = append(listeners, listener)
	}
	b.mu.Unlock()
	for _, listener := range listeners {
		listener()
	}
	return nil
}

// checkRegistered reports the mistakes inside a component. Which other components
// exist depends on the view, so an unknown type waits until one uses it.
func checkRegistered(name string, component *viewdoc.ProjectComponent) error {
	var problems []Diagnostic
	for _, issue := range (viewdoc.ProjectComponents{name: component}).CheckComponent(component) {
		if issue.Property != "type" {
			problems = append(problems, Diagnostic{Node: issue.NodeID, Property: issue.Property, Message: issue.Message})
		}
	}
	if len(problems) > 0 {
		return &ViewError{View: "component " + name, Diagnostics: problems}
	}
	return nil
}

// registered adds the serialised components to those read from files.
func (b *Bindings) registered(components viewdoc.ProjectComponents) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for name, component := range b.components {
		components[name] = component
	}
}

// firstOpen reports whether a view file is opening for the first time. Its state
// lives in these bindings, so a window closed and opened again still has it.
func (b *Bindings) firstOpen(name string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	first := !b.shown[name]
	b.shown[name] = true
	return first
}

// track remembers the window showing a view file, until it closes.
func (b *Bindings) track(name string, window *application.WebviewWindow, done <-chan struct{}) {
	b.mu.Lock()
	b.windows[name] = window
	b.mu.Unlock()
	go func() {
		<-done
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.windows[name] == window {
			delete(b.windows, name)
		}
	}()
}

// tracked is the window showing a view file, or nil.
func (b *Bindings) tracked(name string) *application.WebviewWindow {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.windows[name]
}

// Toast shows a notification in each open view of these bindings that has a toaster
// component, as View.Toast does in one. It is how something with no view of its own,
// such as a data file's rule, tells the person using the application. It may be called
// from any goroutine.
func (b *Bindings) Toast(toast Toast) {
	b.mu.Lock()
	shows := make([]func(Toast), 0, len(b.toasts))
	for _, id := range slices.Sorted(maps.Keys(b.toasts)) {
		shows = append(shows, b.toasts[id])
	}
	b.mu.Unlock()
	for _, show := range shows {
		show(toast)
	}
}

func (b *Bindings) subscribeToasts(show func(Toast)) (cancel func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.toasts == nil {
		b.toasts = map[int]func(Toast){}
	}
	id := b.nextID
	b.nextID++
	b.toasts[id] = show
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.toasts, id)
	}
}

func (b *Bindings) subscribe(listener func()) (cancel func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	id := b.nextID
	b.nextID++
	b.listeners[id] = listener
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.listeners, id)
	}
}

// Bind registers a property that views may bind one-way or two-way.
func Bind[T fluidui.Value](b *Bindings, name string, property *fluidui.Property[T]) {
	register(b, name, property, false)
}

// BindReadOnly registers a property that views may only display.
func BindReadOnly[T fluidui.Value](b *Bindings, name string, property *fluidui.Property[T]) {
	register(b, name, property, true)
}

func register[T fluidui.Value](b *Bindings, name string, property *fluidui.Property[T], readOnly bool) {
	kind, plain := valueType[T]()
	if b.trace.recording() {
		property.Named(name)
	}
	var ref any
	switch kind {
	case boolValue:
		ref = plainRef[T, bool](property)
	case numberValue:
		ref = plainRef[T, float64](property)
	case listValue:
		ref = plainRef[T, []string](property)
	default:
		ref = plainRef[T, string](property)
	}
	b.properties[name] = boundProperty{
		kind:     kind,
		readOnly: readOnly,
		ref:      ref,
		get:      func() any { return reflect.ValueOf(property.Get()).Convert(plain).Interface() },
		set: func(value any) {
			if typed := reflect.ValueOf(value); typed.IsValid() && typed.Type() == plain {
				property.Set(typed.Convert(reflect.TypeFor[T]()).Interface().(T))
			}
		},
		markSecret: property.MarkSecret,
		secret:     property.Secret,
	}
}

// plainRef presents a property as the plain type P, so a defined type such as
// `type Mode string` binds as a string.
func plainRef[T fluidui.Value, P any](property *fluidui.Property[T]) fluidui.Ref[P] {
	if ref, ok := any(property).(fluidui.Ref[P]); ok {
		return ref
	}
	declared, plain := reflect.TypeFor[T](), reflect.TypeFor[P]()
	return fluidui.Mapped[T, P](property,
		func(value T) P { return reflect.ValueOf(value).Convert(plain).Interface().(P) },
		func(value P) T { return reflect.ValueOf(value).Convert(declared).Interface().(T) })
}

// Action registers a named action. Actions run off the UI thread, one at a time and
// in the order they were raised, on the window's queue, so they may perform I/O and
// may Set properties.
func (b *Bindings) Action(name string, action func() error) {
	b.actions[name] = fluidui.Action{Name: name, Run: action}
}

// ActionWith registers an action from fluidui.With, which is given the value on screen
// when it was raised rather than reading it when it runs.
func (b *Bindings) ActionWith(name string, action fluidui.Snapshot) {
	b.actions[name] = fluidui.Action{Name: name, With: action}
}

// wholeFields are the names of a manifest's fields of a struct that hold an int, such
// as notes.current.customer, a reference to a record by its whole-number key. The
// manifest lists such a field by the kind a view binds, a float64, and its struct's
// fields by their Go types, which say int.
func wholeFields(listed manifest) map[string]bool {
	whole := map[string]bool{}
	for _, property := range listed.Properties {
		if strings.HasPrefix(property.Type, "[]") {
			continue
		}
		for _, field := range property.Fields {
			if field.Type == "int" {
				whole[property.Name+"."+field.Name] = true
			}
		}
	}
	return whole
}

// ManifestBindings returns stand-ins for the names in a views.manifest.json, so a
// tool can validate or draw a view without the application's code. String
// properties hold their own name, and actions do nothing.
func ManifestBindings(data []byte) (*Bindings, error) {
	var listed manifest
	if err := json.Unmarshal(data, &listed); err != nil {
		return nil, fmt.Errorf("%s is invalid: %w", ManifestFile, err)
	}
	bindings := NewBindings()
	bindings.standIns = true
	bindings.trace = tracer{} // a tool reading a project is not the running application
	whole := wholeFields(listed)
	for _, property := range listed.Properties {
		switch valueKind(property.Type) {
		case stringValue:
			Bind(bindings, property.Name, fluidui.NewProperty(property.Name))
		case boolValue:
			Bind(bindings, property.Name, fluidui.NewProperty(false))
		case numberValue:
			if whole[property.Name] {
				bindWholeField(bindings, property.Name, fluidui.NewProperty(0))
			} else {
				Bind(bindings, property.Name, fluidui.NewProperty(0.0))
			}
		case listValue:
			Bind(bindings, property.Name, fluidui.NewProperty([]string{property.Name}))
		default:
			if len(property.Fields) == 0 {
				return nil, fmt.Errorf("%s: property %q has unknown type %q", ManifestFile, property.Name, property.Type)
			}
			kind := valueKind(property.Type)
			if strings.HasPrefix(property.Type, "[]") {
				bindRows(bindings, property.Name, fluidui.Ref[[]map[string]string](fluidui.NewProperty(standInRows(property.Fields))), kind, reflect.TypeFor[map[string]string](), nil)
			} else {
				bindStruct(bindings, property.Name, fluidui.NewProperty(map[string]string{}), kind, reflect.TypeFor[map[string]string]())
			}
		}
	}
	for _, slot := range listed.Slots {
		bindings.Slot(slot, func() fluidui.Element { return fluidui.Text(slot).ID("stand-in:" + slot) })
	}
	for _, action := range listed.Actions {
		if argument, typed := listed.ActionArgs[action]; typed {
			actionOf(bindings, action, func(map[string]string) error { return nil }, valueKind(argument))
			continue
		}
		bindings.Action(action, func() error { return nil })
	}
	return bindings, nil
}
