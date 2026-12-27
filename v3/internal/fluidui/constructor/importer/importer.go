// Package importer turns a Constructor project (constructor.json) into the files of
// a views project: one view file for each of its windows, with its theme, and its
// assets beside them. A views project is what wails3 init -t fluid-views makes and
// what pkg/fluidui/view loads, so a project moved over this way builds with wails3
// build like any other.
//
// What a view file cannot hold is never dropped in silence. Each such part is a
// Note: a component the views runtime cannot show, a property it ignores or has no
// equivalent for, a window or application setting that a views project makes in Go,
// and the project's tables and rules, which become data objects rather than views.
// A Data converter decides those; until one is given, Skip reports them.
//
// Converting the same project twice gives the same bytes.
package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// ProjectFile is the file a Constructor project keeps its design in.
const ProjectFile = "constructor.json"

// AssetsFolder holds a project's pictures and other files, in a Constructor
// project and in a views folder alike.
const AssetsFolder = "assets"

// nativeViews is the requires entry of a view file that uses bindings or events.
// It is pkg/fluidui/view's FeatureNativeViews, which only the Objects converter's
// forms.go imports, to ask the runtime what a form can edit.
const nativeViews = "wails.native-views/1"

// defaultFamily is the family a project that names none is given. A Constructor
// project's look is the one Australis draws.
const defaultFamily = "australis"

// Kind says what became of a part of the project that did not come across as it was.
type Kind string

const (
	// Refused is a component the views runtime cannot show. The node, and what is
	// inside it, are left out.
	Refused Kind = "refused"
	// Ignored is a property the views runtime does not honour. It is left out.
	Ignored Kind = "ignored"
	// NeedsData is a table, a rule, or a property that reads or writes them. Views
	// keep data in data objects, which a Data converter makes.
	NeedsData Kind = "needs-data"
	// NoEquivalent is a property, or a setting, that views have nothing like. It
	// is left out.
	NoEquivalent Kind = "no-equivalent"
	// Converted is a part that came across in another form, such as a property
	// under another name.
	Converted Kind = "converted"
	// InGo is a window or application setting that a views project makes in Go,
	// in main.go, or in build/config.yml. It is left out of the view file.
	InGo Kind = "in-go"
	// Invalid is what checking a converted view still finds wrong with it.
	Invalid Kind = "invalid"
)

// Note is one part of the project that did not come across as it was.
type Note struct {
	Kind Kind `json:"kind"`
	// View is the view file it concerns, if any.
	View string `json:"view,omitempty"`
	// Node is the ID of the node, if it concerns one.
	Node string `json:"node,omitempty"`
	// Component is the node's type.
	Component string `json:"component,omitempty"`
	// Property is the property, setting or project key at issue.
	Property string `json:"property,omitempty"`
	// Reason says what happened, and what to do about it.
	Reason string `json:"reason"`
}

func (n Note) String() string {
	if where := n.Where(); where != "" {
		return fmt.Sprintf("%s %s: %s", n.Kind, where, n.Reason)
	}
	return fmt.Sprintf("%s: %s", n.Kind, n.Reason)
}

// Where says what a note concerns: its view file, node, and component and property.
func (n Note) Where() string {
	var where []string
	if n.View != "" {
		where = append(where, n.View)
	}
	if n.Node != "" {
		where = append(where, n.Node)
	}
	subject := n.Component
	if n.Property != "" {
		subject = strings.TrimPrefix(subject+"."+n.Property, ".")
	}
	if subject != "" {
		where = append(where, subject)
	}
	return strings.Join(where, " ")
}

// Options adjusts a conversion.
type Options struct {
	// Data converts the project's tables and rules, and the parts of nodes that
	// use them. Nil is Skip, which reports them.
	Data Data
	// Name replaces {{name}}, which a project made from a starter may still hold.
	Name string
}

// Result is a converted project.
type Result struct {
	// Files are what to write into the views folder, by slash-separated path
	// relative to it: view files, data files and assets.
	Files map[string][]byte
	// Views are the view files, the main window's first, then in window order.
	Views []string
	// Notes say what did not come across as it was, in the order it was found.
	Notes []Note
}

// Main is the view file of the project's main window.
func (r *Result) Main() string {
	if len(r.Views) == 0 {
		return ""
	}
	return r.Views[0]
}

// ConvertDir converts the Constructor project in dir: its constructor.json, and its
// assets folder if it has one. dir may also name a project file directly.
func ConvertDir(dir string, options Options) (*Result, error) {
	file := filepath.Join(dir, ProjectFile)
	if info, err := os.Stat(dir); err == nil && !info.IsDir() {
		file, dir = dir, filepath.Dir(dir)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s has no %s: name a Constructor project folder, or its project file", dir, ProjectFile)
		}
		return nil, err
	}
	var assets fs.FS
	if info, err := os.Stat(filepath.Join(dir, AssetsFolder)); err == nil && info.IsDir() {
		assets = os.DirFS(filepath.Join(dir, AssetsFolder))
	}
	result, err := Convert(data, assets, options)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return result, nil
}

