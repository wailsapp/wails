package constructor

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// StartTemplate is one starter on the Start screen. View is a copy of its view
// under StartScreen.Cache, because a picture of it must never touch a project.
type StartTemplate struct {
	Name, Title, Description, View string
	// Example puts it under Examples, out of the way of someone starting blank.
	Example bool
	// Layout puts it under Layouts: a common shape of application, laid out ready to
	// fill in.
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

// startTab is one of the template gallery's tabs.
type startTab int

const (
	startersTab startTab = iota
	layoutsTab
	examplesTab
)

var startTabs = []struct {
	tab        startTab
	id, label  string
	belongs    func(StartTemplate) bool
	emptyLabel string
}{
	{startersTab, "starters", "Starters", func(t StartTemplate) bool { return !t.Example && !t.Layout }, ""},
	{layoutsTab, "layouts", "Layouts", func(t StartTemplate) bool { return t.Layout && !t.Example }, ""},
	{examplesTab, "examples", "Examples", func(t StartTemplate) bool { return t.Example }, ""},
}

type startState struct {
	StartScreen
	selected int // the template the New project dialog starts from
	tab      startTab
	note     string
	moved    string            // the project the note offers to fix
	fixing   string            // a project to fix once input has been dispatched
	hidden   []*fluidui.Widget // the editor, while this screen replaces it
	dirty    bool
	built    string // the shape the page was built for: its width, height class and appearance
	focused  bool   // the first focus has been given
	// toGallery scrolls the page to the templates once it is built, for Examples….
	toGallery bool
	// hidTutorials is the tutorials hidden from this page, which offers to undo it
	// until Constructor next starts.
	hidTutorials bool
	opening      string // a project to open once input has been dispatched
	creating     *ProjectRequest
	dialog       newProjectDialog
	browsing     bool                 // dialog.browsed changed and its rows are out of date
	docs         map[string]*Document // the templates, read once for their pictures
}

// The Start screen is a page of its own under the title bar: no dock, no panels and
// no canvas, so that nothing on it can be taken for somewhere to edit.
const (
	startBack = "editor:start-back"
	startPage = "editor:start-page"
	startList = "editor:start-list"
	// startColumn is the page's content, in the middle of the list, which is as wide
	// as the page so that the column can be moved without building it again.
	startColumn = "editor:start-column"

	startGap        = 16. // between cards
	startSection    = 44. // between sections
	startButtonTall = 36.
	startRowTall    = 34.
	startRecentTall = 54.
	// A tutorial card has its number, title, what it covers and how long it takes.
	startTutorialTall = 124.
	// Below this height the tutorials are a list, so that the welcome, all of them and
	// the first row of templates fit without scrolling.
	startCompactHeight = 760.
)

// Starting reports whether the Start screen is showing.
func (e *Editor) Starting() bool { return e.start != nil }

// ShowStart replaces the editor with the Start screen. The document it needs is the
// first template's copy, which stays loaded out of sight: nothing here edits it.
func (e *Editor) ShowStart(screen StartScreen) error {
	if len(screen.Templates) == 0 {
		return fmt.Errorf("the Start screen needs a template")
	}
	e.start = &startState{StartScreen: screen, note: screen.Note, moved: screen.Moved, dirty: true, docs: map[string]*Document{}}
	e.start.selected = e.firstStarter()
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
	if w, ok := e.UI.Lookup(editorWorkspace); ok && !w.Hidden {
		w.Hidden = true
		e.start.hidden = append(e.start.hidden, w)
	}
	e.toolbarDirty, e.sceneDirty = true, true
	return nil
}

// editorWorkspace is the dock's own widget, which holds every panel.
const editorWorkspace = "workspace"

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
	for _, id := range []string{startBack, startPage, newProjectDialogID, folderDialogID} {
		if err := e.UI.RemoveTree(id); err != nil {
			return err
		}
		delete(e.widgets, id)
	}
	e.start = nil
	e.Preview = false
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

// startPageBounds is everything under the title bar, less a tutorial's bar.
func (e *Editor) startPageBounds(bounds fluidui.Rect) fluidui.Rect {
	top := bounds.Y + e.headerHeight + 1
	return fluidui.Rect{X: bounds.X, Y: top, W: bounds.W, H: max(100, bounds.H-e.headerHeight-1-e.tour.barHeight())}
}

// startWidth is how wide the page's column is in a window that wide. It comes in
// steps, so that resizing a window rebuilds the page only when it crosses one.
func startWidth(window float64) float64 {
	switch {
	case window >= 1200:
		return 1120
	case window >= 960:
		return 880
	}
	return max(520, window-48)
}

// startMargin centres the column on the page, leaving room for its scroll bar.
func startMargin(page, window float64) float64 {
	return max(0, (page-startWidth(window))/2)
}

// startCompact is a window too short for the tutorials as cards.
func (e *Editor) startCompact() bool { return e.bounds.H < startCompactHeight }

// startShape is what the page depends on besides what it lists.
func (e *Editor) startShape() string {
	return fmt.Sprint(startWidth(e.bounds.W), e.startCompact(), e.themeTarget.Dark, e.startTutorials())
}

// layoutStart puts the page under the title bar, with its column in the middle.
func (e *Editor) layoutStart(bounds fluidui.Rect) {
	if e.start == nil {
		return
	}
	page := e.startPageBounds(bounds)
	e.widgets[startBack].Bounds = page
	e.widgets[startPage].Bounds = page
	if list, ok := e.UI.Lookup(startList); ok && list.Flex != nil {
		list.Flex.Width = fluidui.Px(page.W)
	}
	if column, ok := e.UI.Lookup(startColumn); ok && column.Flex != nil {
		column.Flex.Left = fluidui.Px(startMargin(page.W, bounds.W))
	}
}

func (e *Editor) mountStart() error {
	for _, w := range []*fluidui.Widget{
		{ID: startBack, Kind: fluidui.CustomKind, Paint: func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, e.Theme.Background) }},
		// The page takes the keyboard to scroll, so a screen reader says what it is.
		{ID: startPage, Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: 4, H: 4}, Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Start")}},
		{ID: startList, Parent: startPage, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute}},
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
	if e.bounds.W > 0 && e.startShape() != e.start.built {
		e.start.dirty = true
	}
	if !e.start.dirty {
		return false
	}
	e.start.dirty = false
	e.reportBuild(e.buildStart())
	return true
}

