package constructor

import (
	"errors"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	codeBack    = "code:background"
	codeTitle   = "code:title"
	codeSource  = "code:source"
	codeFile    = "code:file"
	codeOpen    = "code:open"
	codeMessage = "code:message"

	codeHeaderHeight  = 42
	codeMessageHeight = 44
	codeIndent        = "    "
	// codeMessageVerb names the panel's message, which is itself pressed.
	codeMessageVerb = "this message"
)

// errCodeChanged means the panel's file is no longer the one it read.
var errCodeChanged = errors.New("the file changed on disk")

const doesNotCompile = "Does not compile: "

// codePlace finds where a compiler or a refused save points.
var codePlace = regexp.MustCompile(`([^\s:·]+\.go):(\d+)(?::\d+)?`)

// codeState is what the editor holds for changing Go: the popover being opened or
// shown, what is open in the code panel, and results on their way back.
type codeState struct {
	// e is the editor whose code this is, which its methods reach through it.
	e              *Editor
	pending, quick *quickBind
	written        string // what Status should say once a popover has closed
	panel          *codePanel
	checks         chan codeCheck
	opens          chan codeOpened
	generation     int
	uses           map[string]MemberUse // the latest answer about the view in usesFor
	usesFor        string
	usesAsked      int
	usesAnswered   int
	usesAnswers    chan codeUses
	conflict       bool   // the disk dialog is about the panel, not the view
	stamp          string // the project's Go files at the last look
	moveTo         string // the file chosen in the Files panel
	completion     completionState
	diagnostics    diagnosticState // what gopls finds as the code is typed
	find           findState
	tree           fileTree // the Files panel
	// tabs are the open documents, active the one showing; tabIDs are their widgets.
	// askedLine says the opening asked for a line, which an open tab goes to.
	tabs      []*codeTab
	active    int
	tabIDs    []string
	askedLine bool
}

// codePanel is one method, or a whole file when file is set. Either way method says
// where the text came from and which version of the file it is.
type codePanel struct {
	view, name string
	target     string // what names the file to GoCode
	file       bool
	method     MethodCode
	shown      string          // the text as the field first showed it
	warned     string          // what was warned about, which doing it again discards
	away       *SourceLocation // where the message was leaving for
	jumps      int             // how many of the message's places have been visited
	// plain is a text file that is not Go, which the Go tooling leaves alone; tabs
	// says it was indented with tabs. image is a picture, shown and not edited.
	plain, tabs bool
	image       *fluidui.Bitmap
	imageInfo   string
}

type codeCheck struct {
	generation int
	err        error
	saved      bool
}

type codeUses struct {
	asked int
	uses  []MemberUse
	err   error
}

type codeOpened struct {
	location SourceLocation
	atLine   bool // the editor was able to go to the line
	err      error
}

func (p *codePanel) title() string {
	if p.image != nil {
		return filepath.Base(p.method.File) + " · " + p.imageInfo
	}
	if p.file {
		return filepath.Base(p.method.File)
	}
	return p.name + " · " + filepath.Base(p.method.File)
}

// firstLine is the file's number for the panel's first line.
func (p *codePanel) firstLine() int {
	if p.file {
		return 1
	}
	return p.method.Line
}

// tick does the work that must wait for the UI to be between events.
func (cs *codeState) tick() bool {
	e := cs.e
	changed := false
	// Text that has not been saved outlives its view: Save still reaches the file.
	if panel := cs.panel; panel != nil && panel.view != e.Path && !cs.dirty() && len(cs.dirtyTabs()) == 0 {
		cs.closeAll()
		changed = true
	}
	if q := cs.pending; q != nil {
		cs.pending = nil
		if err := e.openQuick(q); err != nil {
			e.Status = err.Error()
		}
		changed = true
	}
	changed = cs.tickFile() || changed
	changed = e.tickCompletion() || changed
	changed = e.syncFilesTree() || changed
	changed = cs.tickDiagnostics() || changed
	changed = e.syncProblems() || changed
	changed = e.expandPastedTabs() || changed
	changed = e.syncFind(false) || changed
	if e.goCode() && cs.usesFor != e.Path {
		cs.askUses()
	}
	changed = cs.receiveUses() || changed
	select {
	case check := <-cs.checks:
		if check.generation == cs.generation {
			e.showCheck(check)
			changed = true
		}
	default:
	}
	select {
	case opened := <-cs.opens:
		e.showOpened(opened)
		changed = true
	default:
	}
	return e.followHistory() || changed
}

func (e *Editor) showCheck(check codeCheck) {
	e.console.endRecheck()
	name := "the project"
	panel := e.code.panel
	if panel != nil {
		name = panel.title()
	}
	if check.err != nil {
		if panel != nil && e.checkAnswers() {
			e.setCodeMessage(doesNotCompile + check.err.Error())
		}
		if check.saved {
			e.Status = "Saved, but it does not compile yet"
		}
		e.console.compileStillFails(check.err)
		return
	}
	if panel != nil && e.checkAnswers() {
		e.setCodeMessage("")
	}
	e.console.compileFixed()
	if check.saved {
		e.Status = "Saved " + name + " · compiles"
	} else {
		e.Status = name + " compiles"
	}
}

