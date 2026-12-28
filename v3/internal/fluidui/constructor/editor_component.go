package constructor

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	stageComponent   stage = "component"
	componentPanelID       = "component"

	componentHeadBar   = "component:head"
	componentBack      = "component:back"
	componentSave      = "component:save"
	componentClose     = "component:close"
	componentDelete    = "component:delete"
	componentAgent     = "component:agent"
	componentNote      = "component:note"
	componentTiles     = "component:tiles"
	componentHeadInset = 12.
	componentHeadRow   = 44.
	componentHeadWide  = 620.
)

// componentTab is the stage's tab, which is in the navbar only while a component is open.
var componentTab = stageTab{stageComponent, "Component", "puzzle", fluidui.Key5}

var (
	propertyName      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	propertyReference = regexp.MustCompile(`^\{[A-Za-z][A-Za-z0-9_-]*\}$`)
)

// componentSession is one component being edited. Its Document is what the canvas,
// Inspector, Layers and Undo work on while the Component stage shows, and the view's
// waits in parked with its own history. Going to any other stage swaps them back, so
// e.Document is the component's exactly when e.stage is stageComponent.
type componentSession struct {
	name, path string
	doc        *Document
	parked     *Document
	disk       []byte // the file as last read or written; nil until it has been saved
	replace    bool   // Save has warned that the file changed on disk
	discard    bool   // Close has warned about unsaved changes
	note       string
	problems   []viewdoc.Issue // what is wrong with it, as saving found
	tiles      tileSet
	refit      int // frames left to fit the canvas again, while a new stage settles
}

// onCanvas reports whether the canvas is what the person is looking at.
func (e *Editor) onCanvas() bool { return e.stage == stageDesign || e.stage == stageComponent }

// navStages is the navbar's tabs as they are now.
func (e *Editor) navStages() []stageTab {
	if e.component == nil {
		return stages
	}
	return append(slices.Clone(stages), componentTab)
}

// design is the view's document, whichever stage is showing.
func (e *Editor) design() *Document {
	if c := e.component; c != nil && c.parked != nil {
		return c.parked
	}
	return e.Document
}

// onDesign runs what belongs to the view with its document current, because saving and
// following the files read e.Document and may replace it.
func (e *Editor) onDesign(fn func()) {
	c := e.component
	if c == nil || c.parked == nil {
		fn()
		return
	}
	e.Document = c.parked
	fn()
	c.parked, e.Document = e.Document, c.doc
	e.revision = c.doc.Revision
}

// syncComponentDocument puts on the canvas the document this stage is about.
func (e *Editor) syncComponentDocument() {
	c := e.component
	if c == nil {
		return
	}
	switch showing := c.parked != nil; {
	case e.stage == stageComponent && !showing:
		c.parked, e.Document = e.Document, c.doc
	case e.stage != stageComponent && showing:
		e.Document, c.parked = c.parked, nil
	default:
		return
	}
	e.finishInline(true, false)
	e.Preview = false
	e.revision = e.Document.Revision
	e.canvasFitted, e.canvasFitFor = true, ""
	c.refit = 2 // once laid out, and once what that revealed has moved
	e.keepComponentTab()
	e.refresh()
}

// keepComponentTab keeps the Inspector off a tab that is about the other kind of document.
func (e *Editor) keepComponentTab() {
	switch {
	case e.stage == stageComponent && e.inspectorTab == "Project":
		e.inspectorTab = componentTabLabel
	case e.stage != stageComponent && e.inspectorTab == componentTabLabel:
		e.inspectorTab = "Properties"
	}
}

// editingComponent reports whether a type is the component open on the canvas: it cannot
// go inside itself.
func (e *Editor) editingComponent(typeName string) bool {
	return e.stage == stageComponent && e.component.name == typeName
}

func (e *Editor) componentDirty() bool {
	c := e.component
	return c != nil && (c.doc.Dirty() || c.disk == nil && e.stage == stageComponent)
}

func (e *Editor) componentPath(name string) string {
	return filepath.Join(filepath.Dir(e.Path), viewdoc.ComponentsDir, name+viewdoc.ComponentExtension)
}