// startPictureSpec is a template's picture, mounted once the page it is on is.
type startPictureSpec struct {
	id       string
	template StartTemplate
	at       fluidui.Rect
}

// startBuilder collects the page's widgets, which are placed by hand in its column.
type startBuilder struct {
	e          *Editor
	rows       []*fluidui.Widget
	pictures   []startPictureSpec
	focus      string  // what has the focus first
	galleryTop float64 // where the templates begin
}

func (b *startBuilder) add(w *fluidui.Widget) *fluidui.Widget {
	w.Parent = startColumn
	b.rows = append(b.rows, w)
	return w
}

// text is a line or a paragraph: a Text wraps to its width unless it is truncated.
func (b *startBuilder) text(id, text string, x, y, w, h, size float64, weight int, tone fluidui.Tone) *fluidui.Widget {
	return b.add(&fluidui.Widget{ID: id, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Tone: tone, Truncate: true, Inert: true, Flex: absolute(x, y, w, h)})
}

func (b *startBuilder) button(id, text string, variant fluidui.Variant, icon lucide.Icon, x, y float64, action func()) *fluidui.Widget {
	width := b.e.naturalWidth(fluidui.ButtonKind, text) + 28
	return b.add(&fluidui.Widget{ID: id, Kind: fluidui.ButtonKind, Text: text, Variant: variant, Icons: fluidui.IconSlots{Leading: icon}, Flex: absolute(x, y, width, startButtonTall), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			action()
		}
	}})
}

func (b *startBuilder) heading(id, text string, x, y float64) {
	b.text(id, text, x, y, 300, 26, 18, 600, fluidui.ToneNone)
}

