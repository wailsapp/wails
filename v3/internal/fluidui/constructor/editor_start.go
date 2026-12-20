package constructor

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// StartTemplate is one starter on the Start screen. View is a copy of its view
// under StartScreen.Cache, because previewing must never touch a project.
type StartTemplate struct {
	Name, Title, Description, View string
	// Example puts it under Examples, out of the way of someone starting blank.
	Example bool
	// Layout puts it under Start from a layout: a common shape of application, laid
	// out ready to fill in.
	Layout bool
	// Tutorial is a tutorial's practice project, listed under Tutorials by the
	// tutorial's name, and made only by starting it.
	Tutorial bool
}

// StartScreen is what the host supplies. Creating and opening are the host's,
// because only it may run commands: pkg/fluidui links this package.
type StartScreen struct {
	Templates []StartTemplate
	// Toolkit is the checkout Constructor runs from.
	Toolkit string
	// Note says why the folder Constructor was started in did not open.
	Note string
	// Cache holds the template copies, which never count as projects.
	Cache string
	// Folder is where new projects go unless the person chooses otherwise.
	Folder string
	// Stages are the steps of creating a project, in order. A line of output
	// containing one means it has begun.
	Stages []string
	// OnOpen opens a project folder or file. OnCreate starts a project. Both run
	// from Tick, so they may leave the Start screen.
	OnOpen   func(path string)
	OnCreate func(ProjectRequest)
	// OnAbandon clears what a failed attempt left, when the person gives up on it.
	OnAbandon func(ProjectRequest)
	// OnRetry clears what a failed attempt left behind, and runs it again.
	OnRetry func(ProjectRequest)
	// Moved is the project whose toolkit is missing, which Note explains.
	Moved string
	// OnPointAtToolkit rewrites a moved project's replace lines and opens it. It
	// runs from Tick, as OnOpen does.
	OnPointAtToolkit func(project string)
}

type startState struct {
	StartScreen
	selected int
	examples bool // Examples is open
	chosen   bool // the first selection has been made, which for someone new is a tutorial
	look     string
	note     string
	moved    string            // the project the note offers to fix
	fixing   string            // a project to fix once input has been dispatched
	hidden   []*fluidui.Widget // the toolbar, while this screen replaces it
	dirty    bool
	opening  string // a project to open once input has been dispatched
	creating *ProjectRequest
	dialog   newProjectDialog
	browsing bool // dialog.browsed changed and its rows are out of date
}

const (
	startLeftWidth  = 288
	startRightWidth = 312
	// What a side panel's contents have across, inside its frame.
	startLeftInner  = startLeftWidth - startPanelEdge - startPanelGap/2 - 2
	startRightInner = startRightWidth - startPanelEdge - startPanelGap/2 - 2
	startInset      = 16
	startRowHeight  = 34
)

// Starting reports whether the Start screen is showing.
func (e *Editor) Starting() bool { return e.start != nil }

// ShowStart replaces the editor's panels with the Start screen. The canvas stays,
// in Preview on the first template's copy, which the document must already be.
func (e *Editor) ShowStart(screen StartScreen) error {
	if len(screen.Templates) == 0 {
		return fmt.Errorf("the Start screen needs a template")
	}
	e.start = &startState{StartScreen: screen, look: skins.Borealis, note: screen.Note, moved: screen.Moved, dirty: true}
	e.Preview = true
	if err := e.mountStart(); err != nil {
		return err
	}
	if err := e.mountNewProjectDialog(); err != nil {
		return err
	}
	if err := e.mountFolderDialog(); err != nil {
		return err
	}
	for _, w := range e.widgets {
		if w.Parent == "" && w.ID != "editor:theme" && (w.ID == "editor:window" || w.Kind == fluidui.ButtonKind || w.Kind == fluidui.SelectKind || w.Kind == fluidui.DropdownKind) {
			w.Hidden = true
			e.start.hidden = append(e.start.hidden, w)
		}
	}
	// The canvas keeps its panel, as a preview: what edits a document is not there yet.
	for id := range canvasHeaderOrder {
		if w := e.widgets[id]; w != nil && !w.Hidden {
			w.Hidden = true
			e.start.hidden = append(e.start.hidden, w)
		}
	}
	if err := e.Workspace.Zoom("canvas"); err != nil {
		return err
	}
	if err := e.Workspace.SetHeaderControls(false); err != nil {
		return err
	}
	e.toolbarDirty, e.sceneDirty = true, true
	return nil
}

