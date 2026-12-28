package constructor

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	wizardDialog = "wizard:dialog"
	wizardBody   = "wizard:body"
	wizardFooter = "wizard:footer"
	wizardCancel = "wizard:cancel"
	wizardBack   = "wizard:back"
	wizardNext   = "wizard:next"

	wizardName        = "wizard:name"
	wizardNameNote    = "wizard:name-note"
	wizardCategory    = "wizard:category"
	wizardDescription = "wizard:description"
	wizardSearch      = "wizard:search"
	wizardList        = "wizard:list"
	wizardRows        = "wizard:rows"

	wizardWidth  = 560.
	wizardHeight = 452.
	wizardCard   = 76.
	wizardRow    = 34.
)

// How a new component starts.
const (
	startBlank = "blank"
	startClone = "clone"
	startAgent = "agent"
)

// wizardStep is one page of New component.
type wizardStep int

const (
	stepHow wizardStep = iota
	stepSource
	stepDetails
	stepConnect
)

// componentWizard is the New component wizard. Everything it knows is here, in memory:
// nothing is written or started by answering it, so Cancel at any step leaves nothing.
type componentWizard struct {
	// e is the editor whose wizard this is, which its methods reach through it.
	e           *Editor
	open        bool
	step        wizardStep
	start       string
	source      string // the component to clone
	typed       string // the name as written; empty takes the suggestion
	category    string
	description string
	filter      string
	fromNode    string // the control Make component is making it from
	help        bool   // the agent instructions alone, for a component already open
	rowsShown   string
	focus       string // where the keyboard goes once the step has been laid out
}

// steps is the path through the wizard from its first answer.
func (wz *componentWizard) steps() []wizardStep {
	switch {
	case wz.help:
		return []wizardStep{stepConnect}
	case wz.fromNode != "":
		return []wizardStep{stepDetails}
	case wz.start == startClone:
		return []wizardStep{stepHow, stepSource, stepDetails}
	case wz.start == startAgent:
		return []wizardStep{stepHow, stepDetails, stepConnect}
	}
	return []wizardStep{stepHow, stepDetails}
}

// neighbour is the step before or after this one, and whether there is one.
func (wz *componentWizard) neighbour(offset int) (wizardStep, bool) {
	steps := wz.steps()
	index := slices.Index(steps, wz.step) + offset
	if index < 0 || index >= len(steps) {
		return 0, false
	}
	return steps[index], true
}

// componentNameFrom turns what a person writes into a name: Stat Tile is stat-tile.
func componentNameFrom(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) || r > unicode.MaxASCII
	})
	return strings.Join(words, "-")
}

// componentNameProblem says in plain words why a component cannot have a name.
func (e *Editor) componentNameProblem(name string) string {
	if name == "" {
		return "Write a name with at least one letter, such as stat-tile."
	}
	if viewdoc.CheckComponentName(name) != nil {
		if _, builtIn := viewdoc.Component(name); builtIn || name == viewdoc.SlotType {
			if _, project := viewdoc.CurrentProjectComponents()[name]; !project {
				return name + " is a component Wails already has. Choose another name."
			}
		} else {
			return "A name starts with a letter, such as stat-tile."
		}
	}
	if c := e.component; c != nil && c.name == name {
		return name + " is open in the Component Editor already. Choose another name."
	}
	if _, project := viewdoc.CurrentProjectComponents()[name]; project {
		return name + " is already in this project. Choose another name, or go back and clone it."
	}
	if _, err := os.Stat(e.componentPath(name)); err == nil {
		return name + " is already in this project. Choose another name, or go back and clone it."
	}
	return ""
}

// suggestComponentName is the first free name from base.
func (e *Editor) suggestComponentName(base string) string {
	name := base
	for i := 2; e.componentNameProblem(name) != ""; i++ {
		name = fmt.Sprintf("%s-%d", base, i)
	}
	return name
}

// suggestion is the name the wizard uses if it is not given one.
func (wz *componentWizard) suggestion() string {
	e := wz.e
	if wz.start == startClone && wz.source != "" {
		return e.suggestComponentName(wz.source + "-copy")
	}
	if e.tour.onStep("component") {
		return e.suggestComponentName(tourComponentName)
	}
	return e.suggestComponentName("new-component")
}