func (e *Editor) buildStart() error {
	s := e.start
	s.built = e.startShape()
	width := startWidth(e.bounds.W)
	page := e.startPageBounds(e.bounds)
	list := &fluidui.Widget{ID: startList, Parent: startPage, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Width: fluidui.Px(page.W)}}
	column := &fluidui.Widget{ID: startColumn, Parent: startList, Kind: fluidui.FlexKind, Flex: absolute(startMargin(page.W, e.bounds.W), 0, width, 0)}
	b := &startBuilder{e: e}
	defer func() {
		if s.toGallery && b.galleryTop > 0 {
			s.toGallery = false
			e.reportBuild(e.UI.Layout(e.bounds))
			_ = e.UI.ScrollTo(startPage, 0, b.galleryTop-24)
		}
	}()
	y := 32.
	if s.note != "" {
		y = b.banner(y, width) + 32
	}
	if recents := e.startRecents(); len(recents) == 0 {
		y = b.firstRun(y, width)
	} else {
		y = b.returning(y, width, recents)
	}
	y += 40
	list.Flex.Height, column.Flex.Height = fluidui.Px(y), fluidui.Px(y)
	e.widgets[startPage].ContentHeight = y
	if err := e.UI.Replace(list.ID, append([]*fluidui.Widget{list, column}, b.rows...)...); err != nil {
		return err
	}
	for _, p := range b.pictures {
		if err := e.mountStartPicture(p.id, startColumn, p.template, startLook, p.at); err != nil {
			e.Status = p.template.Title + " cannot be shown: " + err.Error()
		}
	}
	if !s.focused && b.focus != "" {
		s.focused = true
		e.reportBuild(e.UI.Layout(e.bounds))
		_ = e.UI.Focus(b.focus)
	}
	return nil
}

// startLook is the look a template is pictured in, and a project starts in unless
// the person chooses another.
const startLook = "borealis"

// banner says why something did not open, above everything, with what can be done
// about it.
func (b *startBuilder) banner(y, width float64) float64 {
	e, s := b.e, b.e.start
	inner := width - 40
	tall := paragraphHeight(s.note, inner, 14)
	b.add(&fluidui.Widget{ID: "editor:start-banner", Kind: fluidui.CustomKind, Inert: true, Flex: absolute(0, y, width, tall+76), Paint: func(r *fluidui.Renderer, at fluidui.Rect) {
		fill, edge := color.NRGBA{255, 246, 222, 255}, color.NRGBA{232, 196, 110, 255}
		if e.Theme.Dark {
			fill, edge = color.NRGBA{58, 46, 20, 255}, color.NRGBA{128, 100, 40, 255}
		}
		r.Fill(at, e.Theme.Corner(fluidui.RadiusMD), fill)
		r.Border(at, e.Theme.Corner(fluidui.RadiusMD), 1, edge)
	}})
	b.add(&fluidui.Widget{ID: "editor:start-note", Kind: fluidui.TextKind, Text: s.note, Size: 14, Weight: 500, Inert: true, Flex: absolute(20, y+16, inner, tall)})
	x, row := 20., y+tall+26
	if project := s.moved; project != "" && s.OnPointAtToolkit != nil {
		w := b.button("editor:start-point", "Point at this toolkit", fluidui.Outline, 0, x, row, func() { s.fixing = project })
		w.Tooltip = "Rewrite the replace line in go.mod for " + s.Toolkit
		x += w.Flex.Width.Value + 8
	}
	w := b.button("editor:start-note-open", "Open another folder…", fluidui.Outline, 0, x, row, e.openFolder)
	x += w.Flex.Width.Value + 8
	dismiss := b.button("editor:start-dismiss", "Dismiss", fluidui.Ghost, 0, 0, row, func() {
		s.note, s.moved = "", ""
		s.dirty = true
	})
	dismiss.Flex.Left = fluidui.Px(width - 20 - dismiss.Flex.Width.Value)
	return y + tall + 76
}

