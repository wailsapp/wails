package view

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"io/fs"
	"log"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// loadEvent is a page's event for the view opening.
const loadEvent = "load"

// FeatureNativeViews is the requires entry for files that use bindings or events.
const FeatureNativeViews = "wails.native-views/1"

// ManifestFile is the generated list of names, stored beside the view files.
const ManifestFile = "views.manifest.json"

const maxViewBytes = 32 << 20

// Appearance selects light or dark styling. The visual family is set in the file.
type Appearance int

const (
	// AppearanceSystem follows the operating system.
	AppearanceSystem Appearance = iota
	AppearanceLight
	AppearanceDark
)

// Diagnostic describes one problem in a view file.
type Diagnostic struct {
	Node, Property, Message string
	// Warning marks a view that works, but with less than it asks for. Warnings
	// are reported and never stop a view loading.
	Warning bool
	// pending marks a name the application's Go has and the running build does not.
	// The rebuild that closes the gap is already on its way.
	pending bool
}

func (d Diagnostic) String() string {
	if d.Warning {
		plain := d
		plain.Warning = false
		return "warning: " + plain.String()
	}
	switch {
	case d.Node != "" && d.Property != "":
		return fmt.Sprintf("node %q property %q: %s", d.Node, d.Property, d.Message)
	case d.Node != "":
		return fmt.Sprintf("node %q: %s", d.Node, d.Message)
	case d.Property != "":
		return fmt.Sprintf("property %q: %s", d.Property, d.Message)
	}
	return d.Message
}

// ViewError lists every problem found in a view file.
type ViewError struct {
	View        string
	Diagnostics []Diagnostic
}

// awaitsRebuild reports whether all that is wrong is what a rebuild will put right.
func (e *ViewError) awaitsRebuild() bool {
	for _, diagnostic := range e.Diagnostics {
		if !diagnostic.pending {
			return false
		}
	}
	return len(e.Diagnostics) > 0
}

func (e *ViewError) Error() string {
	lines := make([]string, len(e.Diagnostics))
	for i, diagnostic := range e.Diagnostics {
		lines[i] = diagnostic.String()
	}
	return e.View + ": " + strings.Join(lines, "; ")
}

type target struct {
	kind   valueKind
	twoWay bool
}

func forTypes(types ...string) map[string]bool {
	set := make(map[string]bool, len(types))
	for _, name := range types {
		set[name] = true
	}
	return set
}

// interactive lists the components that take input.
var interactive = forTypes(viewdoc.InteractiveTypes()...)

// bindingTarget finds what a property means on a component. A name can mean
// different things on different components, so the entries are tried in order.
func bindingTarget(property, nodeType string) (target, bool) {
	for _, candidate := range viewdoc.BindingTargets() {
		if candidate.Name == property && (candidate.Types == nil || slices.Contains(candidate.Types, nodeType)) {
			return target{kind: valueKind(candidate.Kind), twoWay: candidate.TwoWay}, true
		}
	}
	if candidate, ok := viewdoc.AppearanceTarget(property, nodeType); ok {
		return target{kind: valueKind(candidate.Kind), twoWay: candidate.TwoWay}, true
	}
	return target{}, false
}

// raisesEvent reports whether a component can raise an event.
func raisesEvent(event, nodeType string) bool {
	for _, candidate := range viewdoc.EventTargets() {
		if candidate.Name == event {
			return slices.Contains(candidate.Types, nodeType)
		}
	}
	return false
}

type bindingSpec struct {
	Source string `json:"source"`
	Mode   string `json:"mode"`
}

type wiredBinding struct {
	node     *viewdoc.Node
	target   string
	twoWay   bool
	property boundProperty
	// source is the name the node binds, as notes.current.title.
	source string
}

type wiredEvent struct {
	node       *viewdoc.Node
	name       string
	action     fluidui.Action
	actionName string
	emits      []ComponentEvent
	opens      string // the view an open: action shows
	// renew starts a new record after a form saves one, for a form on a data-source:
	// see dataFormRenew.
	renew *fluidui.Action
	// savesData is a form's submit to a data-source's save, which closes the dialog
	// the form is in once it works: see formDialog.
	savesData bool
}

// windowActions are what a view's controls ask of the window showing them.
type windowActions interface {
	Close()
	Minimise()
	ToggleMaximise()
	OpenURL(url string)
	SetTitle(title string)
	SetSize(width, height int)
}

// View is a validated view, ready to be shown in one window.
type View struct {
	name     string
	window   *viewdoc.Window
	family   skins.Family
	bindings []wiredBinding
	events   []wiredEvent
	warnings []Diagnostic
	onError  func(error)
	// tables are the view's tables bound to a source's rows, which an export of the
	// source writes what one shows of: see csv.go.
	tables   map[string]shownTable
	tablesMu sync.Mutex

	// embedded is the widget holding the view inside a tree built in Go. See Element.
	// unhook lets go of the handlers it added to that UI, which outlives it.
	embedded string
	unhook   func()
	// rowEvents are what the nodes of row templates do, by node, and rowClicks what a
	// list does with the row someone chooses.
	rowEvents map[string]rowEvent
	rowClicks map[string]rowEvent
	// twinsSaid remembers what warnOfTwins has already said, and said what
	// reportOnce has.
	twinsSaid map[string]bool
	said      map[string]bool

	resolveImage func(string) (*fluidui.Bitmap, error)
	// fileMode is the appearance the file asks for. An application can then change
	// the appearance, and a reload keeps that unless the file itself changed.
	fileMode Appearance
	// source is where the view reloads from.
	source viewSource
	// trace records what the view does in a development run; see trace_dev.go.
	trace viewTrace
	// live is set while the view follows files on disk during development.
	live *liveSource
	// images is the live folder's imageFingerprint as this view last read it.
	images string
	// pending is a finished reload waiting for the render thread.
	pending     atomic.Pointer[reload]
	reloads     atomic.Int64 // how many have been dealt with
	unsubscribe func()
	onComponent atomic.Pointer[func(ComponentEvent)]
	// onAppearance hears a control in the view change the appearance.
	onAppearance atomic.Pointer[func(dark bool)]
	// onChoice hears a control in the view choose system, light or dark.
	onChoice atomic.Pointer[func(Appearance)]
	// chosenFamily is the family set by SetFamily, which outlasts a reload.
	chosenFamily atomic.Pointer[skins.Family]
	// themeSettings are the file's own primary colour and radius, which apply over
	// whichever family is showing.
	themeSettings viewdoc.ThemeSettings
	publish       func(ComponentEvent)

	mu sync.Mutex
	// building is set while populate builds the view, which it does with mu held. A
	// value that fails as it is first shown is told of on the thread building it, and
	// actionFailed must not wait there for mu.
	building   atomic.Bool
	appearance Appearance
	native     *window.View
	scope      *reactive.Scope
	rootID     string
	// rootPadding is what the root asked for, before centreIn added to it.
	rootPadding *fluidui.Edges
	handlers    map[string]func(fluidui.Event)

	render       viewdoc.RenderOptions
	forms        *fluidui.Forms
	colors       map[string]*fluidui.ColorPicker
	host         windowActions
	openWindow   func(name string) error
	fitsContent  bool // the window took its size from this view
	systemInfo   map[string]string
	themeToggles []string
	clock        bool
	lastSecond   int64
	eventLogs    []*viewdoc.Node
	toaster      *fluidui.Toaster
	logLines     map[string][]string
	width        int
	height       int
	// conditions keeps the components' visibleWhen and enabledWhen in step
	// (conditions.go), and conditionsFlush is whether the UI's flush runs it.
	conditions      *viewdoc.ConditionRuntime
	conditionsFlush bool
	// remembered are the components that keep their value between launches, and
	// rememberStore where (remembered.go). rememberSeen is what each held last.
	remembered    []*viewdoc.Node
	rememberStore *rememberedStore
	rememberSeen  map[string]any
	rememberFlush bool
}