// checkAnswers reports whether the panel's message is one a compile can replace: nothing,
// or a problem in the code. A check runs for seconds, and says nothing about what
// happened meanwhile, such as the file changing on disk under unsaved text.
func (e *Editor) checkAnswers() bool {
	text := e.codeMessageText()
	return text == "" || strings.HasPrefix(text, doesNotCompile) || codePlace.MatchString(text)
}

// startCheck compiles off the UI goroutine. Only the latest answer is shown.
func (cs *codeState) startCheck(saved bool) {
	e := cs.e
	if cs.checks == nil {
		cs.checks = make(chan codeCheck, 4)
	}
	cs.generation++
	generation, path, code, checks := cs.generation, e.Path, e.Code, cs.checks
	e.console.recheckCompile()
	go func() { checks <- codeCheck{generation, code.Check(path), saved} }()
}

// openCode shows an action's method beside the design. A file with a syntax error
// has no methods to find, so it opens whole and says what is wrong.
func (e *Editor) openCode(name string) {
	if !e.goCode() {
		return
	}
	if panel := e.code.panel; panel != nil && !panel.file && panel.name == name && e.code.dirty() {
		e.report(e.UI.Focus(codeSource))
		return
	}
	method, err := e.Code.ReadMethod(e.Path, name)
	if err != nil {
		file, fileErr := e.Code.ReadFile(e.Path, name)
		if fileErr != nil || file.Problem == "" {
			e.Status = err.Error()
			return
		}
		e.showFile(name, file, 0, "Edit code")
		return
	}
	e.code.mountPanel(&codePanel{view: e.Path, name: name, target: name, method: method, shown: shownSource(method.Source)}, firstBodyPosition(shownSource(method.Source)))
	e.Status = fmt.Sprintf("%s · %s:%d", name, filepath.Base(method.File), method.Line)
}

// openFile shows a whole file in the panel, with the caret at line or, without
// one, at whatever target names.
func (e *Editor) openFile(target string, line int) { e.moveToFile(target, line, "Edit file") }

// moveToFile is openFile for the control named by verb, which unsaved text sends the
// person back to.
func (e *Editor) moveToFile(target string, line int, verb string) {
	if !e.goCode() {
		return
	}
	file, err := e.Code.ReadFile(e.Path, target)
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.code.askedLine = line > 0
	defer func() { e.code.askedLine = false }()
	e.showFile(target, file, line, verb)
}

func (e *Editor) showFile(target string, file FileCode, line int, verb string) {
	if line == 0 {
		line = file.Line
	}
	shown := shownSource(file.Source)
	e.code.mountPanel(&codePanel{view: e.Path, target: target, file: true, method: file.MethodCode, shown: shown}, linePosition(shown, line))
	if file.Problem != "" {
		e.setCodeMessage(file.Problem)
		return
	}
	e.Status = fmt.Sprintf("%s:%d", filepath.Base(file.File), line)
}

// editWholeFile is the panel's Edit file: it shows the file around the method,
// carrying along any text not yet saved, so widening the view loses nothing even
// when that text cannot be saved as a method.
func (e *Editor) editWholeFile(line int) {
	panel := e.code.panel
	if panel == nil || panel.file {
		e.openFile(e.modelName(), line)
		return
	}
	file, err := e.Code.ReadFile(panel.view, panel.target)
	if err != nil {
		e.setCodeMessage(err.Error())
		return
	}
	source := e.widgets[codeSource]
	base, method := shownSource(file.Source), shownSource(panel.method.Source)
	text, at := base, linePosition(base, panel.method.Line)
	switch start := strings.Index(base, method); {
	case start >= 0:
		_, caret, _ := e.UI.Selection(codeSource)
		text = base[:start] + source.Text + base[start+len(method):]
		at = utf8.RuneCountInString(base[:start]) + caret
	case e.code.dirty():
		e.setCodeMessage("The method changed on disk: Save asks which version to keep.")
		return
	}
	if line > 0 {
		at = linePosition(text, line)
	}
	panel.file, panel.method, panel.shown, panel.warned = true, file.MethodCode, base, ""
	source.Text, source.LineNumberStart = text, 0
	e.debug.syncCodeMarks()
	e.widgets[codeFile].Hidden = true
	e.widgets[codeTitle].Text = panel.title()
	e.resizeContents()
	e.geometryDirty = true
	e.report(e.UI.Focus(codeSource))
	e.report(e.UI.SetSelection(codeSource, at, at))
	e.Status = panel.title()
	e.setCodeMessage(file.Problem)
}