// componentsAvailable reports whether this project can hold component files. A running
// application reads them from a view project's folder, and a constructor.json has neither.
func (e *Editor) componentsAvailable() bool { return viewdoc.IsViewFile(e.Path) && e.start == nil }

// openComponent shows a component that is in memory or in a file in the editor. One is
// open at a time, and one with unsaved work stays open until it is dealt with.
func (e *Editor) openComponent(component *viewdoc.ProjectComponent, disk []byte) error {
	if !e.componentsAvailable() {
		return errors.New("components are kept beside view files, and this project has none: open a .view.json to make one")
	}
	if c := e.component; c != nil {
		if c.name == component.Type {
			e.ShowStage(stageComponent)
			return nil
		}
		if c.doc.Dirty() {
			e.ShowStage(stageComponent)
			return fmt.Errorf("save or close %s first", c.name)
		}
		e.endComponent()
	}
	doc, err := newComponentDocument(component, e.design().Project.Extra)
	if err != nil {
		return err
	}
	e.component = &componentSession{name: component.Type, path: e.componentPath(component.Type), doc: doc, disk: disk}
	e.toolbarDirty = true
	e.ShowStage(stageComponent)
	return nil
}

// editComponentFile opens a project's component by name. A file that cannot be understood
// goes to the text panel, which says what is wrong with it.
func (e *Editor) editComponentFile(name string) {
	path := e.componentPath(name)
	data, err := os.ReadFile(path)
	if err != nil {
		e.report(err)
		return
	}
	component, err := viewdoc.ParseProjectComponent(name, data)
	if err == nil {
		err = e.openComponent(component, data)
	} else {
		e.data.pendingFile = path
		e.Status = filepath.Base(path) + " cannot be opened: " + err.Error()
		return
	}
	if err != nil {
		e.Status = err.Error()
	}
}

// endComponent lets the component go, whatever state it is in.
func (e *Editor) endComponent() {
	if e.component == nil {
		return
	}
	if e.stage == stageComponent {
		e.ShowStage(stageDesign)
	}
	e.clearTiles()
	e.component = nil
	e.toolbarDirty = true
	e.refresh()
	e.stopAgentsIfUnused()
}

// requestCloseComponent warns once about unsaved work, then lets it go.
func (e *Editor) requestCloseComponent() {
	c := e.component
	if c == nil {
		return
	}
	if c.doc.Dirty() && !c.discard {
		c.discard = true
		e.setComponentNote("This component has unsaved changes. Save them, or press Close again to discard them.")
		return
	}
	e.endComponent()
	e.Status = designHint
}

func (e *Editor) setComponentNote(text string) {
	c := e.component
	if c == nil {
		return
	}
	c.note = text
	if text != "" {
		e.Status = text
	}
}

// saveComponent writes the file, once it would load and with nothing of anyone else's
// replaced unasked. The Library follows at once, and a running application with it.
func (e *Editor) saveComponent() error {
	c := e.component
	if c == nil {
		return errors.New("no component is open")
	}
	data, err := c.doc.componentFile()
	if err == nil {
		err = e.checkComponentLoads(c, data)
	}
	if err == nil {
		err = e.writeComponent(c, data)
	}
	if err != nil {
		e.setComponentNote(err.Error())
		return err
	}
	c.disk, c.replace, c.discard = data, false, false
	c.doc.markSaved()
	if _, err := e.reloadComponents(); err != nil {
		e.setComponentNote(err.Error())
		return err
	}
	e.refresh()
	c.note = ""
	e.Status = "Saved " + filepath.Base(c.path) + ". It is in the Library."
	if issues := e.componentIssues(); len(issues) > 0 {
		c.note = "Saved, but: " + issues[0].Message
	}
	return nil
}

// checkComponentLoads is what cannot be told from the file alone: one that names itself,
// or goes round through another, stops every view that uses it from loading.
func (e *Editor) checkComponentLoads(c *componentSession, data []byte) error {
	component, err := viewdoc.ParseProjectComponent(c.name, data)
	if err != nil {
		return err
	}
	components := maps.Clone(viewdoc.CurrentProjectComponents())
	if components == nil {
		components = viewdoc.ProjectComponents{}
	}
	components[c.name] = component
	if _, err := components.Expand(&viewdoc.Node{ID: "check", Type: c.name}); err != nil {
		return errors.New(strings.TrimPrefix(err.Error(), "node \"check\": "))
	}
	return nil
}