// firstRun is the page for someone with nothing open before: what Constructor is,
// the first thing to do, and everything else below it.
func (b *startBuilder) firstRun(y, width float64) float64 {
	e := b.e
	y += 16
	b.text("editor:start-welcome", "Welcome to Constructor", 0, y, width, 38, 28, 600, fluidui.ToneNone)
	y += 44
	b.text("editor:start-about", "Lay out your app's screens, connect them to Go, and ship it.", 0, y, width, 24, 15, 400, fluidui.ToneMuted)
	y += 40
	x := 0.
	next, label := "", ""
	if e.startTutorials() {
		next, label = e.startNextTutorial()
	}
	if next != "" {
		w := b.button("editor:start-first-tutorial", label, fluidui.Default, lucide.GraduationCap, x, y, func() { e.tour.queued = func() { e.StartTutorial(next) } })
		b.focus = w.ID
		x += w.Flex.Width.Value + 12
	}
	variant := fluidui.Outline
	if next == "" {
		variant = fluidui.Default
	}
	w := b.button("editor:start-new", "New project…", variant, lucide.Plus, x, y, e.newProject)
	if b.focus == "" {
		b.focus = w.ID
	}
	x += w.Flex.Width.Value + 12
	b.button("editor:start-open", "Open folder…", fluidui.Outline, lucide.FolderOpen, x, y, e.openFolder)
	y += startButtonTall
	if next != "" {
		u, _ := tutorialByID(next)
		y += 12
		b.text("editor:start-reassure", fmt.Sprintf("About %d minutes. It uses a practice project, so nothing of yours is touched.", u.minutes), 0, y, width, 20, 13, 400, fluidui.ToneMuted)
		y += 20
	}
	if e.startTutorials() {
		y = b.tutorials(y+startSection, 0, width, !e.startCompact())
	} else if e.start.hidTutorials {
		y = b.tutorialsHidden(y+startSection, 0, width)
	}
	return b.gallery(y+startSection, 0, width)
}

// returning is the page for someone with projects: their work on the left, ready to
// open, and what they could start on the right.
func (b *startBuilder) returning(y, width float64, recents []string) float64 {
	e := b.e
	left := min(340, max(280, width*.3))
	gap := 40.
	right, rx := width-left-gap, left+gap
	ly := y + 8
	w := b.button("editor:start-new", "New project…", fluidui.Default, lucide.Plus, 0, ly, e.newProject)
	open := b.button("editor:start-open", "Open folder…", fluidui.Outline, lucide.FolderOpen, w.Flex.Width.Value+8, ly, e.openFolder)
	if w.Flex.Width.Value+8+open.Flex.Width.Value > left {
		ly += startButtonTall + 8
		open.Flex.Left, open.Flex.Top = fluidui.Px(0), fluidui.Px(ly)
	}
	ly += startButtonTall + 32
	b.heading("editor:start-recent-title", "Recent projects", 0, ly)
	ly += 36
	for i, path := range recents {
		b.recent(i, path, ly, left)
		ly += startRecentTall + 2
		if i == 0 {
			b.focus = fmt.Sprintf("editor:start-recent:%d", i)
		}
	}
	ry := y + 8
	if r := &e.tour.record; e.startTutorials() && e.tour.resumable() {
		if u, ok := tutorialByID(r.Tutorial); ok {
			ry = b.inProgress(u, ry, rx, right) + 28
		}
	}
	ry = b.gallery(ry, rx, right)
	if e.startTutorials() {
		ry = b.tutorials(ry+startSection, rx, right, false)
	} else if e.start.hidTutorials {
		ry = b.tutorialsHidden(ry+startSection, rx, right)
	}
	return max(ly, ry)
}

// recent is a project as a row: its name and when it was last changed, and where it is.
func (b *startBuilder) recent(i int, path string, y, width float64) {
	e := b.e
	_, err := os.Stat(path)
	missing := err != nil
	name := recentName(path)
	label := name
	row := b.add(&fluidui.Widget{ID: fmt.Sprintf("editor:start-recent:%d", i), Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Disabled: missing,
		Accessibility: &fluidui.AccessibilityOptions{Label: &label, Description: path}, Flex: absolute(0, y, width, startRecentTall), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.start.opening = path
			}
		}})
	where, when := shortPath(path), lastChanged(path)
	tone := fluidui.ToneNone
	if missing {
		where, when, tone = "Not found", "", fluidui.ToneMuted
		row.Tooltip = path + " is missing"
	}
	dateWidth := 0.
	if when != "" {
		dateWidth = 96
		b.add(&fluidui.Widget{ID: fmt.Sprintf("editor:start-recent-when:%d", i), Kind: fluidui.TextKind, Text: when, Size: 12, Tone: fluidui.ToneMuted, Truncate: true, Inert: true, TextAlign: fluidui.TextAlignEnd, Flex: absolute(width-12-dateWidth, y+9, dateWidth, 18)})
	}
	b.text(fmt.Sprintf("editor:start-recent-name:%d", i), name, 12, y+8, width-24-dateWidth-8, 20, 14, 600, tone)
	pathWidth := width - 24
	if missing {
		pathWidth -= 84
		b.add(&fluidui.Widget{ID: fmt.Sprintf("editor:start-remove:%d", i), Kind: fluidui.ButtonKind, Text: "Remove", Size: 12, Variant: fluidui.Outline, Flex: absolute(width-84, y+13, 72, 28), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.forgetProject(path)
			}
		}})
	}
	b.text(fmt.Sprintf("editor:start-recent-path:%d", i), where, 12, y+30, pathWidth, 18, 12, 400, fluidui.ToneMuted)
}