// LoadView reads and validates a view from fsys. Every name is resolved here, so
// a bad reference is reported before any window exists. The first window in the
// file is used.
func LoadView(fsys fs.FS, name string, bindings *Bindings) (*View, error) {
	if bindings == nil {
		bindings = NewBindings()
	}
	directory := liveDirectory()
	if directory == "" {
		return parseView(fsys, name, bindings, false)
	}
	// Taken first, so a save made while the view loads is still noticed.
	loaded := fingerprint(directory)
	view, err := parseView(os.DirFS(directory), name, bindings, false)
	if err != nil {
		return nil, err
	}
	view.live = &liveSource{directory: directory, loaded: loaded}
	return view, nil
}

// parseView reads a view. rebuilding means the application is running and its Go
// may be behind the files, which a live reload expects: see View.readNode.
func parseView(fsys fs.FS, name string, bindings *Bindings, rebuilding bool) (*View, error) {
	if bindings.data != nil {
		bindings.loading.Lock()
		defer bindings.loading.Unlock()
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	if len(data) > maxViewBytes {
		return nil, fmt.Errorf("%s exceeds %d bytes", name, maxViewBytes)
	}
	fail := func(diagnostics ...Diagnostic) error { return &ViewError{View: name, Diagnostics: diagnostics} }
	var project viewdoc.Project
	if err := json.Unmarshal(data, &project); err != nil {
		return nil, fail(Diagnostic{Message: "invalid JSON at " + hints.JSON(data, err)})
	}
	if err := viewdoc.CheckProject(&project); err != nil {
		return nil, fail(Diagnostic{Message: err.Error()})
	}
	if len(project.Windows) == 0 || project.Windows[0].Root == nil {
		return nil, fail(Diagnostic{Message: "the file has no window"})
	}
	folder := path.Dir(name)
	components, err := viewdoc.LoadProjectComponents(fsys, folder)
	if err != nil {
		return nil, fail(Diagnostic{Message: err.Error()})
	}
	bindings.registered(components)
	win := *project.Windows[0]
	var misused []viewdoc.Issue
	if win.Root, misused, err = components.ExpandAll(win.Root); err != nil {
		return nil, fail(Diagnostic{Message: err.Error()})
	}
	family, _ := skins.Lookup(skins.Borealis)
	view := &View{name: name, source: viewSource{fsys, name, bindings}, trace: newViewTrace(bindings, name), window: &win, family: family, handlers: map[string]func(fluidui.Event){}, rowEvents: map[string]rowEvent{}, rowClicks: map[string]rowEvent{},
		colors: map[string]*fluidui.ColorPicker{}, logLines: map[string][]string{}, resolveImage: viewdoc.NewFSAssetResolver(fsys, path.Dir(name))}
	var diagnostics []Diagnostic
	diagnostics = append(diagnostics, bindings.prepareData(fsys, folder, readDataSources(view.window.Root), rebuilding)...)
	diagnostics = append(diagnostics, view.readRequirements(project.Extra)...)
	diagnostics = append(diagnostics, view.readTheme(fsys, folder, project.Extra)...)
	diagnostics = append(diagnostics, fromIssues(viewdoc.ValidateProject(&project))...)
	listed, problems := readManifest(fsys, name)
	diagnostics = append(diagnostics, problems...)
	var ahead *manifest
	if rebuilding {
		ahead = listed
	} else {
		diagnostics = append(diagnostics, checkManifest(listed, bindings)...)
	}
	diagnostics = append(diagnostics, fromIssues(misused)...)
	inTemplate := inRowTemplate(view.window.Root)
	view.window.Root.Walk(func(node *viewdoc.Node) bool {
		if inTemplate[node.ID] {
			view.readRowEvents(node, bindings, func(property, format string, args ...any) {
				diagnostics = append(diagnostics, Diagnostic{Node: node.ID, Property: property, Message: fmt.Sprintf(format, args...)})
			})
		} else {
			diagnostics = append(diagnostics, view.readNode(node, bindings, ahead)...)
		}
		if inTemplate[node.ID] {
			diagnostics = append(diagnostics, fromIssues(viewdoc.ValidateRowNode(node))...)
		} else {
			diagnostics = append(diagnostics, fromIssues(viewdoc.ValidateNode(node))...)
		}
		return true
	})
	view.trace.loaded(view, fsys, name)
	found, buildErr := view.tryBuild()
	diagnostics = mergeDiagnostics(diagnostics, fromIssues(found))
	if buildErr != nil && !hasErrors(diagnostics) {
		diagnostics = append(diagnostics, Diagnostic{Message: buildErr.Error()})
	}
	if hasErrors(diagnostics) {
		return nil, fail(errorsFirst(diagnostics)...)
	}
	view.warnings = diagnostics
	return view, nil
}

// Warnings lists what the loaded view asks for and does not get. See
// Diagnostic.Warning.
func (v *View) Warnings() []Diagnostic { return slices.Clone(v.warnings) }

func fromIssues(issues []viewdoc.Issue) []Diagnostic {
	diagnostics := make([]Diagnostic, len(issues))
	for i, issue := range issues {
		diagnostics[i] = Diagnostic{Node: issue.NodeID, Property: issue.Property, Message: issue.Message, Warning: issue.Note}
	}
	return diagnostics
}

// mergeDiagnostics adds what the compiler found. Validation words a shared
// finding better, so the first report of a node's property stands.
func mergeDiagnostics(diagnostics, compiled []Diagnostic) []Diagnostic {
	type place struct{ node, property string }
	seen := map[place]bool{}
	for _, diagnostic := range diagnostics {
		seen[place{diagnostic.Node, diagnostic.Property}] = true
	}
	for _, diagnostic := range compiled {
		if key := (place{diagnostic.Node, diagnostic.Property}); !seen[key] || diagnostic.Property == "" {
			seen[key] = true
			diagnostics = append(diagnostics, diagnostic)
		}
	}
	return diagnostics
}

func hasErrors(diagnostics []Diagnostic) bool {
	return slices.ContainsFunc(diagnostics, func(d Diagnostic) bool { return !d.Warning })
}

func errorsFirst(diagnostics []Diagnostic) []Diagnostic {
	sorted := slices.Clone(diagnostics)
	slices.SortStableFunc(sorted, func(a, b Diagnostic) int {
		switch {
		case a.Warning == b.Warning:
			return 0
		case b.Warning:
			return -1
		}
		return 1
	})
	return sorted
}

// tryBuild compiles the view into a throwaway UI, so what would stop the window
// opening, such as a repeated option, is reported while loading along with
// everything the compiler noticed.
func (v *View) tryBuild() ([]viewdoc.Issue, error) {
	view := fluidui.NewUI()
	view.SetSkin(v.skin())
	theme := v.themeFor(v.appearance)
	widgets, issues, err := viewdoc.BuildWidgetsWithOptions(v.window, "", viewdoc.RenderOptions{Theme: &theme, UI: view, ResolveImage: v.resolveImage})
	if err != nil {
		return issues, err
	}
	return issues, view.AddWidgets(widgets...)
}

func (v *View) readRequirements(extra map[string]json.RawMessage) []Diagnostic {
	raw, ok := extra["requires"]
	if !ok {
		return nil
	}
	var required []string
	if err := json.Unmarshal(raw, &required); err != nil {
		return []Diagnostic{{Property: "requires", Message: "must be a list of feature names"}}
	}
	var diagnostics []Diagnostic
	for _, feature := range required {
		if feature != FeatureNativeViews {
			diagnostics = append(diagnostics, Diagnostic{Property: "requires", Message: fmt.Sprintf("unsupported feature %q", feature)})
		}
	}
	return diagnostics
}

func (v *View) readTheme(fsys fs.FS, folder string, extra map[string]json.RawMessage) []Diagnostic {
	raw, ok := extra["theme"]
	if !ok {
		return nil
	}
	var theme viewdoc.ThemeSettings
	if err := json.Unmarshal(raw, &theme); err != nil {
		return []Diagnostic{{Property: "theme", Message: "must be an object with family, mode, primary and radius"}}
	}
	v.themeSettings = theme
	var diagnostics []Diagnostic
	if theme.Family != "" {
		family, err := skins.Resolve(fsys, folder, theme.Family)
		if err != nil {
			diagnostics = append(diagnostics, Diagnostic{Property: "theme.family", Message: err.Error()})
		} else {
			v.family = family
		}
	}
	if styled, err := theme.Styled(v.family); err != nil {
		diagnostics = append(diagnostics, Diagnostic{Property: "theme", Message: err.Error()})
	} else {
		v.family = styled
	}
	switch theme.Mode {
	case "", "system":
		v.appearance = AppearanceSystem
	case "light":
		v.appearance = AppearanceLight
	case "dark":
		v.appearance = AppearanceDark
	default:
		diagnostics = append(diagnostics, Diagnostic{Property: "theme.mode", Message: fmt.Sprintf("unknown mode %q; use system, light or dark", theme.Mode)})
	}
	v.fileMode = v.appearance
	return diagnostics
}

// readNode resolves a node's bindings and events. ahead is the manifest during a
// live reload, where it may list names the running binary does not have yet. A
// node that uses one cannot be wired, so it is still refused, but for what that
// really is. A node that does not use one is unaffected.
func (v *View) readNode(node *viewdoc.Node, bindings *Bindings, ahead *manifest) []Diagnostic {
	var diagnostics []Diagnostic
	problem := func(property, format string, args ...any) {
		diagnostics = append(diagnostics, Diagnostic{Node: node.ID, Property: property, Message: fmt.Sprintf(format, args...)})
	}
	awaiting := func(property, format string, args ...any) {
		problem(property, format, args...)
		diagnostics[len(diagnostics)-1].pending = true
	}
	if node.Type == "go-element" {
		// One just added from the Library has no slot yet, and shows nothing.
		name, _ := viewdoc.NodeProps(node).Slot()
		if name != "" && bindings.slots[name] == nil {
			problem("slot", "unknown slot %q%s", name, hints.DidYouMean(name, sortedKeys(bindings.slots)))
		}
	}
	if !viewdoc.RuntimeSupported(node.Type) {
		reason := viewdoc.RuntimeProblem(node.Type)
		if reason == "" {
			problem("type", "unknown component %q%s", node.Type, viewdoc.ComponentTypeHint(node.Type))
		} else {
			problem("", "component %q is not supported at runtime: %s", node.Type, reason)
		}
	}
	if raw, ok := node.Extra["bindings"]; ok {
		var specs map[string]bindingSpec
		if err := json.Unmarshal(raw, &specs); err != nil {
			problem("bindings", "must map properties to a source and mode")
			return diagnostics
		}
		for _, property := range sortedKeys(specs) {
			spec := specs[property]
			binding, ok := bindingTarget(property, node.Type)
			if !ok {
				problem(property, "a %s cannot bind this property%s", node.Type, offered(property, bindingNames(node.Type)))
				continue
			}
			source, ok := bindings.properties[spec.Source]
			if ok && binding.kind == stringValue && source.kind == numberValue && (numberEntry[node.Type] || numberChoice[node.Type] && source.whole) {
				source = numberAsText(source)
			}
			listed, pending := ahead.property(spec.Source)
			switch {
			case !ok && pending:
				awaiting(property, notBuiltYet, spec.Source)
				continue
			case !ok:
				problem(property, "unknown property %q%s", spec.Source, hints.DidYouMean(spec.Source, sortedKeys(bindings.properties)))
				continue
			case !viewdoc.KindFits(string(binding.kind), string(source.kind)) && pending && listed.Type != string(source.kind):
				awaiting(property, "%q is a %s in your Go code, but the running application still has a %s; it changes once your Go code compiles", spec.Source, listed.Type, source.kind)
				continue
			case !viewdoc.KindFits(string(binding.kind), string(source.kind)):
				problem(property, "%q is a %s, but this property needs a %s", spec.Source, source.kind, binding.kind)
				continue
			}
			twoWay := false
			switch spec.Mode {
			case "oneWay":
			case "twoWay":
				twoWay = true
				if !binding.twoWay {
					problem(property, "this property can only bind one-way")
					continue
				}
				if source.readOnly {
					problem(property, "%q is read-only and cannot bind two-way", spec.Source)
					continue
				}
			default:
				problem(property, "mode must be oneWay or twoWay, not %q", spec.Mode)
				continue
			}
			v.bindings = append(v.bindings, wiredBinding{node: node, target: property, twoWay: twoWay, property: source, source: spec.Source})
		}
		diagnostics = append(diagnostics, v.readList(node, specs, bindings)...)
	}
	if raw, ok := node.Extra["events"]; ok {
		var events map[string]string
		if err := json.Unmarshal(raw, &events); err != nil {
			problem("events", "must map events to action names")
			return diagnostics
		}
		for _, event := range sortedKeys(events) {
			if !raisesEvent(event, node.Type) {
				problem(event, "a %s has no such event%s", node.Type, offered(event, eventNames(node.Type)))
				continue
			}
			if target, opens := viewdoc.OpenedView(events[event]); opens {
				if err := v.checkViewExists(target); err != nil {
					problem(event, "%v", err)
					continue
				}
				v.events = append(v.events, wiredEvent{node: node, name: event, actionName: events[event], opens: target})
				continue
			}
			if typed, ok := bindings.typed[events[event]]; ok {
				if action, ok := v.typedEvent(node, event, events[event], typed, bindings, problem); ok {
					v.events = append(v.events, wiredEvent{node: node, name: event, action: action, actionName: events[event]})
				}
				continue
			}
			action, ok := bindings.actions[events[event]]
			switch {
			case !ok && ahead.hasAction(events[event]):
				awaiting(event, notBuiltYet, events[event])
				continue
			case !ok:
				problem(event, "unknown action %q%s", events[event], hints.DidYouMean(events[event], sortedKeys(bindings.actions)))
				continue
			}
			wired := wiredEvent{node: node, name: event, action: v.renewing(events[event], v.exporting(events[event], action, bindings), bindings), actionName: events[event]}
			if event == "submit" {
				wired.renew = dataFormRenew(bindings, events[event])
				wired.savesData = dataFormSaves(bindings, events[event])
			}
			v.events = append(v.events, wired)
		}
	}
	if raw, ok := node.Extra[viewdoc.EmitsKey]; ok {
		var emits map[string][]ComponentEvent
		if err := json.Unmarshal(raw, &emits); err != nil {
			problem("events", "cannot read the component's events")
			return diagnostics
		}
		for _, event := range sortedKeys(emits) {
			if !raisesEvent(event, node.Type) {
				problem(event, "a %s has no such event", node.Type)
				continue
			}
			v.events = append(v.events, wiredEvent{node: node, name: event, emits: emits[event]})
		}
	}
	return diagnostics
}

// readTextList warns of what the file itself shows: rows of text that say the same
// thing, in a list a person can choose from, cannot be told apart. The sample rows are
// usually what the rows will look like.
func (v *View) readTextList(node *viewdoc.Node, specs map[string]bindingSpec) []Diagnostic {
	props := viewdoc.NodeProps(node)
	_, chosen := specs["value"]
	if selectable, _ := props["selectable"].(bool); !selectable && !chosen {
		return nil
	}
	if twin := viewdoc.TwinRow(viewdoc.RenderList(props["items"])); twin != "" {
		return []Diagnostic{{Node: node.ID, Property: "items", Warning: true, Message: viewdoc.TwinRowMessage(twin)}}
	}
	return nil
}

// warnOfTwins says so once, in a development run, when an application gives a list
// that can be chosen from two rows that say the same thing. Nothing can be done about
// it here, as the text is all there is, and it is the application that has to know.
func (v *View) warnOfTwins(node *viewdoc.Node, items []string) {
	if !liveViewsAllowed || node.Type != "list" {
		return
	}
	selectable, _ := viewdoc.NodeProps(node)["selectable"].(bool)
	if !selectable {
		return
	}
	twin := viewdoc.TwinRow(items)
	key := node.ID + "\x00" + twin
	if twin == "" || v.twinsSaid[key] {
		return
	}
	if v.twinsSaid == nil {
		v.twinsSaid = map[string]bool{}
	}
	v.twinsSaid[key] = true
	log.Printf("view %s, list %q: %s", v.name, node.ID, viewdoc.TwinRowMessage(twin))
}

// readList checks a list's rows, and that its row template asks for fields it has.
func (v *View) readList(node *viewdoc.Node, specs map[string]bindingSpec, bindings *Bindings) []Diagnostic {
	rows, bound := specs["rows"]
	_, selected := specs["selected"]
	var diagnostics []Diagnostic
	problem := func(property, message string) {
		diagnostics = append(diagnostics, Diagnostic{Node: node.ID, Property: property, Message: message})
	}
	key, _ := viewdoc.NodeProps(node)["rowKey"].(string)
	switch {
	case !bound && selected:
		problem("selected", "only a list bound to rows has a selected row")
		return diagnostics
	case !bound:
		return v.readTextList(node, specs)
	case node.Type == "table" && selected && key == "":
		problem("selected", "needs a row key: name the field that identifies a row in rowKey")
		return diagnostics
	case node.Type == "table":
		return v.readTable(node, rows, bindings)
	case viewdoc.ShowsRows(node):
		return v.readShownRows(node, rows, bindings) // rows_shown.go
	case len(node.Children) == 0:
		problem("rows", "a list of rows needs a row: put one component inside it")
		return diagnostics
	case selected && key == "":
		problem("selected", "needs a row key: name the field that identifies a row in rowKey")
	}
	for _, issue := range viewdoc.SampleRowIssues(node) {
		diagnostics = append(diagnostics, Diagnostic{Node: issue.NodeID, Property: issue.Property, Message: issue.Message, Warning: true})
	}
	source, ok := bindings.properties[rows.Source]
	if !ok || source.rows == nil {
		return diagnostics
	}
	for _, name := range viewdoc.RowNames(node.Children[0]) {
		if !source.rows.has(name) {
			problem("rows", fmt.Sprintf("a row of %q has no field %q", rows.Source, name))
		}
	}
	return diagnostics
}

// readTable checks that a table bound to rows has a field for each of its columns.
func (v *View) readTable(node *viewdoc.Node, rows bindingSpec, bindings *Bindings) []Diagnostic {
	var diagnostics []Diagnostic
	source, ok := bindings.properties[rows.Source]
	if !ok || source.rows == nil {
		return nil
	}
	for i, name := range viewdoc.TableFields(node) {
		if !source.rows.has(name) {
			heading := viewdoc.RenderList(viewdoc.NodeProps(node)["columns"])[i]
			diagnostics = append(diagnostics, Diagnostic{Node: node.ID, Property: "columns",
				Message: fmt.Sprintf("column %q shows the field %q, and a row of %q has no such field", heading, name, rows.Source)})
		}
	}
	return diagnostics
}

// typedEvent makes the action of a node that names an action taking a value. A list
// of rows gives it the row, and any other node says where the value comes from.
func (v *View) typedEvent(node *viewdoc.Node, event, name string, typed typedAction, bindings *Bindings, problem func(string, string, ...any)) (fluidui.Action, bool) {
	var with map[string]string
	if raw, ok := node.Extra["with"]; ok {
		if err := json.Unmarshal(raw, &with); err != nil {
			problem("with", "must map events to property names")
			return fluidui.Action{}, false
		}
	}
	source, named := with[event]
	if !named {
		if node.Type == "list" {
			v.rowClicks[node.ID] = rowEvent{typed: &typed}
			return fluidui.Action{}, false
		}
		problem(event, "action %q takes a %s: use it in a row of a list, or add \"with\": {%q: \"the.property\"}", name, typed.kind, event)
		return fluidui.Action{}, false
	}
	property, ok := bindings.properties[source]
	if !ok {
		problem(event, "unknown property %q%s", source, hints.DidYouMean(source, sortedKeys(bindings.properties)))
		return fluidui.Action{}, false
	}
	snapshot, ok := typed.with(property.ref)
	if !ok {
		problem(event, "action %q takes a %s, and %q is a %s", name, typed.kind, source, property.kind)
		return fluidui.Action{}, false
	}
	return fluidui.Action{Name: name, With: snapshot}, true
}

// viewFile is the file that holds a view beside this one.
func (v *View) viewFile(name string) string {
	return path.Join(path.Dir(v.name), name+viewdoc.ViewFileSuffix)
}

// checkViewExists makes a misspelt open: action a mistake when the view loads,
// rather than when someone presses the button.
func (v *View) checkViewExists(name string) error {
	if _, err := fs.Stat(v.source.files, v.viewFile(name)); err != nil {
		return fmt.Errorf("there is no view called %q; open: names a file beside this one, such as %s", name, v.viewFile(name))
	}
	return nil
}

// OpenView shows the view in name.view.json, beside this one, in a window of its
// own. It needs no change to main.go: a view's state is registered with the rest.
// A view already showing comes to the front instead. It may be called from any
// goroutine once this view is in a window.
func (v *View) OpenView(name string) error {
	v.mu.Lock()
	open := v.openWindow
	v.mu.Unlock()
	if open == nil {
		return fmt.Errorf("view %s is not in a window, so it cannot open %s", v.name, name)
	}
	return open(name)
}

// offered ends a message: the nearest of the valid names, or all of them.
func offered(name string, valid []string) string {
	if hint := hints.DidYouMean(name, valid); hint != "" {
		return hint
	}
	if len(valid) == 0 {
		return ""
	}
	return "; use " + strings.Join(valid, ", ")
}

func bindingNames(nodeType string) []string {
	var names []string
	for _, candidate := range viewdoc.BindingTargetsFor(nodeType) {
		names = append(names, candidate.Name)
	}
	return names
}

func eventNames(nodeType string) []string {
	var names []string
	for _, candidate := range viewdoc.EventTargetsFor(nodeType) {
		names = append(names, candidate.Name)
	}
	return names
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

type manifestField struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type manifestProperty struct {
	Name   string          `json:"name"`
	Type   string          `json:"type"`
	Fields []manifestField `json:"fields"`
}

type manifest struct {
	Version    int                `json:"version"`
	Properties []manifestProperty `json:"properties"`
	Actions    []string           `json:"actions"`
	ActionArgs map[string]string  `json:"actionArgs"`
	Slots      []string           `json:"slots"`
}

// notBuiltYet is the problem with a name the manifest has and the running
// application does not.
const notBuiltYet = "%q is new and the running application does not have it yet; it appears once your Go code compiles"

// property finds a name in the manifest. A nil manifest lists nothing.
func (m *manifest) property(name string) (manifestProperty, bool) {
	if m == nil {
		return manifestProperty{}, false
	}
	index := slices.IndexFunc(m.Properties, func(property manifestProperty) bool { return property.Name == name })
	if index < 0 {
		return manifestProperty{}, false
	}
	return m.Properties[index], true
}

func (m *manifest) hasAction(name string) bool { return m != nil && slices.Contains(m.Actions, name) }

// has reports whether the bindings have an action, of either form.
func (b *Bindings) has(action string) bool {
	_, plain := b.actions[action]
	_, typed := b.typed[action]
	return plain || typed
}

// readManifest loads the manifest beside a view. A project without one returns nil.
func readManifest(fsys fs.FS, name string) (*manifest, []Diagnostic) {
	data, err := fs.ReadFile(fsys, path.Join(path.Dir(name), ManifestFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []Diagnostic{{Message: err.Error()}}
	}
	var listed manifest
	if err := json.Unmarshal(data, &listed); err != nil {
		return nil, []Diagnostic{{Message: ManifestFile + " is invalid at " + hints.JSON(data, err)}}
	}
	return &listed, nil
}

// checkManifest reports registrations that have fallen behind the generated
// manifest when an application starts. A binary built from the current source has
// everything it lists, so that means the Go source changed without wails3 edit
// sync. A live reload does not call this: there, a manifest ahead of the running
// binary only means the Go has not been rebuilt yet.
func checkManifest(listed *manifest, bindings *Bindings) []Diagnostic {
	if listed == nil {
		return nil
	}
	var diagnostics []Diagnostic
	for _, property := range listed.Properties {
		bound, ok := bindings.properties[property.Name]
		if !ok || string(bound.kind) != property.Type {
			diagnostics = append(diagnostics, Diagnostic{Property: property.Name, Message: "is out of date with the application; run wails3 edit sync"})
		}
	}
	for _, action := range listed.Actions {
		if !bindings.has(action) {
			diagnostics = append(diagnostics, Diagnostic{Property: action, Message: "is out of date with the application; run wails3 edit sync"})
		}
	}
	return diagnostics
}

func (v *View) themes() (light, dark fluidui.Theme) { return v.family.Light, v.family.Dark }

func (v *View) skin() fluidui.Skin { return v.family.Skin }

func (v *View) themeFor(appearance Appearance) fluidui.Theme {
	light, dark := v.themes()
	if appearance == AppearanceDark {
		return dark
	}
	return light
}

// SetAppearance switches between light, dark and following the system while keeping
// control state. It may be called from any goroutine. Choosing AppearanceSystem after
// the window opens shows what the system is now, and follows it from then on.
func (v *View) SetAppearance(appearance Appearance) {
	v.mu.Lock()
	v.appearance = appearance
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope == nil {
		return
	}
	if appearance == AppearanceSystem {
		scope.Post(v.followSystem)
	} else {
		scope.Post(func() { v.applyTheme(v.themeFor(appearance)) })
	}
	v.wake(native)
}

// Post runs fn on the UI thread, where an Element from a go-element may be changed,
// and wakes the window to show it. It may be called from any goroutine, and reports
// whether fn will run, which it will not before the view opens or after it closes.
func (v *View) Post(fn func()) bool {
	v.mu.Lock()
	native := v.native
	v.mu.Unlock()
	return native != nil && native.UI.Post(fn)
}

// followSystem hands the theme back to the desktop, on the UI thread.
func (v *View) followSystem() {
	if preferences := v.native.Host(uihost.Key{}).Preferences; preferences != nil {
		light, dark := v.themes()
		preferences.FollowColorScheme(light, dark)
	}
}

func (v *View) applyTheme(theme fluidui.Theme) {
	v.native.Theme = theme
}

// recolorRoot restores what the compiler resolves ahead of time: the root's two
// colours. Everything else follows the view's theme at paint time, the colours nodes
// set for themselves included, from the file, a row or a binding. What is compiled
// from now on, a row or a bound value, is compiled with the theme being shown.
func (v *View) recolorRoot(theme fluidui.Theme) {
	if v.render.Theme != nil {
		*v.render.Theme = theme
	}
	root, ok := v.native.UI.Lookup(v.rootID)
	if !ok || root.Surface == nil {
		return
	}
	if v.window.Root.Style["background"] == "" && v.window.Root.Style["background-color"] == "" {
		root.Surface.Fill.Color = theme.Background
	}
	if v.window.Root.Style["border"] == "" {
		root.Surface.Border.Color = theme.Border
	}
}

// mount builds the live view. The caller owns running it on the render thread.
func (v *View) mount() (*window.View, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.native != nil {
		return nil, fmt.Errorf("view %s is already showing in a window", v.name)
	}
	theme := v.themeFor(v.appearance)
	view := fluidui.NewUI()
	scope := reactive.New()
	native := &window.View{UI: view, Theme: theme, OnThemeFrame: v.recolorRoot}
	v.native, v.scope = native, scope
	view.OnEvent = func(event fluidui.Event) {
		// Parts of a node are named after it, and its controls can be several.
		owner, _, _ := strings.Cut(event.ID, "::")
		v.deliver(owner, event)
	}
	view.OnActionError = v.actionFailed
	view.NameEvents(v.name, func(event fluidui.Event) (fluidui.EventName, bool) { return v.trace.describe(v, event) })
	if err := v.populate(theme); err != nil {
		v.native, v.scope = nil, nil
		return nil, err
	}
	native.Update = func() bool {
		changed := v.scope.Flush() > 0
		if view.Flush() {
			changed = true
		}
		if v.applyReload() {
			changed = true
		}
		v.syncThemeToggles()
		return v.clockTicked() || changed
	}
	native.NextUpdate = v.nextUpdate
	native.Close = v.dispose
	native.Layout = func(width, height int) error {
		root, ok := view.Lookup(v.rootID)
		if !ok {
			return fmt.Errorf("view root %q is missing", v.rootID)
		}
		v.width, v.height = width, height
		root.Flex.Width, root.Flex.Height = fluidui.Px(float64(width)), fluidui.Px(float64(height))
		v.centreIn(view, root, width)
		return nil
	}
	native.Host(uihost.Key{}).AroundContentSize = func(measure func()) {
		root, ok := view.Lookup(v.rootID)
		if !ok {
			measure()
			return
		}
		// The window is about to fit the content, so the page has no spare room to
		// centre in, and the root's size for now is only the view file's.
		v.fitsContent = true
		width, height := root.Flex.Width, root.Flex.Height
		root.Flex.Width, root.Flex.Height = fluidui.Length{}, fluidui.Length{}
		defer func() { root.Flex.Width, root.Flex.Height = width, height }()
		measure()
	}
	// A view opened light or dark has the binding too, without the colour scheme, so that
	// choosing System later can follow the desktop from then on.
	fields := fluidui.PreferenceHighContrast | fluidui.PreferenceReducedMotion
	if v.appearance == AppearanceSystem {
		fields |= fluidui.PreferenceColorScheme
	} else {
		fields |= fluidui.PreferenceTextScale | fluidui.PreferenceLocale | fluidui.PreferenceWeekStart | fluidui.PreferenceHourCycle // as a window has without one
	}
	light, dark := v.themes()
	native.Host(uihost.Key{}).Preferences = &stage.PreferenceBinding{Light: light, Dark: dark, Fields: fields, Wake: native.Invalidate}
	v.startWatching()
	unsubscribe := v.source.bindings.subscribe(v.componentRegistered)
	unsubscribeToasts := v.source.bindings.subscribeToasts(v.toastIfShown)
	v.unsubscribe = func() { unsubscribe(); unsubscribeToasts() }
	// Here and not in populate, which a live reload runs again.
	if v.source.bindings.firstOpen(v.name) {
		for _, event := range v.events {
			if event.name == loadEvent {
				v.fire(event)
			}
		}
	}
	return native, nil
}

// centreIn keeps a design in the middle of a window much wider than it was drawn for,
// such as full screen, and not against the left edge. A design with something in it
// that grows has said what it wants that room for, and is left to it.
func (v *View) centreIn(view *fluidui.UI, root *fluidui.Widget, width int) {
	if v.rootPadding == nil {
		padding := root.Flex.Padding
		v.rootPadding = &padding
	}
	padding := *v.rootPadding
	spare := float64(width - v.window.Width)
	if v.window.Width > 0 && spare > 0 && !v.fitsContent && !v.fillsWindow(view) {
		padding.Left += spare / 2
		padding.Right += spare / 2
	}
	root.Flex.Padding = padding
}

func (v *View) fillsWindow(view *fluidui.UI) bool {
	for _, node := range v.window.Root.Children {
		if w, ok := view.Lookup(viewdoc.WidgetID(node.ID)); ok && w.Flex != nil && (w.Flex.Grow > 0 || w.Flex.Width.Unit == fluidui.PercentLength) {
			return true
		}
	}
	return false
}

// populate builds the view's widgets into the live UI and connects them.
func (v *View) populate(theme fluidui.Theme) error {
	v.building.Store(true)
	defer v.building.Store(false)
	view := v.native.UI
	if v.embedded == "" {
		view.SetSkin(v.skin())
	}
	v.forms = fluidui.NewForms(view)
	v.forms.Submit = v.submitForm
	if v.embedded == "" {
		// A picture that changes loads off the UI thread, by the rules a picture in the
		// file loads by: a file beside the view, or data, and nothing downloaded. An
		// embedded view leaves the loader to the application around it.
		view.SetImageLoader(v.resolveImage)
	}
	v.render = viewdoc.RenderOptions{
		Theme: &theme, UI: view, ResolveImage: v.resolveImage, SystemInfo: v.systemInfo, ColorPickers: v.colors,
		OnColorChange: v.colorChanged, Forms: v.forms,
		// A bound table's heading and the rows mountLists puts in line up in one Columns.
		TableColumns: map[string]*fluidui.Columns{},
		// A data file's money and locale, as the canvas compiles with them.
		BoundFormats: v.source.bindings.boundFormats(),
		// The name a window condition gives this view's window.
		View: viewdoc.ViewOfFile(v.name),
	}
	v.rememberValues() // remembered.go
	widgets, _, err := viewdoc.BuildWidgetsWithOptions(v.window, v.embedded, v.render)
	if err != nil {
		return err
	}
	if err := view.AddWidgets(widgets...); err != nil {
		return err
	}
	v.rootID, v.rootPadding = viewdoc.WidgetID(v.window.Root.ID), nil
	v.trace.index(v)
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		v.wireComponent(node)
		v.wireMorphStates(node)
		return true
	})
	if err := v.mountLists(); err != nil {
		return err
	}
	if err := v.mountSlots(); err != nil {
		return err
	}
	for _, binding := range v.bindings {
		v.wireBinding(binding)
		// A field of an int takes no fraction, and its form says so.
		if binding.target == "value" && binding.property.whole {
			if control := v.control(binding.node.ID); control != nil {
				v.forms.WholeNumbers(control.ID)
			}
		}
	}
	for i := range v.events {
		// Bound here and not when the file is read: a reload hands these events to the
		// view that is on screen, and only that one has a window to open from.
		if target := v.events[i].opens; target != "" {
			v.events[i].action = fluidui.Action{Name: v.events[i].actionName, Run: func() error { return v.OpenView(target) }}
		}
		v.wireEvent(v.events[i])
	}
	v.mountConditions()  // conditions.go
	v.followRemembered() // remembered.go
	return nil
}

// wireComponent connects the components whose behaviour comes from the runtime
// rather than from the application.
func (v *View) wireComponent(node *viewdoc.Node) {
	id := viewdoc.WidgetID(node.ID)
	switch node.Type {
	case "link":
		if target := viewdoc.LinkTarget(node); target != "" {
			v.addHandler(id, func(event fluidui.Event) {
				if event.Type == fluidui.Click {
					v.withHost(func(host windowActions) { host.OpenURL(target) })
				}
			})
		}
	case "theme-toggle":
		v.themeToggles = append(v.themeToggles, id)
		v.addHandler(id, func(event fluidui.Event) {
			if event.Type != fluidui.Click {
				return
			}
			// A segmented toggle names the side that was pressed, and the icon's menu
			// the choice picked. A switch flips what is on screen.
			_, pick, _ := strings.Cut(event.ID, "::")
			if value, ok := event.Value.(string); ok && pick == "" {
				pick = value
			}
			var appearance Appearance
			switch pick {
			case "system":
				appearance = AppearanceSystem
			case "light":
				appearance = AppearanceLight
			case "dark":
				appearance = AppearanceDark
			default:
				if toggle, ok := v.native.UI.Lookup(id); !ok || toggle.Kind != fluidui.SwitchKind {
					return // the icon's menu opening, with nothing chosen yet
				}
				appearance = AppearanceDark
				if v.native.Theme.Dark {
					appearance = AppearanceLight
				}
			}
			v.SetAppearance(appearance)
			if chose := v.onChoice.Load(); chose != nil {
				go (*chose)(appearance)
			}
			if changed := v.onAppearance.Load(); changed != nil && appearance != AppearanceSystem {
				go (*changed)(appearance == AppearanceDark)
			}
		})
	case "window-controls":
		v.addHandler(id, func(event fluidui.Event) {
			if event.Type != fluidui.Click {
				return
			}
			_, part, _ := strings.Cut(event.ID, "::")
			v.withHost(func(host windowActions) {
				switch part {
				case "showClose":
					host.Close()
				case "showMinimise":
					host.Minimise()
				case "showMaximise":
					host.ToggleMaximise()
				}
			})
		})
	case "clock":
		v.clock = true
	case "event-log":
		v.eventLogs = append(v.eventLogs, node)
	}
}

// withHost runs an action off the render thread, because window operations wait
// for the main thread. A view that is not in a window has nothing to act on.
func (v *View) withHost(action func(windowActions)) {
	v.mu.Lock()
	host := v.host
	v.mu.Unlock()
	if host != nil {
		go action(host)
	}
}

// syncThemeToggles follows the theme however it changed, including from Go and
// from the system.
func (v *View) syncThemeToggles() {
	if len(v.themeToggles) == 0 {
		return
	}
	v.mu.Lock()
	appearance := v.appearance
	v.mu.Unlock()
	choice := "system"
	switch appearance {
	case AppearanceLight:
		choice = "light"
	case AppearanceDark:
		choice = "dark"
	}
	for _, id := range v.themeToggles {
		viewdoc.SetThemeToggle(v.native.UI, id, choice, v.native.Theme.Dark)
	}
}

func (v *View) clockTicked() bool {
	second := time.Now().Unix()
	if !v.clock || second == v.lastSecond {
		return false
	}
	v.lastSecond = second
	return true
}

// nextUpdate sleeps until input, or until a clock has a new second to show.
func (v *View) nextUpdate() nextUpdate {
	if !v.clock {
		return waitForInput
	}
	now := time.Now()
	return now.Truncate(time.Second).Add(time.Second).Sub(now)
}

// contains reports whether the view holds a component of the type. It reads only
// the loaded document, so it needs no window.
func (v *View) contains(typeName string) bool {
	found := false
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		found = found || node.Type == typeName
		return !found
	})
	return found
}