// LeaveStart hands the window to the editor. Call it from Tick or a host callback,
// never from a widget's own event.
func (e *Editor) LeaveStart() error {
	if e.start == nil {
		return nil
	}
	for _, overlay := range []string{newProjectDialogID, folderDialogID} {
		_ = e.UI.CloseOverlay(overlay)
	}
	for _, w := range e.start.hidden {
		w.Hidden = false
	}
	for _, id := range []string{"editor:start-left-back", "editor:start-right-back", "editor:start-left", "editor:start-right", newProjectDialogID, folderDialogID} {
		if err := e.UI.RemoveTree(id); err != nil {
			return err
		}
		delete(e.widgets, id)
	}
	e.start = nil
	e.Preview = false
	if err := e.Workspace.SetHeaderControls(true); err != nil {
		return err
	}
	if err := e.Workspace.Unzoom(); err != nil {
		return err
	}
	e.toolbarDirty = true
	e.refresh()
	return nil
}

// ShowStartNote explains why something did not open. The note is on the screen
// behind the dialogs, so none may stay in front of it.
func (e *Editor) ShowStartNote(note string) { e.ShowMovedProject(note, "") }

// ShowMovedProject is ShowStartNote for a project that Point at this toolkit can
// fix.
func (e *Editor) ShowMovedProject(note, project string) {
	if e.start != nil {
		e.start.note, e.start.moved = note, project
		e.start.dirty = true
		_ = e.UI.CloseOverlay(newProjectDialogID)
	}
}

func (e *Editor) startInsets() (left, right float64) {
	if e.start == nil {
		return 0, 0
	}
	return startLeftWidth, startRightWidth
}

// startHeader lays out the navbar as the editor has it, with only what applies before
// there is a project: the menu, the logo and the name, the appearance and the window's
// own controls. A document's commands and the stages come with one.
func (e *Editor) startHeader(bounds fluidui.Rect) float64 {
	height := e.barHeight()
	_, controls := e.layoutTitleBar(bounds, height)
	right := bounds.X + bounds.W - navInset
	if controls > 0 {
		right = bounds.X + bounds.W - controls - 4
	}
	theme := fluidui.Rect{X: right - navIcon, Y: bounds.Y + (height-navControl)/2, W: navIcon, H: navControl}
	e.widgets["editor:theme"].Bounds = theme
	left := e.navLeft(bounds, height)
	e.placeBrand(bounds, height, left, theme.X-navGroupGap-left)
	e.widgets[topBarStrip].Bounds = fluidui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: height} // what moves the window
	return height
}

// The Start screen's side panels are drawn as the editor's docked panels are, with a
// header naming them, beside the canvas's own panel.
const (
	startPanelGap  = 8. // between two panels, as the dock leaves
	startPanelEdge = 4. // between a panel and the window's edge, as the dock leaves
	startHeadTall  = 38.
)

// startPanels are where the two side panels are drawn, and their contents go.
func (e *Editor) startPanels(bounds fluidui.Rect) (left, right fluidui.Rect) {
	top := bounds.Y + e.headerHeight + 1 + 2
	height := max(100, bounds.H-e.headerHeight-workspaceFoot-3-e.tour.barHeight())
	left = fluidui.Rect{X: bounds.X + startPanelEdge, Y: top, W: startLeftWidth - startPanelEdge - startPanelGap/2, H: height}
	right = fluidui.Rect{X: bounds.X + bounds.W - startRightWidth + startPanelGap/2, Y: top, W: startRightWidth - startPanelEdge - startPanelGap/2, H: height}
	return left, right
}