// componentName is the name the wizard would make now.
func (wz *componentWizard) componentName() string {
	if strings.TrimSpace(wz.typed) == "" {
		return wz.suggestion()
	}
	return componentNameFrom(wz.typed)
}

// clonable is what can start a clone: everything that can stand on a page in a view.
func clonable(spec viewdoc.ComponentSpec) bool {
	return !spec.RootOnly && spec.Runtime && viewdoc.CanContain("page", spec.Type)
}

// cloneSources lists what can be cloned, the project's own first, then each section.
func cloneSources(filter string) (own, library []viewdoc.ComponentSpec) {
	filter = strings.ToLower(strings.TrimSpace(filter))
	for _, spec := range viewdoc.Components() {
		if !clonable(spec) || searchRank(spec, filter) >= searchMissed {
			continue
		}
		if viewdoc.CurrentProjectComponents()[spec.Type] != nil {
			own = append(own, spec)
		} else {
			library = append(library, spec)
		}
	}
	return own, library
}

// cloneComponent makes the component a clone starts from. A project's own component is
// data already, so the copy is that data under a new name, and it has nothing further to
// do with the original. The components it is built from are still shared.
//
// A built-in widget has no serialised form to copy: it is Go. Its clone is a new component
// holding that widget with its default properties, with what it says exposed as
// properties and, for a container, a slot where a use's children go. So a clone of Button
// looks like a Button and is one underneath, and later changes to Button reach it.
func cloneComponent(source, name string) (*viewdoc.ProjectComponent, error) {
	if original, ok := viewdoc.CurrentProjectComponents()[source]; ok {
		data, err := json.Marshal(original)
		if err != nil {
			return nil, err
		}
		component := &viewdoc.ProjectComponent{}
		if err := json.Unmarshal(data, component); err != nil {
			return nil, err
		}
		component.Type = name
		component.Label = ""
		return component, nil
	}
	spec, ok := viewdoc.Component(source)
	if !ok {
		return nil, fmt.Errorf("there is no component %q to clone", source)
	}
	node, err := viewdoc.NewNode(source, source)
	if err != nil {
		return nil, err
	}
	if spec.Container && len(spec.AllowedChildren) == 0 {
		node.Children = append(node.Children, &viewdoc.Node{ID: viewdoc.SlotType, Type: viewdoc.SlotType})
	}
	component, _, err := componentFrom(node)
	if err != nil {
		return nil, err
	}
	component.Type = name
	component.Description = spec.Description
	return component, nil
}

// blankComponent is what Blank starts from: somewhere to put things.
func blankComponent(name string) *viewdoc.ProjectComponent {
	root, err := viewdoc.NewNode("card", "card")
	if err != nil {
		panic(err) // the catalogue has cards
	}
	root.Name = ""
	return &viewdoc.ProjectComponent{Version: viewdoc.SchemaVersion, Type: name, Root: root}
}

// component is the component the wizard's answers describe.
func (wz *componentWizard) component() (*viewdoc.ProjectComponent, error) {
	e := wz.e
	name := wz.componentName()
	if problem := e.componentNameProblem(name); problem != "" {
		return nil, errors.New(problem)
	}
	var component *viewdoc.ProjectComponent
	var err error
	if wz.start == startClone {
		if component, err = cloneComponent(wz.source, name); err != nil {
			return nil, err
		}
	} else {
		component = blankComponent(name)
	}
	if label := strings.TrimSpace(wz.typed); label != "" && label != name {
		component.Label = label
	}
	if wz.category != viewdoc.ProjectCategory {
		component.Category = wz.category
	} else {
		component.Category = ""
	}
	component.Description = cmp.Or(strings.TrimSpace(wz.description), component.Description)
	return component, nil
}

// showComponentWizard is New component.
func (e *Editor) showComponentWizard() {
	if !e.componentsAvailable() {
		e.Status = "Components are kept beside view files, and this project has none: open a .view.json to make one"
		return
	}
	e.wizard = componentWizard{e: e, start: startBlank, step: stepHow, category: viewdoc.ProjectCategory}
	e.openWizard()
}

// showClone is Clone in the Library, which already says what to clone.
func (wz *componentWizard) showClone(name string) {
	e := wz.e
	category := viewdoc.ProjectCategory
	if component := viewdoc.CurrentProjectComponents()[name]; component != nil && component.Category != "" {
		category = component.Category
	}
	*wz = componentWizard{e: wz.e, start: startClone, source: name, step: stepDetails, category: category}
	e.openWizard()
}