// frameless reports whether the view draws its own title bar.
func (v *View) frameless() bool { return v.contains("titlebar") }

// logEvent adds a Wails event to the view's event logs. It may be called from
// any goroutine.
func (v *View) logEvent(name string, data any) {
	v.mu.Lock()
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope == nil {
		return
	}
	received := time.Now()
	if scope.Post(func() {
		for _, node := range v.eventLogs {
			v.logLines[node.ID] = viewdoc.AppendLog(node, v.logLines[node.ID], name, data, received)
			if log := v.control(node.ID); log != nil {
				log.Text = strings.Join(v.logLines[node.ID], "\n")
			}
		}
	}) {
		v.wake(native)
	}
}

func (v *View) colorChanged(node string, value color.NRGBA) {
	id := viewdoc.WidgetID(node)
	v.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: id, Value: fluidui.FormatHexColor(value, true)})
}

// deliver hands a control's event to the handlers of its node.
func (v *View) deliver(owner string, event fluidui.Event) {
	if handle, ok := v.handlers[owner]; ok {
		handle(event)
	}
}

func (v *View) dispose() {
	v.stopWatching()
	v.forgetRemembered() // remembered.go
	if v.unsubscribe != nil {
		v.unsubscribe()
	}
	if v.unhook != nil {
		v.unhook()
	}
	v.mu.Lock()
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope != nil {
		scope.Dispose()
		// A view inside Go lives in a UI that is not its own.
		if v.embedded == "" {
			native.UI.Close()
		}
	}
}