// layoutStart places the side panels around the canvas.
func (e *Editor) layoutStart(bounds fluidui.Rect) {
	if e.start == nil {
		return
	}
	left, right := e.startPanels(bounds)
	e.widgets["editor:start-left-back"].Bounds = left
	e.widgets["editor:start-right-back"].Bounds = right
	body := func(b fluidui.Rect) fluidui.Rect {
		return fluidui.Rect{X: b.X + 1, Y: b.Y + startHeadTall, W: max(4, b.W-2), H: max(4, b.H-startHeadTall-1)}
	}
	e.widgets["editor:start-left"].Bounds = body(left)
	e.widgets["editor:start-right"].Bounds = body(right)
}

// paintStartPanel draws a side panel in the dock's own frame and header strip, with its
// name in the header.
func (e *Editor) paintStartPanel(title, icon string) func(*fluidui.Renderer, fluidui.Rect) {
	glyph, _ := lucide.Lookup(icon)
	return func(r *fluidui.Renderer, b fluidui.Rect) {
		title, glyph := title, glyph
		if title == "Template" && e.start != nil && e.start.selected < len(e.start.Templates) && e.start.Templates[e.start.selected].Tutorial {
			title, glyph = "Tutorial", lucide.GraduationCap
		}
		head := fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: startHeadTall}
		if chrome := e.UI.Skin().DockChrome(); chrome != nil && chrome.Frame != nil {
			chrome.Frame(r, b)
			if chrome.TabBar != nil {
				chrome.TabBar(r, head)
			}
		} else {
			r.Fill(b, 0, e.Theme.Card)
			r.Border(b, 0, 1, e.Theme.Border)
		}
		r.DrawIconLabel(fluidui.Rect{X: head.X + 12, Y: head.Y, W: max(0, head.W-24), H: head.H}, title, fluidui.IconSlots{Leading: glyph}, fluidui.TextProps{Size: 12, Weight: 600}, r.Theme.Foreground)
	}
}