func (e *Editor) writeComponent(c *componentSession, data []byte) error {
	current, err := os.ReadFile(c.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		current = nil
	case err != nil:
		return err
	}
	if c.disk == nil && current != nil {
		return fmt.Errorf("%s already exists in this project, and saving would replace it: close this and open that one, or clone it", c.name)
	}
	if current != nil && !bytes.Equal(current, c.disk) && !c.replace {
		c.replace = true
		return fmt.Errorf("%s changed on disk. Save again to replace it with this", filepath.Base(c.path))
	}
	folder := filepath.Dir(c.path)
	if _, err := os.Stat(folder); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return err
		}
		// An embed of the folder needs it to stay there once it is empty.
		if err := os.WriteFile(filepath.Join(folder, ".gitkeep"), nil, 0o644); err != nil {
			return err
		}
	}
	return replaceFile(c.path, data)
}

// componentIssues is what the loader lets through and a use would still trip over.
func (e *Editor) componentIssues() []viewdoc.Issue {
	c := e.component
	if c == nil {
		return nil
	}
	component, err := c.doc.component()
	if err != nil || component.Root == nil {
		return nil
	}
	return viewdoc.CurrentProjectComponents().CheckComponent(component)
}

// followComponentFile keeps the editor true to a file something else changed, as
// reloadView does for the view. Unsaved work is never replaced by it.
func (e *Editor) followComponentFile() {
	c := e.component
	if c == nil || c.disk == nil {
		return
	}
	data, err := os.ReadFile(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		e.setComponentNote(filepath.Base(c.path) + " was deleted from disk: Save writes it again.")
		c.disk = []byte{}
		return
	}
	if err != nil || bytes.Equal(data, c.disk) {
		return
	}
	if c.doc.Dirty() {
		e.setComponentNote(filepath.Base(c.path) + " changed on disk: your unsaved edits are kept, and Save asks before replacing it.")
		return
	}
	component, err := viewdoc.ParseProjectComponent(c.name, data)
	if err == nil {
		var next *Document
		if next, err = newComponentDocument(component, e.design().Project.Extra); err == nil {
			next.keepPlace(c.doc)
			if c.parked != nil {
				e.Document = next
				e.revision = next.Revision
			}
			c.doc, c.disk, c.note = next, data, ""
			e.refresh()
			return
		}
	}
	e.setComponentNote(filepath.Base(c.path) + " changed on disk, and cannot be shown: " + err.Error())
}

// componentShown is what the canvas draws of a component: its tree with each property's
// default in place of {name}, under the same IDs, so that selecting and dropping work on
// the document's nodes as they do in a view.
func (e *Editor) componentShown(window *viewdoc.Window) *viewdoc.Window {
	if e.stage != stageComponent {
		return window
	}
	details, err := componentDetails(e.Document.Project)
	if err != nil {
		return window
	}
	page := *window.Root
	page.Style = map[string]string{"align-items": "center", "justify-content": "center"}
	page.Children = nil
	for _, child := range window.Root.Children {
		one := *details
		one.Root = child
		page.Children = append(page.Children, one.DesignRoot())
	}
	if len(page.Children) == 0 {
		page.Children = []*viewdoc.Node{{ID: "fluidui-component-empty", Type: "text", Props: map[string]any{"text": "Drag something here from the Library to begin", "muted": true}}}
	}
	shown := *window
	shown.Root = &page
	return &shown
}

func (e *Editor) mountComponentPanel() error {
	host := e.Workspace.ContentID(componentPanelID)
	button := func(id, text string, variant fluidui.Variant, action func()) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: host, Kind: fluidui.ButtonKind, Text: text, Variant: variant, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}
	}
	widgets := []*fluidui.Widget{
		{ID: componentHeadBar, Parent: host, Kind: fluidui.CustomKind, Paint: e.paintComponentHead},
		button(componentBack, "Back to Design", fluidui.Outline, func() { e.ShowStage(stageDesign) }),
		button(componentAgent, "Ask an agent…", fluidui.Outline, e.showAgentHelp),
		button(componentSave, "Save", fluidui.Default, func() {
			if err := e.saveComponent(); err == nil {
				e.refresh()
			}
		}),
		button(componentClose, "Close", fluidui.Ghost, e.requestCloseComponent),
		button(componentDelete, "Delete…", fluidui.Ghost, func() {
			if c := e.component; c != nil {
				e.askToDeleteComponent(c.name)
			}
		}),
		{ID: componentTiles, Parent: host, Kind: fluidui.CustomKind, Paint: e.paintComponentTiles},
	}
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