// control returns the widget that takes input for a node. Labelled controls
// compile to a container holding a separate control widget.
func (v *View) control(node string) *fluidui.Widget {
	id := viewdoc.WidgetID(node)
	if control, ok := v.native.UI.Lookup(id + "::control"); ok {
		return control
	}
	control, _ := v.native.UI.Lookup(id)
	return control
}

func (v *View) addHandler(id string, handle func(fluidui.Event)) {
	previous := v.handlers[id]
	v.handlers[id] = func(event fluidui.Event) {
		if previous != nil {
			previous(event)
		}
		handle(event)
	}
}

// handle attaches to the events of a node's controls. The buttons of a tabs node
// are parts of its tab nodes.
func (v *View) handle(node *viewdoc.Node, handle func(fluidui.Event)) {
	if node.Type != "tabs" {
		v.addHandler(viewdoc.WidgetID(node.ID), handle)
		return
	}
	for _, tab := range viewdoc.Panes(node) {
		v.addHandler(viewdoc.WidgetID(tab.ID), handle)
	}
}

// wireMorphStates gives a node its named looks, which a "state" binding chooses from.
func (v *View) wireMorphStates(node *viewdoc.Node) {
	states, ok, err := viewdoc.NodeMorphStates(node, v.render)
	if err == nil && ok {
		err = v.native.UI.RegisterMorphStates(viewdoc.WidgetID(node.ID), states)
	}
	if err != nil {
		v.report(fmt.Errorf("node %q: %w", node.ID, err))
	}
}