// showMakeComponent is Make component: the control is the start, so only its name is asked.
func (wz *componentWizard) showMakeComponent(id string) {
	e := wz.e
	*wz = componentWizard{e: wz.e, step: stepDetails, category: viewdoc.ProjectCategory, fromNode: id, start: startBlank}
	e.openWizard()
}

func (e *Editor) openWizard() {
	if err := e.UI.OpenOverlay(wizardDialog); err != nil {
		e.report(err)
		return
	}
	e.wizard.open = true
	e.widgets[wizardSearch].Text, e.widgets[wizardName].Text, e.widgets[wizardDescription].Text = "", "", ""
	e.widgets[wizardCategory].Choice = e.wizard.category
	e.wizard.sync()
}

// closeWizard ends it, however it ended. An agent's port opened for it closes with it.
func (wz *componentWizard) closeWizard() {
	e := wz.e
	if wz.open {
		wz.open = false
		e.reportBuild(e.UI.CloseOverlay(wizardDialog))
	}
}

// cancel goes back to where the person was, with nothing left behind.
func (wz *componentWizard) cancel() {
	e := wz.e
	wz.closeWizard()
	e.stopAgentsIfUnused()
}

func (wz *componentWizard) move(offset int) {
	step, ok := wz.neighbour(offset)
	if !ok {
		return
	}
	wz.step = step
	wz.sync()
}

// forward is the footer's main button: on to the next step, or done.
func (wz *componentWizard) forward() {
	e := wz.e
	switch wz.step {
	case stepSource:
		if wz.source == "" {
			return
		}
	case stepDetails:
		if e.componentNameProblem(wz.componentName()) != "" {
			return
		}
	}
	if _, more := wz.neighbour(1); more {
		wz.move(1)
		return
	}
	if wz.help {
		wz.closeWizard()
		return
	}
	wz.finish()
}

// finish makes what was asked for and opens it. Nothing reaches the project yet,
// except for Make component, whose control is replaced by a use of the file.
func (wz *componentWizard) finish() {
	e := wz.e
	component, err := wz.component()
	if err == nil && wz.fromNode != "" {
		err = e.makeComponentFromWizard(component)
		if err == nil {
			wz.closeWizard()
			return
		}
	}
	if err == nil {
		err = e.openComponent(component, nil)
	}
	if err != nil {
		e.widgets[wizardNameNote].Text = err.Error()
		e.Status = err.Error()
		return
	}
	wz.closeWizard()
}

func (e *Editor) makeComponentFromWizard(details *viewdoc.ProjectComponent) error {
	node := e.Document.Node(e.wizard.fromNode)
	if node == nil {
		return errors.New("the control is no longer there")
	}
	if err := os.MkdirAll(filepath.Dir(e.componentPath(details.Type)), 0o755); err != nil {
		return err
	}
	if err := e.makeComponent(e.componentPath(details.Type), node, details); err != nil {
		return err
	}
	e.sceneDirty, e.inspectorDirty = true, true
	e.files.next = zeroTime
	e.Status = "Made " + details.Type + ". It is in the Library."
	return nil
}