func (e *Editor) mountStart() error {
	for _, w := range []*fluidui.Widget{
		{ID: "editor:start-left-back", Kind: fluidui.CustomKind, Paint: e.paintStartPanel("Start", "house")},
		{ID: "editor:start-right-back", Kind: fluidui.CustomKind, Paint: e.paintStartPanel("Template", "layout-template")},
		{ID: "editor:start-left", Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: 4, H: 4}},
		{ID: "editor:start-right", Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: 4, H: 4}},
		{ID: "editor:start-list", Parent: "editor:start-left", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}},
		{ID: "editor:start-detail", Parent: "editor:start-right", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}},
	} {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

// tickStart runs what input queued, outside its dispatch: opening can remove the
// widget that was pressed.
func (e *Editor) tickStart() bool {
	if e.start == nil {
		return false
	}
	if project := e.start.fixing; project != "" {
		e.start.fixing = ""
		e.start.OnPointAtToolkit(project)
		return true
	}
	if path := e.start.opening; path != "" {
		e.start.opening = ""
		e.start.OnOpen(path)
		if e.start == nil {
			return true
		}
	}
	if e.start.browsing {
		e.start.browsing = false
		e.browseFolder(e.start.dialog.browsed)
	}
	if request := e.start.creating; request != nil {
		e.start.creating = nil
		e.start.OnCreate(*request)
	}
	if !e.start.dirty {
		return false
	}
	e.start.dirty = false
	e.reportBuild(e.buildStart())
	return true
}

func (e *Editor) startSection(rows []*fluidui.Widget, id, text string, y float64) ([]*fluidui.Widget, float64) {
	return append(rows, &fluidui.Widget{ID: id, Parent: "editor:start-list", Kind: fluidui.TextKind, Text: text, Size: 11, Weight: 600, Flex: absolute(startInset, y, startLeftInner-2*startInset, 18)}), y + 24
}

func (e *Editor) buildStart() error {
	width := float64(startLeftInner - 2*startInset)
	list := &fluidui.Widget{ID: "editor:start-list", Parent: "editor:start-left", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(startLeftInner)}}
	recents := e.startRecents()
	if !e.start.chosen && e.OnTourProject != nil {
		// Someone new starts with the first tutorial chosen, its steps beside it. Nothing
		// pops up over the screen to offer it.
		e.start.chosen = true
		if at := e.startTutorialIndex(tutorials[0]); len(recents) == 0 && at >= 0 {
			e.selectStartTemplate(at)
		}
	}
	var rows []*fluidui.Widget
	y := 16.
	tutorialRows := func() {
		if e.OnTourProject == nil || !slices.ContainsFunc(e.start.Templates, func(t StartTemplate) bool { return t.Tutorial }) {
			return
		}
		rows, y = e.startSection(rows, "editor:start-tutorial-title", "Tutorials", y)
		for _, u := range tutorials {
			at := e.startTutorialIndex(u)
			if at < 0 {
				continue
			}
			variant, icon := fluidui.Ghost, lucide.GraduationCap
			if at == e.start.selected {
				variant = fluidui.Secondary
			}
			if e.tour.done(u.id) {
				icon = lucide.CircleCheck
			}
			rows = append(rows, &fluidui.Widget{ID: "editor:start-tutorial:" + u.id, Parent: list.ID, Kind: fluidui.ButtonKind, Text: u.title, Size: 13, Variant: variant, LabelStart: true, Tooltip: u.summary, Icons: fluidui.IconSlots{Leading: icon}, Flex: absolute(startInset, y, width, startRowHeight), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.selectStartTemplate(at)
				}
			}})
			y += startRowHeight + 2
		}
		y += 16
	}
	if len(recents) == 0 {
		tutorialRows() // someone new learns first
	}
	rows, y = e.startSection(rows, "editor:start-recent-title", "Recent projects", y)
	if len(recents) == 0 {
		rows = append(rows, &fluidui.Widget{ID: "editor:start-recent-empty", Parent: list.ID, Kind: fluidui.TextKind, Text: "Nothing yet", Size: 12, Flex: absolute(startInset, y, width, startRowHeight)})
		y += startRowHeight
	}
	for i, path := range recents {
		path := path
		_, err := os.Stat(path)
		missing := err != nil
		row := &fluidui.Widget{ID: fmt.Sprintf("editor:start-recent:%d", i), Parent: list.ID, Kind: fluidui.ButtonKind, Text: filepath.Base(path), Size: 13, Variant: fluidui.Ghost, LabelStart: true, Disabled: missing, Tooltip: path, Icons: fluidui.IconSlots{Leading: lucide.Folder}, Flex: absolute(startInset, y, width, startRowHeight), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.start.opening = path
			}
		}}
		rows = append(rows, row)
		if missing {
			row.Tooltip = path + " is missing"
			row.Flex = absolute(startInset, y, width-76, startRowHeight)
			rows = append(rows, &fluidui.Widget{ID: fmt.Sprintf("editor:start-remove:%d", i), Parent: list.ID, Kind: fluidui.ButtonKind, Text: "Remove", Size: 12, Variant: fluidui.Outline, Flex: absolute(startInset+width-72, y+3, 72, 28), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.forgetProject(path)
				}
			}})
		}
		y += startRowHeight + 2
	}
	y += 16
	rows, y = e.startSection(rows, "editor:start-template-title", "Start from a template", y)
	templateRows := func(examples, layouts bool, icon lucide.Icon) {
		for i, template := range e.start.Templates {
			if template.Tutorial || template.Example != examples || !examples && template.Layout != layouts {
				continue
			}
			variant := fluidui.Ghost
			if i == e.start.selected {
				variant = fluidui.Secondary
			}
			rows = append(rows, &fluidui.Widget{ID: "editor:start-template:" + template.Name, Parent: list.ID, Kind: fluidui.ButtonKind, Text: template.Title, Size: 13, Variant: variant, LabelStart: true, Icons: fluidui.IconSlots{Leading: icon}, Flex: absolute(startInset, y, width, startRowHeight), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.selectStartTemplate(i)
				}
			}})
			y += startRowHeight + 2
		}
	}
	templateRows(false, false, lucide.LayoutTemplate)
	if slices.ContainsFunc(e.start.Templates, func(template StartTemplate) bool { return template.Layout && !template.Example }) {
		y += 12
		rows, y = e.startSection(rows, "editor:start-layout-title", "Start from a layout", y)
		templateRows(false, true, lucide.PanelsTopLeft)
		y += 4
	}
	if len(recents) > 0 {
		y += 12
		tutorialRows()
	}
	if slices.ContainsFunc(e.start.Templates, func(template StartTemplate) bool { return template.Example }) {
		icon := lucide.ChevronRight
		if e.start.examples {
			icon = lucide.ChevronDown
		}
		rows = append(rows, &fluidui.Widget{ID: "editor:start-examples", Parent: list.ID, Kind: fluidui.ButtonKind, Text: "Examples", Size: 13, Variant: fluidui.Ghost, LabelStart: true, Tooltip: "Small finished applications to read and keep", Icons: fluidui.IconSlots{Leading: icon}, Flex: absolute(startInset, y, width, startRowHeight), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.start.examples = !e.start.examples
				e.start.dirty = true
			}
		}})
		y += startRowHeight + 2
		if e.start.examples {
			templateRows(true, false, lucide.AppWindow)
		}
	}
	y += 16
	rows = append(rows, &fluidui.Widget{ID: "editor:start-open", Parent: list.ID, Kind: fluidui.ButtonKind, Text: "Open folder…", Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Folder}, Flex: absolute(startInset, y, width, startRowHeight), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.showFolderDialog(e.start.Folder, func(path string) { e.start.opening = path })
		}
	}})
	y += startRowHeight + 2
	if r := &e.tour.record; e.OnTourProject != nil && r.running() && folderThere(r.Project) {
		rows = append(rows, &fluidui.Widget{ID: "editor:start-tour", Parent: list.ID, Kind: fluidui.ButtonKind, Text: e.tour.entry(), Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.GraduationCap}, Flex: absolute(startInset, y, width, startRowHeight), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.tour.queued = e.StartTour
			}
		}})
		y += startRowHeight + 2
	}
	y += 14
	list.Flex.Height = fluidui.Px(y)
	e.widgets["editor:start-left"].ContentHeight = y
	if err := e.UI.Replace(list.ID, append([]*fluidui.Widget{list}, rows...)...); err != nil {
		return err
	}
	return e.buildStartDetail()
}