// mountPanel shows a document: in its tab if it is open, otherwise in a new one. An open
// tab with unsaved text keeps it; one without takes what was just read. A method that
// was only being looked at gives its tab to what comes next.
func (cs *codeState) mountPanel(panel *codePanel, caret int) {
	e := cs.e
	cs.stash()
	i := cs.tabIndex(panel.key())
	switch current := cs.activeTabAt(); {
	case i >= 0:
		t := cs.tabs[i]
		if !t.dirty() {
			if !cs.askedLine && t.panel.shown == panel.shown {
				caret = t.caret
			}
			t.panel, t.text = panel, panel.shown
		} else if !cs.askedLine {
			caret = t.caret
		}
	case current != nil && !current.panel.file && !current.dirty():
		i = cs.active
		cs.tabs[i] = &codeTab{panel: panel, text: panel.shown}
	default:
		i = min(cs.active+1, len(cs.tabs))
		if len(cs.tabs) == 0 {
			i = 0
		}
		cs.tabs = append(cs.tabs[:i], append([]*codeTab{{panel: panel, text: panel.shown}}, cs.tabs[i:]...)...)
	}
	e.showTab(i, caret)
}

// activeTabAt is the tab that was showing, even once its parts are down.
func (cs *codeState) activeTabAt() *codeTab {
	if cs.active < 0 || cs.active >= len(cs.tabs) {
		return nil
	}
	return cs.tabs[cs.active]
}

func (e *Editor) mountCode() error {
	panel := e.code.panel
	host := e.Workspace.ContentID(codePanelID)
	button := func(id, text string, variant fluidui.Variant, action func()) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: host, Kind: fluidui.ButtonKind, Text: text, Variant: variant, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}
	}
	source := &fluidui.Widget{ID: codeSource, Parent: host, Kind: fluidui.TextareaKind, Text: panel.shown, FontFamily: fluidui.MonospaceFont, Syntax: syntaxFor(panel.method.File), LineNumbers: true, Hidden: panel.image != nil, OnEvent: func(ev fluidui.Event) {
		if line, ok := ev.Value.(int); ok && ev.Type == fluidui.GutterClick {
			e.debug.toggleBreakpoint(line)
			return
		}
		if line, ok := ev.Value.(int); ok && ev.Type == fluidui.GutterMenu {
			e.debug.editBreakpoint(line)
			return
		}
		if ev.Type == fluidui.Change {
			if !e.code.find.replacing {
				e.sourceEdited()
			}
			e.syncFind(false)
		}
	}}
	if !panel.file {
		source.LineNumberStart = panel.method.Line
	}
	if !panel.plain && panel.image == nil {
		source.LineMarks = map[int]fluidui.LineMark{} // room, and clicks, for breakpoints
	}
	edit := button(codeFile, "Edit file", fluidui.Outline, func() { e.editWholeFile(0) })
	edit.Hidden = panel.file
	message := button(codeMessage, "", fluidui.Ghost, e.code.visitProblem)
	message.PaintControl = e.paintCodeMessage
	message.Hidden = true
	widgets := []*fluidui.Widget{
		e.codeBackWidget(host),
		{ID: codeTitle, Parent: host, Kind: fluidui.TextKind, Text: panel.title(), Size: 13, Weight: 600},
		edit,
		button(codeOpen, "Open in system editor", fluidui.Outline, func() {
			if e.code.panel != nil {
				e.code.openInEditor(e.caretLocation())
			}
		}),
	}
	// The file's own commands are icons in the panel's header, after its tabs.
	if header := e.codeHeader(); header != "" {
		for order, id := range []string{codeFile, codeOpen, codeInstall} {
			for _, w := range widgets {
				if w.ID == id {
					e.headerButton(w, header, 2000+order)
				}
			}
		}
	}
	widgets = append(widgets, e.findBar(host)...)
	widgets = append(widgets,
		source,
		message,
		button(codeInstall, "Install gopls", fluidui.Outline, e.installCompletion),
		&fluidui.Widget{ID: codeImage, Parent: host, Kind: fluidui.CustomKind, Hidden: panel.image == nil, Paint: e.paintCodeImage},
		&fluidui.Widget{ID: codeHoverValue, Parent: host, Kind: fluidui.CustomKind, Hidden: true, Paint: e.debug.paintHoverValue},
		&fluidui.Widget{ID: codeCompletions, Parent: host, Kind: fluidui.CustomKind, Hidden: true, Paint: e.paintCompletions, OnPointer: e.pressCompletion},
	)
	e.code.find.stale = true // the matches are of another text
	for _, w := range widgets {
		if err := e.add(w); err != nil {
			return err
		}
	}
	e.resizeContents()
	e.geometryDirty = true
	e.debug.syncCodeMarks()
	if panel.image != nil {
		return nil
	}
	return e.UI.Focus(codeSource)
}

// caretLocation is the line of the file the caret is on.
func (e *Editor) caretLocation() SourceLocation {
	panel := e.code.panel
	_, caret, _ := e.UI.Selection(codeSource)
	runes := []rune(e.widgets[codeSource].Text)
	line := strings.Count(string(runes[:min(caret, len(runes))]), "\n")
	return SourceLocation{File: panel.method.File, Line: panel.firstLine() + line}
}

// firstBodyPosition is the rune position just inside the body, where typing goes
// ahead of the stub's return.
func firstBodyPosition(source string) int {
	start := strings.LastIndex(source, "\nfunc ") + 1
	open := strings.Index(source[start:], "{\n")
	if open < 0 {
		return utf8.RuneCountInString(source)
	}
	at := start + open + 2
	at += len(source[at:]) - len(strings.TrimLeft(source[at:], "\t "))
	return utf8.RuneCountInString(source[:at])
}