// recentName is what a recent project is called: its folder, or a view's own name.
func recentName(path string) string {
	name := filepath.Base(path)
	switch {
	case name == "constructor.json":
		return filepath.Base(filepath.Dir(path))
	case viewdoc.IsViewFile(path):
		return strings.TrimSuffix(name, ".view.json")
	}
	return name
}

// inProgress is the tutorial left part way, and the way back into it.
func (b *startBuilder) inProgress(u tutorial, y, x, width float64) float64 {
	e := b.e
	step := e.tour.index(e.tour.record.Step) + 1
	text := fmt.Sprintf("In progress: %s, %d of %d", u.title, max(1, step), len(u.steps))
	b.add(&fluidui.Widget{ID: "editor:start-progress-back", Kind: fluidui.CustomKind, Inert: true, Flex: absolute(x, y, width, 52), Paint: func(r *fluidui.Renderer, at fluidui.Rect) {
		r.Fill(at, e.Theme.Corner(fluidui.RadiusMD), e.Theme.Muted)
	}})
	b.text("editor:start-progress", text, x+16, y+15, width-160, 22, 14, 500, fluidui.ToneNone)
	w := b.button("editor:start-tour", "Continue", fluidui.Outline, lucide.GraduationCap, 0, y+8, func() { e.tour.queued = func() { e.StartTutorial(u.id) } })
	w.Flex.Left = fluidui.Px(x + width - 10 - w.Flex.Width.Value)
	return y + 52
}

// tutorials are numbered cards in reading order, or a list where there is no room
// for cards. A tutorial is something to do, not a document to pick, so it has no
// picture.
func (b *startBuilder) tutorials(y, x, width float64, cards bool) float64 {
	e := b.e
	b.heading("editor:start-tutorial-title", "Tutorials", x, y)
	hide := b.button("editor:start-hide-tutorials", "Hide", fluidui.Ghost, lucide.EyeOff, 0, y-4, func() { e.hideStartTutorials(true) })
	hide.Flex.Left = fluidui.Px(x + width - hide.Flex.Width.Value)
	hide.Tooltip = "Take the tutorials off the Start screen. Settings brings them back"
	summary := width - hide.Flex.Width.Value - 12
	b.add(&fluidui.Widget{ID: "editor:start-tutorial-summary", Kind: fluidui.TextKind, Text: e.tutorialsSummary(), Size: 13, Tone: fluidui.ToneMuted, Truncate: true, Inert: true, TextAlign: fluidui.TextAlignEnd, Flex: absolute(x+summary-300, y+4, 300, 20)})
	y += 38
	if !cards {
		half := (width - startGap) / 2
		rows := (len(tutorials) + 1) / 2
		for i, u := range tutorials {
			column, row := i/rows, i%rows
			b.tutorialRow(i, u, x+float64(column)*(half+startGap), y+float64(row)*(startRowTall+2), half)
		}
		return y + float64(rows)*(startRowTall+2)
	}
	columns := 3
	if width < 760 {
		columns = 2
	}
	cardWidth := (width - float64(columns-1)*startGap) / float64(columns)
	for i, u := range tutorials {
		column, row := i%columns, i/columns
		b.tutorialCard(i, u, x+float64(column)*(cardWidth+startGap), y+float64(row)*(startTutorialTall+startGap), cardWidth)
	}
	rows := (len(tutorials) + columns - 1) / columns
	return y + float64(rows)*(startTutorialTall+startGap) - startGap
}