// wireBinding connects a node through the toolkit, as Go-built UI is connected.
func (v *View) wireBinding(binding wiredBinding) {
	control := v.control(binding.node.ID)
	if control == nil {
		return
	}
	// A stand-in holds its own name, which is no error to show.
	// Nor is it a picture: the file's own shows instead.
	if (binding.target == "error" || binding.target == "src") && v.source.bindings.standIns || viewdoc.NoChoices(binding.node) {
		return
	}
	if binding.target == "rows" || binding.target == "selected" {
		return // The list holds these: see mountLists.
	}
	if ref, ok := binding.property.ref.(fluidui.Ref[string]); ok && viewdoc.IsAppearanceTarget(binding.target, binding.node.Type) {
		unbind, err := v.bindAppearance(binding, ref)
		if err != nil {
			v.report(err)
			return
		}
		v.scope.Cleanup(unbind)
		return
	}
	if binding.property.typedOver && numberEntry[binding.node.Type] {
		control.SelectOnFocus = true
	}
	id := control.ID
	switch {
	case binding.target == "open":
		id = viewdoc.OverlayID(binding.node)
	case binding.target == "visible" || binding.target == "state":
		id = viewdoc.WidgetID(binding.node.ID)
	case statPart(binding.target, binding.node.Type):
		id = viewdoc.WidgetID(binding.node.ID) + "::" + binding.target
	}
	var unbind func()
	var err error
	switch ref := binding.property.ref.(type) {
	case fluidui.Ref[string]:
		unbind, err = bindNode(v, binding, id, ref)
	case fluidui.Ref[bool]:
		unbind, err = bindNode(v, binding, id, ref)
	case fluidui.Ref[float64]:
		unbind, err = bindNode(v, binding, id, ref)
	case fluidui.Ref[[]string]:
		unbind, err = bindNode(v, binding, id, ref)
	}
	if err != nil {
		v.report(err)
		return
	}
	v.scope.Cleanup(unbind)
}