// lineOffset is the byte offset where a 1-based line starts.
func lineOffset(source string, line int) int {
	at := 0
	for ; line > 1; line-- {
		next := strings.IndexByte(source[at:], '\n')
		if next < 0 {
			return len(source)
		}
		at += next + 1
	}
	return at
}

// linePosition is the rune position of a line, inside the body when the line starts
// a function.
func linePosition(source string, line int) int {
	at := lineOffset(source, line)
	if strings.HasPrefix(source[at:], "func ") {
		if open := strings.Index(source[at:], "{\n"); open >= 0 {
			at += open + 2
			at += len(source[at:]) - len(strings.TrimLeft(source[at:], "\t "))
		}
	}
	return utf8.RuneCountInString(source[:at])
}

// layoutCode fits the editor to its panel. The panel's host positions its children by
// their bounds, which are kept up to date here rather than through flex.
func (e *Editor) layoutCode(b fluidui.Rect) {
	if e.code.panel == nil {
		return
	}
	const gap, inset, headerTop = 8, 10, 6
	place := func(id string, x, y, width, height float64) {
		if w := e.widgets[id]; w != nil {
			w.Bounds = fluidui.Rect{X: x, Y: y, W: max(0, width), H: max(0, height)}
		}
	}
	place(codeBack, 0, 0, b.W, b.H)
	x := b.W - inset
	e.widgets[codeInstall].Hidden = !e.code.completion.missing
	header := codeHeaderHeight
	if e.codeHeader() != "" {
		header = 4 // the header is the panel's strip
	}
	for _, id := range []string{codeOpen, codeInstall, codeFile} {
		if e.widgets[id].Hidden || e.widgets[id].Parent != e.Workspace.ContentID(codePanelID) {
			continue
		}
		width := e.buttonWidth(e.widgets[id].Text)
		x -= width
		place(id, x, headerTop, width, 30)
		x -= gap
	}
	e.widgets[codeTitle].Text = e.code.panel.title()
	e.widgets[codeTitle].Hidden = true // the tabs name what shows
	place(codeTitle, inset+4, 11, x-inset-4, 20)
	if e.codeHeader() == "" {
		e.code.layoutTabs(inset, x)
	}
	top := float64(header) + e.layoutFind(b, float64(header))
	area := b.H - top - inset
	if e.codeMessageText() != "" {
		area -= codeMessageHeight
	}
	place(codeSource, inset, top, b.W-2*inset, area)
	place(codeImage, inset, top, b.W-2*inset, area)
	// A picture shows in place of the text, whatever showed the panel's parts again.
	e.widgets[codeSource].Hidden, e.widgets[codeImage].Hidden = e.code.panel.image != nil, e.code.panel.image == nil
	place(codeMessage, inset, top+area, b.W-2*inset, b.H-top-area)
}

// codeBackWidget is the panel's background, which lays the panel's parts out to the panel
// in the same layout pass that sizes it: dragging a divider, the text and its scrollbar
// keep to the panel's edge rather than following it a frame behind.
func (e *Editor) codeBackWidget(host string) *fluidui.Widget {
	back := &fluidui.Widget{ID: codeBack, Parent: host, Kind: fluidui.CustomKind, Paint: paintCodeBackground}
	return fluidui.Element{Widget: back}.WithBeforeLayout(func(*fluidui.UI, *fluidui.Widget) {
		if e.Workspace == nil {
			return
		}
		if b, ok := e.Workspace.ContentBounds(codePanelID); ok {
			e.layoutCode(b)
		}
	}).Widget
}

func paintCodeBackground(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 0, r.Theme.Background)
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
}

func (e *Editor) codeMessageText() string {
	if w := e.widgets[codeMessage]; w != nil {
		return w.Text
	}
	return ""
}

func (e *Editor) setCodeMessage(text string) {
	if w := e.widgets[codeMessage]; w != nil && w.Text != text {
		w.Text = text
		w.Hidden = text == ""
		if e.code.panel != nil {
			e.code.panel.jumps = 0
		}
		e.resizeContents()
		e.geometryDirty = true
	}
	if text != "" {
		e.Status = text
	}
}

// paintCodeMessage shows that a message naming a line can be followed there.
func (e *Editor) paintCodeMessage(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	const size, weight, lineHeight = 11, 500, 16
	b := w.Bounds
	if state.Hovered && codePlace.MatchString(w.Text) {
		r.Fill(b, e.Theme.Corner(fluidui.RadiusMD), mixedTint(e.Theme.Destructive, e.Theme.Card))
	}
	lines := r.WrapText(w.Text, b.W, size, weight)
	for i, line := range lines[:min(len(lines), 2)] {
		r.Text(fluidui.Rect{X: b.X, Y: b.Y + 6 + float64(i)*lineHeight, W: b.W, H: lineHeight}, line, size, weight, r.Theme.Destructive, false)
	}
	return true
}