func (e *Editor) buildStartDetail() error {
	width := float64(startRightInner - 2*startInset)
	template := e.start.Templates[e.start.selected]
	detail := &fluidui.Widget{ID: "editor:start-detail", Parent: "editor:start-right", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(startRightInner)}}
	y := 16.
	var children []*fluidui.Widget
	if note := e.start.note; note != "" {
		height := paragraphHeight(note, width, 12)
		children = append(children, &fluidui.Widget{ID: "editor:start-note", Parent: detail.ID, Kind: fluidui.CustomKind, Text: note, Size: 12, Flex: absolute(startInset, y, width, height), Paint: e.paragraph(note, 12, 500, func() color.NRGBA { return e.Theme.Destructive })})
		y += height + 12
		if project := e.start.moved; project != "" && e.start.OnPointAtToolkit != nil {
			children = append(children, &fluidui.Widget{ID: "editor:start-point", Parent: detail.ID, Kind: fluidui.ButtonKind, Text: "Point at this toolkit", Variant: fluidui.Outline, Tooltip: "Rewrite the replace lines in go.mod for " + e.start.Toolkit, Flex: absolute(startInset, y, width, 36), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.start.fixing = project
				}
			}})
			y += 36 + 12
		}
		y += 8
	}
	if template.Tutorial {
		if u, ok := e.tutorialFor(template); ok {
			children, y = e.tutorialDetail(detail.ID, u, children, y, width)
			detail.Flex.Height = fluidui.Px(y)
			e.widgets["editor:start-right"].ContentHeight = y
			return e.UI.Replace(detail.ID, append([]*fluidui.Widget{detail}, children...)...)
		}
	}
	description := paragraphHeight(template.Description, width, 14)
	children = append(children,
		&fluidui.Widget{ID: "editor:start-title", Parent: detail.ID, Kind: fluidui.TextKind, Text: template.Title, Size: 22, Weight: 600, Truncate: true, Flex: absolute(startInset, y, width, 32)},
		&fluidui.Widget{ID: "editor:start-description", Parent: detail.ID, Kind: fluidui.CustomKind, Text: template.Description, Size: 14, Flex: absolute(startInset, y+44, width, description), Paint: e.paragraph(template.Description, 14, 400, func() color.NRGBA { return e.Theme.MutedForeground })},
		&fluidui.Widget{ID: "editor:start-use", Parent: detail.ID, Kind: fluidui.ButtonKind, Text: "Use this…", Flex: absolute(startInset, y+44+description+20, width, 36), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.showNewProjectDialog()
			}
		}})
	y += 44 + description + 72
	detail.Flex.Height = fluidui.Px(y)
	e.widgets["editor:start-right"].ContentHeight = y
	return e.UI.Replace(detail.ID, append([]*fluidui.Widget{detail}, children...)...)
}