// tutorialState is what starting a tutorial would do, as its card says it.
func (e *Editor) tutorialState(u tutorial) (string, bool) {
	r := &e.tour.record
	switch {
	case r.running() && r.Tutorial == u.id && folderThere(r.Project):
		return fmt.Sprintf("Continue, step %d of %d", max(1, e.tour.index(r.Step)+1), len(u.steps)), false
	case e.tour.done(u.id):
		return "Done · start again", true
	}
	return fmt.Sprintf("About %d minutes", u.minutes), false
}

func (b *startBuilder) tutorialCard(i int, u tutorial, x, y, width float64) {
	e := b.e
	state, done := e.tutorialState(u)
	label := fmt.Sprintf("%d. %s", i+1, u.title)
	b.add(&fluidui.Widget{ID: "editor:start-tutorial:" + u.id, Kind: fluidui.ButtonKind, Variant: fluidui.Outline,
		Accessibility: &fluidui.AccessibilityOptions{Label: &label, Description: u.summary + " " + state}, Flex: absolute(x, y, width, startTutorialTall), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.tour.queued = func() { e.StartTutorial(u.id) }
			}
		}})
	number := b.text("editor:start-tutorial-number:"+u.id, fmt.Sprint(i+1), x+18, y+14, 24, 26, 20, 600, fluidui.ToneMuted)
	if done {
		number.Text, number.Icons = "", fluidui.IconSlots{}
		b.add(&fluidui.Widget{ID: "editor:start-tutorial-done:" + u.id, Kind: fluidui.CustomKind, Inert: true, Flex: absolute(x+16, y+16, 20, 20), Paint: func(r *fluidui.Renderer, at fluidui.Rect) {
			r.DrawIconLabel(at, "", fluidui.IconSlots{Leading: lucide.CircleCheck}, fluidui.TextProps{Size: 16}, e.Theme.MutedForeground)
		}})
	}
	inner := width - 48 - 16
	b.text("editor:start-tutorial-name:"+u.id, u.title, x+48, y+16, inner, 22, 15, 600, fluidui.ToneNone)
	about := b.text("editor:start-tutorial-about:"+u.id, u.summary, x+48, y+42, inner, 40, 13, 400, fluidui.ToneMuted)
	about.Truncate = false
	b.text("editor:start-tutorial-state:"+u.id, state, x+48, y+startTutorialTall-30, inner, 18, 12, 500, fluidui.ToneMuted)
}

func (b *startBuilder) tutorialRow(i int, u tutorial, x, y, width float64) {
	e := b.e
	state, done := e.tutorialState(u)
	short := fmt.Sprintf("%d min", u.minutes)
	icon := lucide.Icon(0)
	if done {
		short, icon = "Done", lucide.CircleCheck
	}
	if strings.HasPrefix(state, "Continue") {
		short = "Continue"
	}
	b.add(&fluidui.Widget{ID: "editor:start-tutorial:" + u.id, Kind: fluidui.ButtonKind, Text: fmt.Sprintf("%d   %s", i+1, u.title), Size: 13, Variant: fluidui.Ghost, LabelStart: true, Tooltip: u.summary,
		Icons: fluidui.IconSlots{Trailing: icon}, Flex: absolute(x, y, width, startRowTall), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.tour.queued = func() { e.StartTutorial(u.id) }
			}
		}})
	if !done {
		b.add(&fluidui.Widget{ID: "editor:start-tutorial-state:" + u.id, Kind: fluidui.TextKind, Text: short, Size: 12, Tone: fluidui.ToneMuted, Truncate: true, Inert: true, TextAlign: fluidui.TextAlignEnd, Flex: absolute(x+width-100, y+8, 88, 18)})
	}
}