// visitProblem goes to the place the message names. A message naming several goes
// to the next each time.
func (cs *codeState) visitProblem() {
	e := cs.e
	panel := cs.panel
	if panel == nil {
		return
	}
	places := codePlace.FindAllStringSubmatch(e.codeMessageText(), -1)
	if len(places) == 0 {
		// What is showing is the warning about unsaved text, which took the place
		// of the error: this is the second press it asks for.
		if away := panel.away; away != nil {
			e.goToLine(away.File, away.Line, codeMessageVerb)
		}
		return
	}
	jumps := panel.jumps
	place := places[jumps%len(places)]
	line, _ := strconv.Atoi(place[2])
	panel.away = &SourceLocation{File: place[1], Line: line}
	e.goToLine(place[1], line, codeMessageVerb)
	if cs.panel != nil {
		cs.panel.jumps = jumps + 1
	}
}

// goToLine puts the caret on a line of a file, widening the panel or moving it to
// the file when the line is not in what it shows.
func (e *Editor) goToLine(file string, line int, verb string) {
	panel := e.code.panel
	if filepath.Base(file) != filepath.Base(panel.method.File) {
		e.moveToFile(e.projectPath(file), line, verb)
		return
	}
	source := e.widgets[codeSource]
	last := panel.firstLine() + strings.Count(source.Text, "\n")
	if !panel.file && (line < panel.firstLine() || line > last) {
		e.editWholeFile(line)
		return
	}
	start := lineOffset(source.Text, line-panel.firstLine()+1)
	start += len(source.Text[start:]) - len(strings.TrimLeft(source.Text[start:], " "))
	at := utf8.RuneCountInString(source.Text[:start])
	e.ShowStage(stageCode)
	e.report(e.UI.Focus(codeSource))
	e.report(e.UI.SetSelection(codeSource, at, at))
	e.Status = fmt.Sprintf("%s:%d", filepath.Base(file), line)
}