func (wz *componentWizard) mount() error {
	e := wz.e
	full := func(y, height float64) *fluidui.FlexStyle { return absolute(0, y, wizardWidth, height) }
	widgets := []*fluidui.Widget{
		{ID: wizardDialog, Kind: fluidui.DialogKind, Text: "New component", Dialog: &fluidui.DialogOptions{ContentID: wizardBody, FooterID: wizardFooter, StayOpen: true}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(wizardWidth + 50), MaxWidth: fluidui.Px(wizardWidth + 50)}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.OpenChange && ev.Value == false && wz.open {
				wz.open = false // Escape closed it
				e.stopAgentsIfUnused()
			}
		}},
		{ID: wizardBody, Parent: wizardDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: wizardWidth, H: wizardHeight}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(wizardWidth), Height: fluidui.Px(wizardHeight)}},
		{ID: "wizard:how", Parent: wizardBody, Kind: fluidui.FlexKind, Flex: full(0, wizardHeight)},
		{ID: "wizard:source", Parent: wizardBody, Kind: fluidui.FlexKind, Flex: full(0, wizardHeight)},
		{ID: "wizard:details", Parent: wizardBody, Kind: fluidui.FlexKind, Flex: full(0, wizardHeight)},
		{ID: "wizard:connect", Parent: wizardBody, Kind: fluidui.FlexKind, Flex: full(0, wizardHeight)},
		{ID: wizardFooter, Parent: wizardDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: wizardWidth, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Px(wizardWidth), Justify: fluidui.JustifyEnd}},
	}
	for i, how := range []struct {
		start, title, about string
		icon                string
	}{
		{startBlank, "Blank", "Start with an empty card and build it on the canvas.", "square"},
		{startClone, "Clone an existing component", "Start from a component in this project or the Library. The original stays as it is.", "copy"},
		{startAgent, "Ask an agent to build it", "Connect a coding agent on this computer, such as Claude Code, and watch it work.", "bot"},
	} {
		icon, _ := lucide.Lookup(how.icon)
		widgets = append(widgets, &fluidui.Widget{ID: "wizard:start:" + how.start, Parent: "wizard:how", Kind: fluidui.ButtonKind, Text: how.title, Variant: fluidui.Ghost, PaintControl: wz.paintChoice(how.start, how.about, icon), Flex: full(float64(i)*(wizardCard+10), wizardCard), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				wz.start = how.start
				wz.sync()
			}
		}})
	}
	widgets = append(widgets,
		&fluidui.Widget{ID: wizardSearch, Parent: "wizard:source", Kind: fluidui.InputKind, Placeholder: "Search components", Flex: full(0, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				wz.filter = fmt.Sprint(ev.Value)
			}
		}},
		&fluidui.Widget{ID: wizardList, Parent: "wizard:source", Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{Y: 44, W: wizardWidth, H: wizardHeight - 44}, Flex: full(44, wizardHeight-44)},
		&fluidui.Widget{ID: wizardRows, Parent: wizardList, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(wizardWidth - 14), Gap: 2}},
	)
	label := func(id, text string, y float64) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: "wizard:details", Kind: fluidui.TextKind, Text: text, Size: 12, Weight: 500, Flex: full(y, 18)}
	}
	note := &fluidui.Widget{ID: wizardNameNote, Parent: "wizard:details", Kind: fluidui.CustomKind, Size: 12, Flex: full(62, 40)}
	note.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		ink := e.mutedInk
		if wz.open && e.componentNameProblem(wz.componentName()) != "" {
			ink = e.destructiveInk
		}
		e.paragraph(note.Text, 12, 400, ink)(r, b)
	}
	widgets = append(widgets,
		label("wizard:name-label", "Name", 0),
		&fluidui.Widget{ID: wizardName, Parent: "wizard:details", Kind: fluidui.InputKind, Flex: full(22, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change || ev.Type == fluidui.Commit {
				wz.typed = fmt.Sprint(ev.Value)
				wz.syncName()
			}
		}},
		note,
		label("wizard:category-label", "Library section", 110),
		&fluidui.Widget{ID: wizardCategory, Parent: "wizard:details", Kind: fluidui.SelectKind, Options: categoryOptions(), Choice: viewdoc.ProjectCategory, Flex: full(132, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				wz.category = fmt.Sprint(ev.Value)
			}
		}},
		label("wizard:description-label", "What it is for (you can leave this)", 182),
		&fluidui.Widget{ID: wizardDescription, Parent: "wizard:details", Kind: fluidui.TextareaKind, Placeholder: "It is shown on its card in the Library", Flex: full(204, 84), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				wz.description = fmt.Sprint(ev.Value)
			}
		}},
	)
	widgets = append(widgets, e.connectWidgets()...)
	for _, button := range []struct {
		id, text string
		variant  fluidui.Variant
		action   func()
	}{
		{wizardCancel, "Cancel", fluidui.Ghost, wz.cancel},
		{wizardBack, "Back", fluidui.Outline, func() { wz.move(-1) }},
		{wizardNext, "Next", fluidui.Default, wz.forward},
	} {
		action := button.action
		widgets = append(widgets, &fluidui.Widget{ID: button.id, Parent: wizardFooter, Kind: fluidui.ButtonKind, Text: button.text, Variant: button.variant, Bounds: fluidui.Rect{W: 96, H: 34}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(96), Height: fluidui.Px(34)}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}})
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