// gallery is the templates, a tab at a time, each a picture with its name under it.
// A click opens the New project dialog with it chosen.
func (b *startBuilder) gallery(y, x, width float64) float64 {
	e, s := b.e, b.e.start
	b.galleryTop = y
	b.heading("editor:start-template-title", "Templates", x, y)
	tx := x + 116
	for _, tab := range startTabs {
		if !slices.ContainsFunc(s.Templates, func(t StartTemplate) bool { return !t.Tutorial && tab.belongs(t) }) {
			continue
		}
		variant := fluidui.Ghost
		if s.tab == tab.tab {
			variant = fluidui.Secondary
		}
		chosen := tab.tab
		w := b.add(&fluidui.Widget{ID: "editor:start-tab:" + tab.id, Kind: fluidui.ButtonKind, Text: tab.label, Size: 13, Variant: variant, Checked: s.tab == tab.tab, Flex: absolute(tx, y-4, e.naturalWidth(fluidui.ButtonKind, tab.label)+12, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click && s.tab != chosen {
				s.tab, s.dirty = chosen, true
			}
		}})
		tx += w.Flex.Width.Value + 4
	}
	y += 42
	columns := max(2, int((width+startGap)/(200+startGap)))
	cardWidth := (width - float64(columns-1)*startGap) / float64(columns)
	picture := (cardWidth - 2) * 10 / 16
	cardTall := picture + 2 + 54 + 16 // the description has two lines
	shown := 0
	for i, template := range s.Templates {
		if template.Tutorial || !startTabs[s.tab].belongs(template) {
			continue
		}
		column, row := shown%columns, shown/columns
		cx, cy := x+float64(column)*(cardWidth+startGap), y+float64(row)*(cardTall+startGap)
		shown++
		title := template.Title
		b.add(&fluidui.Widget{ID: "editor:start-template:" + template.Name, Kind: fluidui.ButtonKind, Variant: fluidui.Outline,
			Accessibility: &fluidui.AccessibilityOptions{Label: &title, Description: template.Description}, Tooltip: template.Description, Flex: absolute(cx, cy, cardWidth, cardTall), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					s.selected = i
					e.showNewProjectDialog()
				}
			}})
		b.pictures = append(b.pictures, startPictureSpec{id: "editor:start-picture:" + template.Name, template: template, at: fluidui.Rect{X: cx + 1, Y: cy + 1, W: cardWidth - 2, H: picture}})
		b.text("editor:start-template-name:"+template.Name, template.Title, cx+12, cy+picture+10, cardWidth-24, 20, 14, 600, fluidui.ToneNone)
		about := b.text("editor:start-template-about:"+template.Name, firstSentence(template.Description), cx+12, cy+picture+31, cardWidth-24, 34, 12, 400, fluidui.ToneMuted)
		about.Truncate = false
	}
	rows := (shown + columns - 1) / columns
	return y + float64(rows)*(cardTall+startGap) - startGap
}

// tutorialsHidden is what is left of the tutorials just after they are hidden: where
// they went, and a way to change one's mind.
func (b *startBuilder) tutorialsHidden(y, x, width float64) float64 {
	e := b.e
	text := "Tutorials hidden. Turn them back on in Settings, or choose Tutorials… from the menu."
	undo := b.button("editor:start-show-tutorials", "Undo", fluidui.Outline, 0, 0, y, func() { e.hideStartTutorials(false) })
	undo.Flex.Left = fluidui.Px(x + width - undo.Flex.Width.Value)
	b.text("editor:start-tutorials-hidden", text, x, y+8, width-undo.Flex.Width.Value-12, 20, 13, 400, fluidui.ToneMuted)
	return y + startButtonTall
}

// hideStartTutorials takes the tutorials off the Start screen, or puts them back, and
// keeps the choice.
func (e *Editor) hideStartTutorials(hide bool) {
	e.changeSettings(func(s *Settings) { s.HideTutorials = hide })
	if e.start != nil {
		e.start.hidTutorials = hide
		e.start.dirty = true
	}
}

// startTutorials is whether the Start screen shows the tutorials: when there are
// any, and the person has not hidden them.
func (e *Editor) startTutorials() bool {
	return e.tutorialsAvailable() && !e.settings.HideTutorials
}

// tutorialsAvailable is a session that can make a practice project.
func (e *Editor) tutorialsAvailable() bool {
	return e.OnTourProject != nil && slices.ContainsFunc(e.start.Templates, func(t StartTemplate) bool { return t.Tutorial })
}