// projectPath names a file for GoCode: from the project when it can be.
func (e *Editor) projectPath(file string) string {
	if project, err := ProjectDirectory(e.Path); err == nil && filepath.IsAbs(file) {
		if rel, err := filepath.Rel(project, file); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return file
}

// writeCode saves the panel's text and shows what the file became. Everything that
// can be wrong with the text is said before the file changes, except in a whole
// file, where it is saved anyway and said afterwards: that is someone mid-fix, and
// the returned problem is why it is not finished.
func (e *Editor) writeCode() (string, error) {
	panel := e.code.panel
	source := e.widgets[codeSource]
	panel.warned = ""
	if panel.image != nil {
		return "", nil
	}
	if panel.plain {
		return "", e.writePlain()
	}
	if panel.file {
		if current, err := e.Code.ReadFile(panel.view, panel.target); err == nil && current.Hash != panel.method.Hash {
			return "", errCodeChanged
		}
		file, err := e.Code.WriteFile(panel.view, panel.target, storedSource(source.Text), panel.method.Hash)
		if err != nil {
			return "", err
		}
		e.showSaved(file.MethodCode)
		return file.Problem, nil
	}
	// A change elsewhere in the file is no conflict: the method is all that is saved.
	if current, err := e.Code.ReadMethod(panel.view, panel.name); err == nil {
		if current.Source != panel.method.Source {
			return "", errCodeChanged
		}
		panel.method = current
	}
	method, err := e.Code.WriteMethod(panel.view, panel.name, source.Text, panel.method.Hash)
	if err != nil {
		return "", err
	}
	e.showSaved(method)
	return "", nil
}

func (e *Editor) showSaved(method MethodCode) {
	panel, source := e.code.panel, e.widgets[codeSource]
	panel.method, panel.shown = method, shownSource(method.Source)
	if !panel.file {
		source.LineNumberStart = method.Line
	}
	if source.Text != panel.shown {
		// gofmt moved the text; the caret keeps its distance from the end.
		_, caret, _ := e.UI.Selection(codeSource)
		left := utf8.RuneCountInString(source.Text) - caret
		source.Text = panel.shown
		at := max(0, utf8.RuneCountInString(panel.shown)-left)
		e.report(e.UI.SetSelection(codeSource, at, at))
	}
}

// saveCode writes the panel's text whether or not it changed, which is what replacing
// another program's version takes, and the design goes with it, so the rebuild the
// write starts runs what is on the canvas.
func (e *Editor) saveCode() {
	if e.code.panel == nil {
		return
	}
	problem, err := e.writeCode()
	if errors.Is(err, errCodeChanged) {
		e.code.askAboutChange()
		return
	}
	outcome := saveOutcome{codeSaved: err == nil, codeErr: err, problem: problem}
	if err != nil {
		e.setCodeMessage(err.Error())
	} else {
		e.setCodeMessage("")
	}
	if e.Document.Dirty() {
		design := e.saveParts()
		outcome.designSaved, outcome.designErr, outcome.designConflict = design.designSaved, design.designErr, design.designConflict
	}
	e.afterSave(outcome)
	if outcome.designConflict {
		e.askAboutFileChange()
	}
	if err == nil {
		e.code.saveOtherTabs()
	}
}

// saveOtherTabs saves the tabs not showing, as Save All says. One that cannot be saved
// is shown, saying why, and the rest wait.
func (cs *codeState) saveOtherTabs() {
	e := cs.e
	dirty := cs.dirtyTabs()
	if len(dirty) == 0 {
		return
	}
	back := cs.panel.key()
	for _, i := range dirty {
		key := cs.tabs[i].panel.key()
		e.activateTab(cs.tabIndex(key))
		if _, err := e.writeCode(); err != nil {
			if errors.Is(err, errCodeChanged) {
				cs.askAboutChange()
			} else {
				e.setCodeMessage(err.Error())
			}
			return
		}
	}
	e.activateTab(cs.tabIndex(back))
	e.Status = fmt.Sprintf("Saved %d files", len(dirty)+1)
}

// syncCodePanel follows a change to the panel's file, whoever made it. Text with
// nothing unsaved in it just follows. Unsaved text stays, and Save asks about it;
// a method whose own text did not change has nothing to ask about.
func (e *Editor) syncCodePanel() {
	panel := e.code.panel
	if panel == nil {
		return
	}
	if panel.image != nil {
		return
	}
	if panel.plain {
		e.syncPlain()
		return
	}
	var latest MethodCode
	problem := ""
	if panel.file {
		file, err := e.Code.ReadFile(panel.view, panel.target)
		if err != nil || file.Hash == panel.method.Hash {
			return
		}
		latest, problem = file.MethodCode, file.Problem
	} else {
		method, err := e.Code.ReadMethod(panel.view, panel.name)
		if err != nil {
			return
		}
		if method.Source == panel.method.Source {
			panel.method = method
			e.widgets[codeSource].LineNumberStart = method.Line
			return
		}
		latest = method
	}
	if e.code.dirty() {
		e.setCodeMessage(filepath.Base(panel.method.File) + " changed on disk. Your text is kept, and Save asks which version to keep.")
		return
	}
	e.showLoaded(latest, problem)
}

// showLoaded replaces the panel's text with the file's.
func (e *Editor) showLoaded(method MethodCode, problem string) {
	panel, source := e.code.panel, e.widgets[codeSource]
	panel.method, panel.shown, panel.warned = method, shownSource(method.Source), ""
	source.Text = panel.shown
	if !panel.file {
		source.LineNumberStart = method.Line
	}
	e.setCodeMessage(problem)
}

// follow looks for changes to the project's Go from outside: it keeps the panel
// current, and a problem already on show is looked at again, so a fix made in
// another editor clears it. The same goes for a file that next parses.
func (cs *codeState) follow() {
	e := cs.e
	if !e.goCode() {
		return
	}
	stamp := e.goStamps()
	if stamp == cs.stamp {
		return
	}
	first := cs.stamp == ""
	cs.stamp = stamp
	cs.askUses()
	if first {
		return
	}
	problem := codePlace.MatchString(e.codeMessageText()) || e.console.compileBannerShown()
	e.syncCodePanel()
	if problem {
		cs.startCheck(false)
	}
}

func (e *Editor) goStamps() string {
	folders := []string{filepath.Dir(e.Path)}
	if project, err := ProjectDirectory(e.Path); err == nil {
		folders = append(folders, project)
	}
	var state strings.Builder
	for _, folder := range folders {
		files, _ := filepath.Glob(filepath.Join(folder, "*.go"))
		for _, file := range files {
			if info, err := os.Stat(file); err == nil {
				fmt.Fprintln(&state, file, info.ModTime().UnixNano(), info.Size())
			}
		}
	}
	return state.String()
}

// askAboutChange offers the view editor's choice for the panel's file.
func (cs *codeState) askAboutChange() {
	e := cs.e
	panel := cs.panel
	name := filepath.Base(panel.method.File)
	content := fmt.Sprintf("Another program changed %s since it was opened here. Replace it with your text, or load the file and lose your unsaved edits?", name)
	if !panel.file {
		content = fmt.Sprintf("Another program changed %s in %s since it was opened here. Replace the method with your text, keeping the rest of the file, or load it and lose your unsaved edits?", panel.name, name)
	}
	cs.conflict = true
	e.openDiskDialog(content)
	e.Status = name + " changed on disk: choose which version to keep"
}

// resolveCodeChange carries out the dialog's choice. Replace saves over the version
// on disk, and Load takes it; Cancel keeps the text and nothing else.
func (e *Editor) resolveCodeChange(choice string) {
	panel := e.code.panel
	if panel == nil {
		return
	}
	switch choice {
	case "replace":
		if panel.file {
			file, err := e.Code.ReadFile(panel.view, panel.target)
			if err != nil {
				e.setCodeMessage(err.Error())
				return
			}
			panel.method.Hash = file.Hash
		} else {
			method, err := e.Code.ReadMethod(panel.view, panel.name)
			if err != nil {
				e.setCodeMessage(err.Error())
				return
			}
			panel.method = method
		}
		e.saveCode()
	case "load":
		if panel.file {
			file, err := e.Code.ReadFile(panel.view, panel.target)
			if err != nil {
				e.setCodeMessage(err.Error())
				return
			}
			e.showLoaded(file.MethodCode, file.Problem)
		} else {
			method, err := e.Code.ReadMethod(panel.view, panel.name)
			if err != nil {
				// The method did not survive the change, or the file no longer parses.
				panel.shown = e.widgets[codeSource].Text
				e.openFile(panel.target, 0)
				return
			}
			e.showLoaded(method, "")
		}
		e.Status = "Loaded " + filepath.Base(panel.method.File)
	}
}

func (cs *codeState) dirty() bool {
	e := cs.e
	panel := cs.panel
	return panel != nil && e.widgets[codeSource].Text != panel.shown
}

// Unsaved reports whether closing now would lose work: the design or the panel's text.
func (e *Editor) Unsaved() bool {
	return e.design().Dirty() || e.componentDirty() || e.code.dirty() || len(e.code.dirtyTabs()) > 0
}

// leave decides whether the panel's text may go, on the way to doing what verb
// names. Unsaved text gets one warning, and doing the same thing again with the
// same text means it. Anything typed since, or pressing something else, is warned
// about afresh, so the warning's own words are always what discards.
func (cs *codeState) leave(verb string) bool {
	e := cs.e
	panel := cs.panel
	if panel == nil || !cs.dirty() {
		return true
	}
	warning := verb + "\x00" + e.widgets[codeSource].Text
	if panel.warned == warning {
		return true
	}
	panel.warned = warning
	what := "This method"
	if panel.file {
		what = filepath.Base(panel.method.File)
	}
	e.setCodeMessage(fmt.Sprintf("%s has unsaved changes. Save them, or press %s again to discard them.", what, verb))
	return false
}

func (cs *codeState) requestClose() {
	if cs.panel != nil && cs.leave("Close") {
		cs.closeCode()
	}
}

// closeCode closes the showing document's tab, going to the next one, or to the panel's
// splash once none is left.
func (cs *codeState) closeCode() {
	e := cs.e
	if cs.panel == nil {
		return
	}
	e.unmountCode()
	if i := cs.active; i >= 0 && i < len(cs.tabs) {
		cs.tabs = append(cs.tabs[:i], cs.tabs[i+1:]...)
	}
	if len(cs.tabs) == 0 {
		cs.active = 0
		e.syncCodeTabs()
		return
	}
	next := min(cs.active, len(cs.tabs)-1)
	e.showTab(next, cs.tabs[next].caret)
	e.syncCodePanel()
}

// closeAll closes every tab, as opening another project does.
func (cs *codeState) closeAll() {
	e := cs.e
	e.unmountCode()
	cs.tabs, cs.active = nil, 0
	e.syncCodeTabs()
}

// unmountCode takes the showing document's parts down, its tab staying.
func (e *Editor) unmountCode() {
	if e.code.panel == nil {
		return
	}
	for _, id := range e.code.tabIDs {
		delete(e.widgets, id)
		e.report(e.UI.Remove(id))
	}
	e.code.tabIDs = nil
	e.closeCompletions()
	for _, id := range append([]string{codeBack, codeTitle, codeFile, codeOpen, codeSource, codeMessage, codeInstall, codeCompletions, codeImage, codeHoverValue}, findWidgets...) {
		delete(e.widgets, id)
		e.report(e.UI.Remove(id))
	}
	e.code.panel = nil
	e.resizeContents()
	e.geometryDirty = true
}

// openInEditor hands a place to the system's editor. How that went comes back
// through codeState.tick, because finding out takes longer than a frame.
func (cs *codeState) openInEditor(location SourceLocation) {
	e := cs.e
	if cs.opens == nil {
		cs.opens = make(chan codeOpened, 4)
	}
	e.Status = "Opening " + filepath.Base(location.File) + "…"
	code, opens := e.Code, cs.opens
	go func() {
		atLine, err := code.Open(location)
		opens <- codeOpened{location, atLine, err}
	}()
}

// showOpened says how that went. With nothing to open it in, the panel can show the
// file instead.
func (e *Editor) showOpened(opened codeOpened) {
	name := filepath.Base(opened.location.File)
	if opened.err == nil {
		e.Status = "Opened " + name
		if opened.atLine {
			e.Status += fmt.Sprintf(" · line %d", opened.location.Line)
		} else if opened.location.Line > 0 {
			e.Status += fmt.Sprintf(" in the system's editor, which cannot go to line %d", opened.location.Line)
		}
		return
	}
	if panel := e.code.panel; panel != nil {
		hint := " Use Edit file to work on it here."
		if panel.file {
			hint = " Keep working on it here."
		}
		e.setCodeMessage(opened.err.Error() + hint)
		return
	}
	if !e.goCode() || !strings.HasSuffix(name, ".go") {
		e.Status = opened.err.Error()
		return
	}
	e.openFile(e.projectPath(opened.location.File), opened.location.Line)
	if e.code.panel == nil {
		return // why it could not be shown is in Status
	}
	e.setCodeMessage(opened.err.Error() + " Showing it here instead.")
}

// codeKey gives the source field the keys of a code editor.
func (e *Editor) codeKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if e.code.panel == nil {
		return false
	}
	focused := e.focusedWidget().ID
	if focused == codeSource && e.completionKey(key) {
		return true
	}
	if e.findKey(key, mods, focused) {
		return true
	}
	if focused != codeSource {
		return false
	}
	switch {
	case (mods.Meta || mods.Control) && key == fluidui.KeyS && !mods.Shift:
		e.saveAll()
	case mods.Control && key == fluidui.KeySpace:
		e.askCompletions()
	case key == fluidui.KeyTab && !mods.Shift:
		e.UI.TextInput(codeIndent)
	case key == fluidui.KeyEnter && !mods.Shift:
		_, caret, _ := e.UI.Selection(codeSource)
		insert, back := enterText(e.widgets[codeSource].Text, caret)
		e.UI.TextInput(insert)
		if back > 0 {
			_, at, _ := e.UI.Selection(codeSource)
			e.report(e.UI.SetSelection(codeSource, at-back, at-back))
		}
	default:
		return false
	}
	return true
}