// paintChoice draws one answer to how to start, marked when it is the one chosen.
func (wz *componentWizard) paintChoice(start, about string, icon lucide.Icon) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		corner := r.Theme.Corner(fluidui.RadiusLG)
		chosen := wz.start == start
		if chosen {
			r.Fill(b, corner, r.Theme.Accent)
		} else if state.Hovered || state.Pressed {
			r.Fill(b, corner, r.Theme.Muted)
		}
		edge, width := r.Theme.Border, 1.
		if chosen {
			edge, width = r.Theme.Primary, 2
		}
		r.Border(b, corner, width, edge)
		if state.Focused {
			r.Border(b.Inset(-2), corner+2, 2, r.Theme.Ring)
		}
		_ = r.DrawIcon(fluidui.Rect{X: b.X + 16, Y: b.Y + (b.H-22)/2, W: 22, H: 22}, icon, fluidui.IconOptions{Color: r.Theme.Foreground, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
		x := b.X + 54
		r.Text(fluidui.Rect{X: x, Y: b.Y + 14, W: b.W - 70, H: 20}, w.Text, 14, 600, r.Theme.Foreground, false)
		for i, line := range r.WrapText(about, b.W-70, 12, 400) {
			r.Text(fluidui.Rect{X: x, Y: b.Y + 36 + float64(i)*17, W: b.W - 70, H: 17}, line, 12, 400, r.Theme.MutedForeground, false)
		}
		return true
	}
}

// sync shows the step the wizard is on.
func (wz *componentWizard) sync() {
	e := wz.e
	for step, id := range map[wizardStep]string{stepHow: "wizard:how", stepSource: "wizard:source", stepDetails: "wizard:details", stepConnect: "wizard:connect"} {
		e.widgets[id].Hidden = step != wz.step
	}
	steps := wz.steps()
	title := "New component"
	if wz.fromNode != "" {
		title = "Make component"
	}
	if len(steps) > 1 {
		title += fmt.Sprintf(" · Step %d of %d", slices.Index(steps, wz.step)+1, len(steps))
	}
	e.widgets[wizardDialog].Text = title
	_, back := wz.neighbour(-1)
	e.widgets[wizardBack].Hidden = !back
	e.widgets[wizardCancel].Hidden = wz.help
	next := e.widgets[wizardNext]
	_, more := wz.neighbour(1)
	switch {
	case more:
		next.Text = "Next"
	case wz.fromNode != "":
		next.Text = "Make it"
	case wz.help:
		next.Text = "Done"
	case wz.start == startAgent:
		next.Text = "Open editor"
	default:
		next.Text = "Create"
	}
	switch wz.step {
	case stepSource:
		wz.chooseCloneSource()
		wz.rowsShown = "\x00" // ask for the rows
		wz.focus = wizardSearch
	case stepDetails:
		wz.syncName()
		wz.focus = wizardName
	case stepConnect:
		e.syncConnect()
		wz.focus = wizardNext
	default:
		wz.focus = "wizard:start:" + wz.start
	}
	wz.syncNext()
}

// chooseCloneSource makes sure something is chosen, because a step must have a default.
func (wz *componentWizard) chooseCloneSource() {
	own, library := cloneSources("")
	all := append(own, library...)
	if len(all) == 0 {
		wz.source = ""
		return
	}
	if !slices.ContainsFunc(all, func(spec viewdoc.ComponentSpec) bool { return spec.Type == wz.source }) {
		wz.source = all[0].Type
	}
}

// syncName says what the name will be, or what is wrong with it.
func (wz *componentWizard) syncName() {
	e := wz.e
	name := wz.componentName()
	field, note := e.widgets[wizardName], e.widgets[wizardNameNote]
	field.Placeholder = wz.suggestion()
	field.Invalid = false
	if problem := e.componentNameProblem(name); problem != "" {
		field.Invalid = strings.TrimSpace(wz.typed) != ""
		note.Text = problem
	} else {
		note.Text = "Saved as " + filepath.ToSlash(filepath.Join(filepath.Base(filepath.Dir(filepath.Dir(e.componentPath(name)))), viewdoc.ComponentsDir, name+viewdoc.ComponentExtension)) + ". A view uses it by that name, with no rebuild."
	}
	wz.syncNext()
}

func (wz *componentWizard) syncNext() {
	e := wz.e
	next := e.widgets[wizardNext]
	switch wz.step {
	case stepSource:
		next.Disabled = wz.source == ""
	case stepDetails:
		next.Disabled = e.componentNameProblem(wz.componentName()) != ""
	default:
		next.Disabled = false
	}
}