// Convert converts a Constructor project from its project file. assets, which may
// be nil, is the project's assets folder; its files are copied into the views
// folder's own.
func Convert(project []byte, assets fs.FS, options Options) (*Result, error) {
	if options.Name != "" {
		project = []byte(strings.ReplaceAll(string(project), "{{name}}", jsonText(options.Name)))
	}
	var source viewdoc.Project
	if err := json.Unmarshal(project, &source); err != nil {
		return nil, fmt.Errorf("not a Constructor project: %w", err)
	}
	if source.Version != viewdoc.SchemaVersion {
		return nil, fmt.Errorf("Constructor project format %d is not one this converts (want %d)", source.Version, viewdoc.SchemaVersion)
	}
	if len(source.Windows) == 0 {
		return nil, errors.New("the project has no window")
	}
	data := options.Data
	if data == nil {
		data = Skip{}
	}
	c := &converter{data: data, result: &Result{Files: map[string][]byte{}}, ids: map[string]bool{}, headings: map[*viewdoc.Node]string{},
		labels: map[string]string{}, labelled: map[string]string{}}
	for _, window := range source.Windows {
		if window != nil && window.Root != nil {
			window.Root.Walk(func(n *viewdoc.Node) bool {
				c.ids[n.ID] = true
				return true
			})
		}
	}
	c.own = maps.Clone(c.ids)
	theme, err := c.theme(source.Extra["theme"])
	if err != nil {
		return nil, err
	}
	if err := c.project(source.Extra); err != nil {
		return nil, err
	}
	names := viewNames(source.Windows)
	c.views = map[string]string{}
	for at, window := range source.Windows {
		if window != nil {
			c.views[window.ID] = strings.TrimSuffix(names[at], viewdoc.ViewFileSuffix)
		}
	}
	for _, at := range mainFirst(source.Windows) {
		if err := c.window(source.Windows[at], names[at], theme); err != nil {
			return nil, err
		}
	}
	if assets != nil {
		if err := c.copyAssets(assets); err != nil {
			return nil, err
		}
	}
	return c.result, nil
}

// jsonText is s as it goes inside a JSON string.
func jsonText(s string) string {
	quoted, _ := json.Marshal(s)
	return string(quoted[1 : len(quoted)-1])
}

type converter struct {
	data   Data
	result *Result
	// ids are every node ID in the project, so that a node the converter adds
	// never takes one.
	ids map[string]bool
	// headings are the headings of tables and lists, which go above them.
	headings map[*viewdoc.Node]string
	// labels are the label text a control takes from a label that named it, by
	// the control's ID, and labelled the labels that gave theirs, by label ID.
	labels, labelled map[string]string
	// own are the project's own node IDs, before the converter added any.
	own map[string]bool
	// nodes are the window's nodes as the project has them, by ID, and views are the
	// view each window became, by the window's ID.
	nodes map[string]*viewdoc.Node
	views map[string]string
}

func (c *converter) note(note Note) { c.result.Notes = append(c.result.Notes, note) }

// write adds a file, which no other part of the conversion may have written.
func (c *converter) write(name string, data []byte) error {
	if _, taken := c.result.Files[name]; taken {
		return fmt.Errorf("two parts of the project would both be %s", name)
	}
	c.result.Files[name] = data
	return nil
}

// dataKeys are the project keys a Data converter is given.
var dataKeys = []string{"database", "rules", "events", "timers"}

// project reports the project keys that have no place in a view file, and gives the
// Data converter those it decides.
func (c *converter) project(extra map[string]json.RawMessage) error {
	given := map[string]json.RawMessage{}
	for _, key := range dataKeys {
		if raw, ok := extra[key]; ok && !emptyJSON(raw) {
			given[key] = raw
		}
	}
	if configured, ok := c.data.(ConfigData); ok && !emptyJSON(extra["config"]) {
		configured.Config(extra["config"])
	}
	files, notes, err := c.data.Project(given)
	if err != nil {
		return err
	}
	c.result.Notes = append(c.result.Notes, notes...)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := c.write(name, files[name]); err != nil {
			return err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(extra)) {
		raw := extra[key]
		switch {
		case key == "theme" || slices.Contains(dataKeys, key) || key == "template" || key == "requires" || emptyJSON(raw):
			// The theme goes into each view, and a starter's own description is
			// editor bookkeeping.
		case key == "config":
			c.config(raw)
		case key == "menus":
			c.note(Note{Kind: InGo, Property: key, Reason: "an application menu is made in main.go, with app.NewMenu and app.Menu.Set"})
		case key == "services":
			c.note(Note{Kind: InGo, Property: key, Reason: "services are Go: register them in main.go's application.Options.Services"})
		default:
			c.note(Note{Kind: NoEquivalent, Property: key, Reason: "views have no such project setting"})
		}
	}
	return nil
}