func (e *Editor) layoutComponentPanel() {
	b, ok := e.Workspace.ContentBounds(componentPanelID)
	if !ok {
		return
	}
	// A narrow panel keeps every button and says less on them: the title still needs room.
	wide := b.W >= componentHeadWide
	e.widgets[componentBack].Text, e.widgets[componentAgent].Text = "Back to Design", "Ask an agent…"
	if !wide {
		e.widgets[componentBack].Text, e.widgets[componentAgent].Text = "Design", "Agent…"
	}
	x := b.W - componentHeadInset
	for _, id := range []string{componentClose, componentSave, componentAgent, componentBack, componentDelete} {
		w := e.widgets[id]
		if w.Hidden {
			continue
		}
		width := e.buttonWidth(w.Text)
		x -= width
		w.Bounds = fluidui.Rect{X: x, Y: 6, W: width, H: 32}
		x -= 8
	}
	e.widgets[componentHeadBar].Bounds = fluidui.Rect{X: componentHeadInset, Y: 4, W: max(0, x-componentHeadInset), H: 38}
	e.widgets[componentTiles].Bounds = fluidui.Rect{Y: componentHeadRow, W: b.W, H: max(0, b.H-componentHeadRow)}
	if c := e.component; c != nil {
		c.tiles.want(b)
	}
}

func (e *Editor) paintComponentHead(r *fluidui.Renderer, b fluidui.Rect) {
	c := e.component
	if c == nil {
		return
	}
	details, err := c.doc.component()
	if err != nil {
		return
	}
	line, ink := e.componentLine(c)
	r.Clip(b, 0, func() { // a long note must not run under the buttons
		r.Text(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 20}, cmp.Or(details.Label, c.name), 13, 600, e.Theme.Foreground, false)
		r.Text(fluidui.Rect{X: b.X, Y: b.Y + 19, W: b.W, H: 18}, line, 11, 400, ink, false)
	})
}

// componentLine says where the component stands: what went wrong, or where it is kept.
func (e *Editor) componentLine(c *componentSession) (string, color.NRGBA) {
	if c.note != "" {
		return c.note, e.Theme.Destructive
	}
	if client := e.agents.client; client != "" {
		return "Connected: " + client + " · Undo takes back its changes", e.Theme.MutedForeground
	}
	file := filepath.Base(c.path)
	switch {
	case c.disk == nil:
		return "Not saved yet · Save puts it in " + file, e.Theme.MutedForeground
	case c.doc.Dirty():
		return "Unsaved changes · " + file, e.Theme.MutedForeground
	}
	return file, e.Theme.MutedForeground
}

// tickComponent keeps what depends on the component true to it, between events.
func (e *Editor) tickComponent() bool {
	changed := e.wizard.tick()
	if e.Agents != nil {
		if client := e.Agents.Client(); client != e.agents.client {
			e.agents.client, changed = client, true
		}
	}
	if e.component == nil {
		return changed
	}
	if c := e.component; c.refit > 0 && e.stage == stageComponent {
		c.refit--
		e.fitCanvas()
		changed = true
	}
	// A component with no file has nothing to delete: Close lets it go.
	if hidden := e.component.disk == nil; hidden != e.widgets[componentDelete].Hidden {
		e.widgets[componentDelete].Hidden = hidden
		e.geometryDirty = true
	}
	return e.syncTiles() || changed
}

// ShowComponentNamed opens a component of the project, or starts a new one of that name,
// for a host's automation.
func (e *Editor) ShowComponentNamed(name string) error {
	if _, known := viewdoc.CurrentProjectComponents()[name]; known {
		e.editComponentFile(name)
		return nil
	}
	return e.openComponent(blankComponent(name), nil)
}