// tick does what cannot be done inside an event.
func (wz *componentWizard) tick() bool {
	e := wz.e
	if !wz.open {
		return false
	}
	changed := false
	if wz.focus != "" {
		e.reportBuild(e.UI.Focus(wz.focus))
		wz.focus, changed = "", true
	}
	if wz.step == stepSource {
		changed = wz.syncCloneRows() || changed
	}
	if wz.step == stepConnect {
		changed = e.syncConnect() || changed
	}
	return changed
}

func (wz *componentWizard) syncCloneRows() bool {
	e := wz.e
	key := wz.filter + "\x00" + wz.source + "\x00" + fmt.Sprint(e.Theme.Dark)
	if key == wz.rowsShown {
		return false
	}
	wz.rowsShown = key
	flex := e.widgets[wizardRows].Flex
	rows := []*fluidui.Widget{{ID: wizardRows, Parent: wizardList, Kind: fluidui.FlexKind, Flex: flex}}
	note := func(id, text string) {
		rows = append(rows, &fluidui.Widget{ID: id, Parent: wizardRows, Kind: fluidui.TextKind, Text: text, Size: 12, Flex: &fluidui.FlexStyle{Height: fluidui.Px(26), NoShrink: true}})
	}
	heading := func(id, text string) {
		rows = append(rows, &fluidui.Widget{ID: id, Parent: wizardRows, Kind: fluidui.TextKind, Text: text, Size: 12, Weight: 600, Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}})
	}
	row := func(spec viewdoc.ComponentSpec) {
		rows = append(rows, &fluidui.Widget{ID: "wizard:row:" + spec.Type, Parent: wizardRows, Kind: fluidui.ButtonKind, Text: spec.Label, Tooltip: cmp.Or(spec.Description, spec.Label), Size: 13, Variant: fluidui.Ghost, PaintControl: wz.paintCloneRow(spec.Type), Flex: &fluidui.FlexStyle{Height: fluidui.Px(wizardRow), AlignSelf: fluidui.AlignStretch, NoShrink: true}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				wz.source = spec.Type
				wz.syncName()
			}
		}})
	}
	own, library := cloneSources(wz.filter)
	searching := strings.TrimSpace(wz.filter) != ""
	if len(own) > 0 || !searching {
		heading("wizard:list-own", "In this project")
	}
	if len(own) == 0 && !searching {
		note("wizard:list-none", "This project has no components of its own yet.")
	}
	for _, spec := range own {
		row(spec)
	}
	if len(library) > 0 {
		heading("wizard:list-library", "From the Library")
	}
	for _, spec := range library {
		row(spec)
	}
	if len(own)+len(library) == 0 {
		note("wizard:list-empty", "Nothing matches that search.")
	}
	e.reportBuild(e.UI.Replace(wizardRows, rows...))
	e.widgets[wizardRows] = rows[0]
	return true
}

func (wz *componentWizard) paintCloneRow(typeName string) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		corner := r.Theme.Corner(fluidui.RadiusSM)
		chosen := wz.source == typeName
		switch {
		case chosen:
			r.Fill(b, corner, r.Theme.Accent)
		case state.Hovered || state.Pressed:
			r.Fill(b, corner, r.Theme.Muted)
		}
		if state.Focused {
			r.Border(b, corner, 1, r.Theme.Ring)
		}
		weight := 400
		if chosen {
			weight = 600
		}
		r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y + (b.H-18)/2, W: b.W - 20, H: 18}, w.Text, 13, weight, r.Theme.Foreground, false)
		return true
	}
}

// ShowWizardStep opens New component on a step, for a host's automation.
func (e *Editor) ShowWizardStep(name string) error {
	if !e.componentsAvailable() {
		return errors.New("-wizard needs a view file")
	}
	e.showComponentWizard()
	w := &e.wizard
	switch name {
	case "how":
	case "source":
		w.start, w.step = startClone, stepSource
	case "details":
		w.step = stepDetails
	case "connect":
		w.start, w.step = startAgent, stepConnect
		w.typed, w.description = "stat-tile", "A label over one big number"
	default:
		return fmt.Errorf("-wizard must be how, source, details or connect, not %q", name)
	}
	e.wizard.sync()
	return nil
}