// paragraph paints wrapped text, which a text widget's single line cannot.
func (e *Editor) paragraph(text string, size float64, weight int, ink func() color.NRGBA) func(*fluidui.Renderer, fluidui.Rect) {
	return func(r *fluidui.Renderer, b fluidui.Rect) {
		line := size * paragraphLeading
		for i, part := range r.WrapText(text, b.W, size, weight) {
			r.Text(fluidui.Rect{X: b.X, Y: b.Y + float64(i)*line, W: b.W, H: line}, part, size, weight, ink(), false)
		}
	}
}

const paragraphLeading = 1.5

// paragraphHeight estimates wrapped text before a renderer exists to measure it,
// erring tall so nothing below is covered.
func paragraphHeight(text string, width, size float64) float64 {
	perLine := max(1, int(width/(size*.48)))
	lines := len([]rune(text))/perLine + 2
	return float64(lines) * size * paragraphLeading
}

// startTutorialIndex is where a tutorial's practice project is among the templates.
func (e *Editor) startTutorialIndex(u tutorial) int {
	return slices.IndexFunc(e.start.Templates, func(t StartTemplate) bool { return t.Tutorial && t.Name == u.template })
}

func (e *Editor) tutorialFor(template StartTemplate) (tutorial, bool) {
	for _, u := range tutorials {
		if u.template == template.Name {
			return u, true
		}
	}
	return tutorial{}, false
}

// tutorialDetail is a tutorial on the Start screen: what it covers, its steps, and the
// button that starts it, picks it up where it was left, or starts it again.
func (e *Editor) tutorialDetail(parent string, u tutorial, children []*fluidui.Widget, y, width float64) ([]*fluidui.Widget, float64) {
	about := fmt.Sprintf("About %d minutes", u.minutes)
	if e.tour.done(u.id) {
		about += " · done"
	}
	summary := paragraphHeight(u.summary, width, 14)
	children = append(children,
		&fluidui.Widget{ID: "editor:start-title", Parent: parent, Kind: fluidui.TextKind, Text: u.title, Size: 22, Weight: 600, Truncate: true, Flex: absolute(startInset, y, width, 32)},
		&fluidui.Widget{ID: "editor:start-about", Parent: parent, Kind: fluidui.TextKind, Text: about, Size: 12, Flex: absolute(startInset, y+36, width, 18)},
		&fluidui.Widget{ID: "editor:start-description", Parent: parent, Kind: fluidui.CustomKind, Text: u.summary, Size: 14, Flex: absolute(startInset, y+62, width, summary), Paint: e.paragraph(u.summary, 14, 400, func() color.NRGBA { return e.Theme.MutedForeground })})
	y += 62 + summary + 8
	for i, id := range u.steps {
		text := fmt.Sprintf("%d. %s", i+1, stepByID(id).title)
		children = append(children, &fluidui.Widget{ID: fmt.Sprintf("editor:start-step:%d", i), Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 13, Truncate: true, Flex: absolute(startInset, y, width, 22)})
		y += 24
	}
	label := "Start tutorial"
	switch r := &e.tour.record; {
	case r.running() && r.Tutorial == u.id && folderThere(r.Project):
		label = "Continue"
	case e.tour.done(u.id):
		label = "Start again"
	}
	children = append(children, &fluidui.Widget{ID: "editor:start-use", Parent: parent, Kind: fluidui.ButtonKind, Text: label, Icons: fluidui.IconSlots{Leading: lucide.GraduationCap}, Flex: absolute(startInset, y+16, width, 36), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.tour.queued = func() { e.StartTutorial(u.id) }
		}
	}})
	return children, y + 16 + 36 + 24
}