// configPlaces says where build/config.yml keeps what a Constructor project's config
// held.
var configPlaces = map[string]string{
	"productName":       "info.productName",
	"companyName":       "info.companyName",
	"productIdentifier": "info.productIdentifier",
	"description":       "info.description",
	"version":           "info.version",
	"copyright":         "info.copyright",
	"comments":          "info.comments",
	"fileAssociations":  "fileAssociations",
	"urlSchemes":        "protocols",
}

func (c *converter) config(raw json.RawMessage) {
	var config map[string]json.RawMessage
	if json.Unmarshal(raw, &config) != nil {
		c.note(Note{Kind: NoEquivalent, Property: "config", Reason: "it is not an object, so it was left out"})
		return
	}
	for _, key := range slices.Sorted(maps.Keys(config)) {
		if emptyJSON(config[key]) {
			continue
		}
		if place, ok := configPlaces[key]; ok {
			c.note(Note{Kind: InGo, Property: "config." + key, Reason: "set " + place + " in build/config.yml to " + string(config[key])})
			continue
		}
		c.note(Note{Kind: InGo, Property: "config." + key, Reason: "an application setting, which a views project keeps in build/config.yml or main.go"})
	}
}

// theme is the view files' theme, from the project's.
func (c *converter) theme(raw json.RawMessage) (json.RawMessage, error) {
	var theme map[string]any
	if !emptyJSON(raw) {
		if err := json.Unmarshal(raw, &theme); err != nil {
			return nil, fmt.Errorf("theme: %w", err)
		}
	}
	out := map[string]any{"family": defaultFamily}
	for _, key := range slices.Sorted(maps.Keys(theme)) {
		value := theme[key]
		switch key {
		case "family", "primary", "radius", "lights":
			out[key] = value
		case "accent":
			if _, set := theme["primary"]; !set {
				out["primary"] = value
			}
		case "mode":
			mode, _ := value.(string)
			switch mode {
			case "auto", "system", "":
				out["mode"] = "system"
			case "light", "dark":
				out["mode"] = mode
			default:
				c.note(Note{Kind: NoEquivalent, Property: "theme.mode", Reason: fmt.Sprintf("%q is not a mode; the views follow the system", mode)})
				out["mode"] = "system"
			}
		case "font":
			if value != "system" && value != "" {
				c.note(Note{Kind: NoEquivalent, Property: "theme." + key, Reason: "a view's font comes from its family"})
			}
		case "density":
			if value != "comfortable" && value != "" {
				c.note(Note{Kind: NoEquivalent, Property: "theme." + key, Reason: "a view's spacing comes from its family and each node's gap and padding"})
			}
		case "base":
			c.note(Note{Kind: NoEquivalent, Property: "theme." + key, Reason: fmt.Sprintf("the %v neutral palette has no equivalent; a family's own neutrals apply", value)})
		default:
			c.note(Note{Kind: NoEquivalent, Property: "theme." + key, Reason: "views have no such theme setting"})
		}
	}
	return json.Marshal(out)
}

// viewNames gives each window a view file name, from its ID, that no other has.
func viewNames(windows []*viewdoc.Window) []string {
	names := make([]string, len(windows))
	taken := map[string]bool{}
	for i, window := range windows {
		base := "window"
		if window != nil {
			base = fileName(window.ID)
		}
		name := base
		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		taken[name] = true
		names[i] = name + viewdoc.ViewFileSuffix
	}
	return names
}

// fileName makes an ID safe as a file name, as view.OpenView expects it.
func fileName(id string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(id) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	return cmp(strings.Trim(b.String(), "-"), "window")
}