// enterText is what Return types, and how far back from its end the caret goes. After
// an opening bracket it opens an indented line; between a bracket and its closer it
// puts the closer on a line of its own below, and after a { that nothing closes it
// writes the } there too, as GoLand does.
func enterText(text string, caret int) (string, int) {
	runes := []rune(text)
	caret = min(caret, len(runes))
	before, after := string(runes[:caret]), string(runes[caret:])
	line := before[strings.LastIndexByte(before, '\n')+1:]
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	trimmed := strings.TrimRight(line, " \t")
	if trimmed == "" {
		return "\n" + indent, 0
	}
	opener := trimmed[len(trimmed)-1]
	closer := map[byte]byte{'{': '}', '(': ')', '[': ']'}[opener]
	if closer == 0 {
		return "\n" + nextIndent(text, caret), 0
	}
	inner := indent + codeIndent
	rest := strings.TrimLeft(after[:max(0, strings.IndexByte(after+"\n", '\n'))], " \t")
	switch {
	case rest != "" && rest[0] == closer:
		// {|} becomes the block, with the caret inside and the } below.
		tail := "\n" + indent
		return "\n" + inner + tail, utf8.RuneCountInString(tail)
	case opener == '{' && rest == "" && unclosedBraces(text) > 0:
		tail := "\n" + indent + "}"
		return "\n" + inner + tail, utf8.RuneCountInString(tail)
	}
	return "\n" + inner, 0
}