func (e *Editor) selectStartTemplate(index int) {
	e.start.selected, e.start.chosen = index, true
	e.start.dirty = true
	if err := e.OpenProject(e.start.Templates[index].View); err != nil {
		e.start.note = err.Error()
		return
	}
	e.previewLook(e.start.look)
}

var themeFamily = regexp.MustCompile(`"family"\s*:\s*"[^"]*"`)

// previewLook shows the selected template in a look by changing the cached copy,
// so that following the file does the rest. Nothing but the cache is written.
func (e *Editor) previewLook(look string) {
	e.start.look = look
	if !e.isPreviewCopy(e.Path) {
		return
	}
	source, err := os.ReadFile(e.Path)
	if err != nil {
		e.start.note = err.Error()
		return
	}
	updated := themeFamily.ReplaceAll(source, fmt.Appendf(nil, `"family": %q`, look))
	if err := os.WriteFile(e.Path, updated, 0o644); err != nil {
		e.start.note = err.Error()
		return
	}
	e.reloadFiles()
}

// isPreviewCopy recognises a template's cached view, which is not a project.
func (e *Editor) isPreviewCopy(path string) bool {
	return e.start != nil && e.start.Cache != "" && insideFolder(path, e.start.Cache)
}

// insideFolder compares real paths: the same folder can have two names, as /tmp
// does on macOS. The path need not exist yet, so its nearest parent stands in.
func insideFolder(path, folder string) bool {
	relative, err := filepath.Rel(realPath(folder), realPath(path))
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func realPath(path string) string {
	rest := ""
	for current := path; ; current = filepath.Dir(current) {
		if real, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(real, rest)
		}
		if current == filepath.Dir(current) {
			return path
		}
		rest = filepath.Join(filepath.Base(current), rest)
	}
}

// recentEntry is what the recent list keeps for an opened file: its project, when
// it has one, so that a project's views share a line.
func recentEntry(path string) string {
	if !viewdoc.IsViewFile(path) || filepath.Base(filepath.Dir(path)) != "views" {
		return path
	}
	root := filepath.Dir(filepath.Dir(path))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return path
	}
	return root
}

func (e *Editor) startRecents() []string {
	var recents []string
	for _, path := range e.RecentProjects {
		if entry := recentEntry(path); !slices.Contains(recents, entry) && !e.isPreviewCopy(entry) && !recentFolderGone(entry) {
			recents = append(recents, entry)
		}
	}
	return recents
}

func (e *Editor) forgetProject(path string) {
	e.RecentProjects = slices.DeleteFunc(e.RecentProjects, func(recent string) bool { return recentEntry(recent) == path })
	if e.RecentProjectsFile != "" {
		if err := WriteRecentProjects(e.RecentProjectsFile, e.RecentProjects); err != nil {
			e.start.note = "Recent list not updated: " + err.Error()
		}
	}
	e.start.dirty = true
}

// firstProjectView opens a recent project, kept as its folder, when no host is
// there to choose. It is empty when the folder holds no views.
func firstProjectView(root string) string {
	views := viewFilesBeside(filepath.Join(root, "views", "any"))
	if len(views) == 0 {
		return ""
	}
	slices.Sort(views)
	return views[0]
}