func cmp(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// mainFirst is the windows' order with the main one first: the one marked main,
// otherwise the one called main, otherwise the first.
func mainFirst(windows []*viewdoc.Window) []int {
	main := -1
	for i, window := range windows {
		if window == nil {
			continue
		}
		var marked bool
		if json.Unmarshal(window.Extra["main"], &marked) == nil && marked {
			main = i
			break
		}
		if main < 0 && window.ID == "main" {
			main = i
		}
	}
	order := make([]int, 0, len(windows))
	if main >= 0 {
		order = append(order, main)
	}
	for i := range windows {
		if i != main {
			order = append(order, i)
		}
	}
	return order
}

// windowSettings says what a views project does in Go for each window setting a
// Constructor window kept.
var windowSettings = map[string]string{
	"minWidth":        "set MinWidth in its application.FluidUIWindowOptions",
	"minHeight":       "set MinHeight in its application.FluidUIWindowOptions",
	"hidden":          "set Hidden in its application.FluidUIWindowOptions, and call Show when it is wanted",
	"frameless":       "set Frameless in its application.FluidUIWindowOptions, or put a titlebar node in the view",
	"alwaysOnTop":     "set AlwaysOnTop in its application.FluidUIWindowOptions",
	"resizable":       "set DisableResize in its application.FluidUIWindowOptions",
	"centered":        "set InitialPosition in its application.FluidUIWindowOptions",
	"modal":           "views have no modal windows: open it from the window it belongs to",
	"hideOnClose":     "add a WindowClosing hook that hides the window and cancels the close",
	"transparent":     "set BackgroundType in its application.FluidUIWindowOptions",
	"disableMinimise": "set MinimiseButtonState in its application.FluidUIWindowOptions",
	"disableMaximise": "set MaximiseButtonState in its application.FluidUIWindowOptions",
}

// quietWindowSettings are settings whose value here is what a window has anyway.
var quietWindowSettings = map[string]string{"resizable": "true", "centered": "true", "kind": "", "main": ""}

func (c *converter) window(window *viewdoc.Window, name string, theme json.RawMessage) error {
	if window == nil || window.Root == nil {
		c.note(Note{Kind: Refused, View: name, Reason: "the window has no content, so it has no view"})
		return nil
	}
	for _, key := range slices.Sorted(maps.Keys(window.Extra)) {
		raw := window.Extra[key]
		quiet, hasDefault := quietWindowSettings[key]
		if hasDefault && (quiet == "" || string(raw) == quiet) {
			continue
		}
		if !hasDefault && (string(raw) == "false" || string(raw) == "0") || emptyJSON(raw) {
			continue
		}
		place, known := windowSettings[key]
		if !known {
			c.note(Note{Kind: NoEquivalent, View: name, Property: key, Reason: "views have no such window setting"})
			continue
		}
		c.note(Note{Kind: InGo, View: name, Property: key, Reason: fmt.Sprintf("%s is %s here; for a views window, %s", key, raw, place)})
	}
	c.planLabels(window.Root)
	c.nodes = map[string]*viewdoc.Node{}
	window.Root.Walk(func(n *viewdoc.Node) bool {
		c.nodes[n.ID] = n
		return true
	})
	root := c.node(name, window.Root)
	if root == nil {
		root = &viewdoc.Node{ID: window.Root.ID, Type: "page"}
	}
	if rooted, ok := c.data.(RootData); ok {
		c.result.Notes = append(c.result.Notes, rooted.Root(name, root)...)
	}
	c.levels(name, root)
	view := viewdoc.Project{
		Version: viewdoc.SchemaVersion,
		Name:    cmp(window.Name, window.Title),
		Windows: []*viewdoc.Window{{ID: window.ID, Name: window.Name, Title: window.Title, Width: window.Width, Height: window.Height, Root: root}},
		Extra:   map[string]json.RawMessage{"requires": json.RawMessage(`["` + nativeViews + `"]`), "theme": theme},
	}
	c.check(name, &view)
	encoded, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return fmt.Errorf("window %q: %w", window.ID, err)
	}
	c.result.Views = append(c.result.Views, name)
	return c.write(name, append(encoded, '\n'))
}

// check reports what wails' own checks still find in a converted view.
func (c *converter) check(name string, view *viewdoc.Project) {
	if err := viewdoc.CheckProject(view); err != nil {
		c.note(Note{Kind: Invalid, View: name, Reason: err.Error()})
		return
	}
	for _, issue := range viewdoc.ValidateProject(view) {
		c.note(Note{Kind: Invalid, View: name, Reason: issue.Message})
	}
	view.Windows[0].Root.Walk(func(n *viewdoc.Node) bool {
		if _, known := viewdoc.Component(n.Type); !known {
			return true
		}
		for _, issue := range viewdoc.ValidateNode(n) {
			kind := Invalid
			if issue.Note {
				kind = Ignored
			}
			c.note(Note{Kind: kind, View: name, Node: cmp(issue.NodeID, n.ID), Component: n.Type, Property: issue.Property, Reason: issue.Message})
		}
		return true
	})
}

// copyAssets copies a project's assets into the views folder's assets folder.
func (c *converter) copyAssets(assets fs.FS) error {
	return fs.WalkDir(assets, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || strings.HasPrefix(path.Base(name), ".") {
			return nil
		}
		data, err := fs.ReadFile(assets, name)
		if err != nil {
			return err
		}
		return c.write(path.Join(AssetsFolder, name), data)
	})
}

// emptyJSON reports a value that holds nothing: null, "", {}, [] or nothing at all.
func emptyJSON(raw json.RawMessage) bool {
	switch strings.TrimSpace(string(raw)) {
	case "", "null", `""`, "{}", "[]":
		return true
	}
	return false
}