// unclosedBraces is how many more { than } the text has, outside strings and comments.
func unclosedBraces(text string) int {
	var scan scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(text))
	scan.Init(file, []byte(text), func(token.Position, string) {}, 0)
	depth := 0
	for {
		_, kind, _ := scan.Scan()
		switch kind {
		case token.EOF:
			return depth
		case token.LBRACE:
			depth++
		case token.RBRACE:
			depth--
		}
	}
}

// nextIndent is the indent of the line after the one holding the caret.
func nextIndent(text string, caret int) string {
	runes := []rune(text)
	before := string(runes[:min(caret, len(runes))])
	line := before[strings.LastIndexByte(before, '\n')+1:]
	// A tab is kept as it is: a line inside a raw string still has them.
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	if strings.HasSuffix(strings.TrimRight(line, " \t"), "{") {
		indent += codeIndent
	}
	return indent
}

// shownSource swaps tabs for spaces, because text fields draw no tab; gofmt puts
// them back when the method is saved. String literals keep theirs, which gofmt
// would not restore.
func shownSource(source string) string {
	var scan scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(source))
	scan.Init(file, []byte(source), func(token.Position, string) {}, scanner.ScanComments)
	var b strings.Builder
	at := 0
	copyUntil := func(end int) {
		b.WriteString(strings.ReplaceAll(source[at:end], "\t", codeIndent))
		at = end
	}
	for {
		pos, kind, literal := scan.Scan()
		if kind == token.EOF {
			break
		}
		if kind == token.STRING || kind == token.CHAR {
			start := file.Offset(pos)
			copyUntil(start)
			at = min(start+len(literal), len(source))
			b.WriteString(source[start:at])
		}
	}
	copyUntil(len(source))
	return b.String()
}

// storedSource puts back the tabs of a line's indent, for text saved as it stands:
// gofmt cannot run on a file that does not parse. Lines inside a string literal
// are the string's own.
func storedSource(text string) string {
	var scan scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(text))
	scan.Init(file, []byte(text), func(token.Position, string) {}, 0)
	var literal []int
	for {
		pos, kind, value := scan.Scan()
		if kind == token.EOF {
			break
		}
		if kind == token.STRING {
			first := file.Line(pos)
			for i := range strings.Count(value, "\n") {
				literal = append(literal, first+i+1)
			}
		}
	}
	lines := strings.SplitAfter(text, "\n")
	for i, line := range lines {
		if slices.Contains(literal, i+1) {
			continue
		}
		body := strings.TrimLeft(line, " ")
		indent := len(line) - len(body)
		lines[i] = strings.Repeat("\t", indent/len(codeIndent)) + strings.Repeat(" ", indent%len(codeIndent)) + body
	}
	return strings.Join(lines, "")
}