// catalogueValues are the components whose value is in the catalogue's own terms,
// which fluidui.Bind cannot know: the node ID of a tab, a page beyond the window of page
// numbers, a list's rows, a colour name the theme resolves, the text forms of
// resizable, menubar, navigation-menu and chart, and a breadcrumb that reports a
// pick and stays where the file put it. The rest bind as a Go element does.
var catalogueValues = forTypes("tabs", "pages", "pagination", "list", "color-picker", "resizable", "menubar", "navigation-menu", "chart", "breadcrumb")

// catalogueOwned reports what fluidui.Bind cannot do alone. items is also the file's: a
// line reads value|Label, a dash is a separator, and a list recompiles.
func catalogueOwned(target, nodeType string) bool {
	return target == "items" || target == "value" && catalogueValues[nodeType]
}

// statPart reports a stat's value or change, which is the text of a part of its own.
func statPart(target, nodeType string) bool {
	return nodeType == "stat" && (target == "value" || target == "delta")
}

func bindNode[T any](v *View, binding wiredBinding, id string, ref fluidui.Ref[T]) (func(), error) {
	node := binding.node
	name := binding.target
	if name == "state" {
		name = "morph state"
	}
	target := fluidui.Target[T]{Name: name, Node: node.ID, OneWay: !binding.twoWay, Parts: v.parts(node)}
	shownAs(&target, node)
	if binding.target == "value" && !statPart(binding.target, node.Type) {
		target.After = func(_ *fluidui.UI, control *fluidui.Widget) { v.forms.Revalidate(control.ID) }
	}
	if text, ok := any(&target).(*fluidui.Target[string]); ok && statPart(binding.target, node.Type) {
		text.Apply = func(_ *fluidui.UI, part *fluidui.Widget, value string) error {
			part.Text = value
			return nil
		}
	} else if catalogueOwned(binding.target, node.Type) || binding.target == "value" && viewdoc.ChoicesFromItems(node) {
		target.Apply = func(_ *fluidui.UI, _ *fluidui.Widget, value T) error {
			v.apply(binding, value)
			return nil
		}
		target.Read = func(_ *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (T, bool) {
			value, reported := v.eventValue(node, event)
			typed, ok := value.(T)
			return typed, reported && ok
		}
	}
	// An overlay lays itself out as it opens, which needs the window's size.
	target.Later = binding.target == "open" || binding.target == "state" || node.Type == "dialog" || node.Type == "sheet"
	return fluidui.Bind(v.native.UI, id, ref, target)
}

// shownAs gives a target what the file says about showing a value.
func shownAs[T any](target *fluidui.Target[T], node *viewdoc.Node) {
	switch typed := any(target).(type) {
	case *fluidui.Target[string]:
		if name := typed.Name; name == "text" || name == "label" || name == "src" || statPart(name, node.Type) {
			typed.Show = func(value string) string { return shownText(node, name, value) }
		}
	case *fluidui.Target[float64]:
		if node.Type == "progress" {
			typed.Show = func(value float64) float64 { return viewdoc.ProgressFraction(node, value) }
		}
	}
}

// parts names the widgets whose events belong to a node. The buttons of a tabs node
// are parts of its tab nodes.
func (v *View) parts(node *viewdoc.Node) []string {
	if node.Type != "tabs" {
		return []string{viewdoc.WidgetID(node.ID)}
	}
	panes := viewdoc.Panes(node)
	parts := make([]string, len(panes))
	for i, tab := range panes {
		parts[i] = viewdoc.WidgetID(tab.ID)
	}
	return parts
}

// apply shows what catalogueOwned says the toolkit cannot.
func (v *View) apply(binding wiredBinding, value any) {
	node := binding.node
	if binding.target == "value" {
		v.applyValue(node, value)
		return
	}
	v.warnOfTwins(node, value.([]string))
	if err := viewdoc.SetItems(v.native.UI, node, value.([]string), v.render); err != nil {
		v.report(err)
	}
}

// shownText is what a one-way text binding displays. An empty value shows what
// the file gave the property, such as a component's default, so state that Go has
// not filled in yet never leaves a blank where the design has text, or a picture.
func shownText(node *viewdoc.Node, target, value string) string {
	if value != "" {
		return value
	}
	fallback, _ := node.Props[target].(string)
	return fallback
}

// applyValue shows a bound value on the components in catalogueValues.
func (v *View) applyValue(node *viewdoc.Node, value any) {
	view := v.native.UI
	if viewdoc.ApplyLayoutValue(view, node, value) {
		return
	}
	switch node.Type {
	case "tabs", "pagination", "list", "toggle-group":
		viewdoc.SetChoice(view, node, value.(string))
	case "breadcrumb":
		// It acts on a pick and shows no selection.
	case "color-picker":
		if parsed, ok := viewdoc.ParseColor(value.(string), v.native.Theme); ok && v.colors[node.ID] != nil {
			v.colors[node.ID].SetColor(parsed)
		}
	}
}

// eventValue returns the value a control's event reports, if it reports one.
func (v *View) eventValue(node *viewdoc.Node, event fluidui.Event) (any, bool) {
	if value, reported, handled := viewdoc.LayoutEventValue(v.native.UI, node, event); handled {
		return value, reported
	}
	if value, reported, handled := viewdoc.InteractiveEvent(node.Type, event); handled {
		return value, reported
	}
	if viewdoc.ChoicesFromItems(node) {
		// The toolkit's group changed which of the options its items gave are on.
		return viewdoc.ChosenOf(v.native.UI, node), event.Type == fluidui.Change
	}
	switch node.Type {
	case "dropdown":
		picked, ok := event.Value.(string)
		return picked, ok && event.Type == fluidui.Click
	case "app-menu":
		// A pick is a Click with the item's Menu/Item; opening a submenu is not one.
		picked, ok := event.Value.(string)
		return picked, ok && event.Type == fluidui.Click && strings.Contains(picked, "/")
	case "breadcrumb", "list":
		item, ok := v.native.UI.Lookup(event.ID)
		if !ok || event.Type != fluidui.Click || item.Choice == "" {
			return nil, false
		}
		return item.Choice, true
	}
	return event.Reported()
}

func (v *View) wireEvent(event wiredEvent) {
	if event.name == "submit" {
		return // The form raises it, once it is valid: see submitForm.
	}
	if event.name == loadEvent {
		return // Nothing on screen raises it: see mount.
	}
	v.handle(event.node, func(input fluidui.Event) {
		if v.raises(event, input) {
			v.fire(event)
		}
	})
}

// fire starts what an event is connected to, off the render thread.
func (v *View) fire(event wiredEvent) {
	if event.actionName != "" {
		v.native.UI.Enqueue(event.action)
	}
	for _, raised := range event.emits {
		v.trace.component(v, event, raised)
		v.native.UI.Enqueue(fluidui.Action{Run: v.raising(raised)})
	}
}

func (v *View) raises(event wiredEvent, input fluidui.Event) bool {
	_, reported := v.eventValue(event.node, input)
	switch {
	case event.name == "change":
		return reported
	case event.node.Type == "dropdown" || event.node.Type == "breadcrumb" || event.node.Type == "list":
		return reported
	}
	return input.Type == fluidui.Click
}

// actionFailed is the view's UI.OnActionError. The application hears, and the user
// sees it in the view's own toaster. It runs off the UI thread.
func (v *View) actionFailed(failure *fluidui.ActionError) bool {
	if v.building.Load() {
		// A value the view binds failed as it was first shown, on the thread building
		// the view, which holds mu until it is built: say so once it is.
		go func() {
			v.mu.Lock()
			v.mu.Unlock()
			v.actionFailed(failure)
		}()
		return true
	}
	if v.refuseField(failure) {
		return true
	}
	if failure.Panic != nil {
		v.report(fmt.Errorf("view action panicked: %v", failure.Panic))
	} else {
		v.report(failure.Err)
	}
	v.mu.Lock()
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope == nil || !scope.Post(func() { v.raiseFailure(failure) }) {
		return false
	}
	v.wake(native)
	return true
}

// refuseField shows a *fluidui.FieldError by the field it names, as a form of Go's
// does: by a field in a form whose value binds that name, as a data-source's Save
// names notes.current.title, and that has a line for its messages. It reports false
// for any other error. A name no such field binds is shown as any failure is.
func (v *View) refuseField(failure *fluidui.ActionError) bool {
	var refusal *fluidui.FieldError
	var passed *unshown
	if !errors.As(failure.Err, &refusal) || errors.As(failure.Err, &passed) {
		return false
	}
	v.mu.Lock()
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope == nil || !scope.Post(func() {
		if v.showRefusal(refusal) {
			return
		}
		v.report(failure.Err)
		shown := *failure
		shown.Err = &unshown{v.refusalText(refusal), failure.Err}
		if v.embedded != "" {
			// A view inside Go leaves its failures to the UI around it, which shows
			// them as it shows its own.
			native.UI.ReportError(failure.Action, shown.Err)
			return
		}
		v.raiseFailure(&shown)
	}) {
		return false
	}
	v.wake(native)
	return true
}

// unshown is a refusal no field of the view could show, as a toast says it. The UI
// around an embedded view is given it, and the view does not try it again.
type unshown struct {
	text string
	err  error
}

func (u *unshown) Error() string { return u.text }
func (u *unshown) Unwrap() error { return u.err }

// refusalText is a refusal as a person reads it, with no line under its field to show
// it on: the field's label and the message, not the name it binds, such as
// members.current.email. A message that starts with the label, as a data file's
// checks do, says it already.
func (v *View) refusalText(refusal *fluidui.FieldError) string {
	label := ""
	for _, binding := range v.bindings {
		if binding.source == refusal.Field && (binding.target == "value" || binding.target == "checked") {
			if label, _ = viewdoc.NodeProps(binding.node)["label"].(string); label != "" {
				break
			}
		}
	}
	if label == "" || strings.HasPrefix(strings.ToLower(refusal.Message), strings.ToLower(label)) {
		return refusal.Message
	}
	return label + ": " + refusal.Message
}

// showRefusal puts a refusal's message on its field, on the UI thread.
func (v *View) showRefusal(refusal *fluidui.FieldError) bool {
	for _, binding := range v.bindings {
		if binding.source != refusal.Field || binding.target != "value" && binding.target != "checked" {
			continue
		}
		control := v.control(binding.node.ID)
		if _, lined := v.native.UI.Lookup(viewdoc.WidgetID(binding.node.ID) + "::error"); control != nil && lined {
			v.forms.SetFieldMessage(control.ID, refusal.Message)
			return true
		}
	}
	return false
}

// bindAppearance shows a bound choice or style value, such as a badge's variant or
// its background, by compiling the node again with it: see viewdoc.ApplyAppearance.
// A value the node cannot take shows the default, and is reported once.
func (v *View) bindAppearance(binding wiredBinding, ref fluidui.Ref[string]) (func(), error) {
	node := binding.node
	target := fluidui.Target[string]{Name: binding.target, Node: node.ID, OneWay: true, Parts: v.parts(node),
		Apply: func(view *fluidui.UI, _ *fluidui.Widget, value string) error {
			problem, err := viewdoc.ApplyAppearance(view, node, binding.target, value, v.render)
			if problem != "" {
				v.reportOnce(viewdoc.Issue{NodeID: node.ID, Property: binding.target, Note: true,
					Message: "from the binding: " + problem + "; it shows its default"})
			}
			return err
		}}
	return fluidui.Bind(v.native.UI, viewdoc.WidgetID(node.ID), ref, target)
}

// reportOnce reports a problem with a value the first time it is seen, rather than
// each time a row or a binding shows it again.
func (v *View) reportOnce(issue viewdoc.Issue) {
	key := issue.NodeID + "\x00" + issue.Property + "\x00" + issue.Message
	if v.said[key] {
		return
	}
	if v.said == nil {
		v.said = map[string]bool{}
	}
	v.said[key] = true
	err := fmt.Errorf("view %s, node %q, %s: %s", v.name, issue.NodeID, issue.Property, issue.Message)
	if liveViewsAllowed {
		log.Print(err)
	}
	v.report(err)
}

func (v *View) report(err error) {
	if v.onError != nil {
		v.onError(err)
	}
}