// startNextTutorial is the tutorial the welcome offers, and what its button says: the
// one under way, or the first not done. It is empty once they all are.
func (e *Editor) startNextTutorial() (string, string) {
	if !e.tutorialsAvailable() {
		return "", ""
	}
	if r := &e.tour.record; e.tour.resumable() {
		if u, ok := tutorialByID(r.Tutorial); ok {
			return u.id, "Continue: " + u.title
		}
	}
	for i, u := range tutorials {
		if !e.tour.done(u.id) {
			if i == 0 {
				return u.id, "Start the first tutorial"
			}
			return u.id, "Start the next tutorial"
		}
	}
	return "", ""
}

// tutorialsSummary is how many there are and how long they take, or how far through
// them the person is.
func (e *Editor) tutorialsSummary() string {
	done := 0
	minutes := 0
	for _, u := range tutorials {
		minutes += u.minutes
		if e.tour.done(u.id) {
			done++
		}
	}
	if done > 0 {
		return fmt.Sprintf("%d of %d done", done, len(tutorials))
	}
	count := fmt.Sprint(len(tutorials))
	if words := []string{"", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}; len(tutorials) < len(words) {
		count = words[len(tutorials)]
	}
	return fmt.Sprintf("%s tutorials, about %d minutes", count, minutes)
}

// firstStarter is the template New project… starts from: the first of the starters.
func (e *Editor) firstStarter() int {
	for i, t := range e.start.Templates {
		if !t.Tutorial && startTabs[startersTab].belongs(t) {
			return i
		}
	}
	return 0
}

func (e *Editor) newProject() {
	e.start.selected = e.firstStarter()
	e.showNewProjectDialog()
}

func (e *Editor) openFolder() {
	e.showFolderDialog(e.start.Folder, func(path string) { e.start.opening = path })
}

// shortPath is a path as the person would write it, from their home folder.
func shortPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if relative, err := filepath.Rel(home, path); err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return filepath.Join("~", relative)
	}
	return path
}

// lastChanged is when a project's views last changed, as a date to read at a glance.
func lastChanged(path string) string {
	newest := time.Time{}
	if info, err := os.Stat(path); err == nil {
		newest = info.ModTime()
	}
	if views, err := os.ReadDir(filepath.Join(path, "views")); err == nil {
		for _, view := range views {
			if info, err := view.Info(); err == nil && info.ModTime().After(newest) {
				newest = info.ModTime()
			}
		}
	}
	if newest.IsZero() {
		return ""
	}
	return dayName(newest, time.Now())
}

func dayName(when, now time.Time) string {
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()) }
	switch days := int(day(now).Sub(day(when)).Hours() / 24); {
	case days <= 0:
		return "Today"
	case days == 1:
		return "Yesterday"
	}
	if when.Year() != now.Year() {
		return when.Format("2 January 2006")
	}
	return when.Format("2 January")
}

// paragraphHeight estimates wrapped text before a renderer exists to measure it,
// erring tall so nothing below is covered.
func paragraphHeight(text string, width, size float64) float64 {
	perLine := max(1, int(width/(size*.48)))
	lines := len([]rune(text))/perLine + 2
	return float64(lines) * size * paragraphLeading
}

const paragraphLeading = 1.5

// paragraph paints wrapped text, for a widget that draws more than its text.
func (e *Editor) paragraph(text string, size float64, weight int, ink func() color.NRGBA) func(*fluidui.Renderer, fluidui.Rect) {
	return func(r *fluidui.Renderer, b fluidui.Rect) {
		line := size * paragraphLeading
		for i, part := range r.WrapText(text, b.W, size, weight) {
			r.Text(fluidui.Rect{X: b.X, Y: b.Y + float64(i)*line, W: b.W, H: line}, part, size, weight, ink(), false)
		}
	}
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

// startRecents are the person's own projects. A tutorial's practice project is the
// tutorial's, and is reached through it: listed here, one tutorial would turn the
// page for someone new into the page for someone with work of their own.
func (e *Editor) startRecents() []string {
	var recents []string
	for _, path := range e.RecentProjects {
		entry := recentEntry(path)
		if slices.Contains(recents, entry) || e.isPreviewCopy(entry) || recentFolderGone(entry) || practiceProject(entry) {
			continue
		}
		recents = append(recents, entry)
	}
	return recents
}

// practiceProject is a project in the folder that tutorials make theirs in.
func practiceProject(path string) bool {
	return filepath.Base(filepath.Dir(path)) == tutorialFolder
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
