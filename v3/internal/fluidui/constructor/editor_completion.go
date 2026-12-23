package constructor

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	codeCompletions = "code:completions"
	codeInstall     = "code:install-gopls"

	completionRows   = 8
	completionRow    = 24.
	completionWidth  = 420.
	completionWait   = 90 * time.Millisecond // typing faster than this asks once
	completionPrefix = 1                     // letters before asking without a dot
)

// ErrNoCompletion means gopls is not on this computer. The editor works without it, and
// the panel offers to install it.
var ErrNoCompletion = errors.New("gopls is not installed")

// Completion is one thing that can go at the caret.
type Completion struct {
	Label, Detail, Insert, Kind string
}

// CodeCompleter is what GoCode can do when it has a language server.
type CodeCompleter interface {
	// Complete works off the UI goroutine. line and character count from 0, and
	// character in UTF-16 units, as the protocol has it.
	Complete(view, file, text string, line, character int) ([]Completion, error)
	InstallCompletion() error
}

// completionState is the list at the caret, and the question that fills it.
type completionState struct {
	due        time.Time // when to ask, once typing has paused
	asked      int
	answers    chan completionAnswer
	items      []Completion
	selected   int
	shown      bool
	from       int  // the rune where what is being completed starts
	missing    bool // gopls is not installed
	installing bool
	installed  chan error
}

type completionAnswer struct {
	asked int
	items []Completion
	err   error
}

func (e *Editor) completer() CodeCompleter {
	c, _ := e.Code.(CodeCompleter)
	return c
}

func isIdentifierRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// completionPlace finds what is being typed at the caret, and whether it is worth a
// question: a name under way, or the dot after one.
func completionPlace(text []rune, caret int) (from int, ask bool) {
	caret = min(caret, len(text))
	from = caret
	for from > 0 && isIdentifierRune(text[from-1]) {
		from--
	}
	if from > 0 && text[from-1] == '.' {
		return from, true
	}
	return from, caret-from >= completionPrefix
}

// sourceEdited is the source field changing: the list follows, shortly.
func (e *Editor) sourceEdited() {
	if e.completer() == nil || e.code.panel == nil || e.code.panel.plain {
		return
	}
	state := &e.code.completion
	_, caret, _ := e.UI.Selection(codeSource)
	if _, ask := completionPlace([]rune(e.widgets[codeSource].Text), caret); !ask {
		e.closeCompletions()
		return
	}
	state.due = time.Now().Add(completionWait)
}

func (e *Editor) askCompletions() {
	state := &e.code.completion
	source, panel := e.widgets[codeSource], e.code.panel
	code := e.completer()
	if code == nil || source == nil || panel == nil || state.missing {
		return
	}
	if state.answers == nil {
		state.answers = make(chan completionAnswer, 4)
	}
	_, caret, _ := e.UI.Selection(codeSource)
	text := []rune(source.Text)
	caret = min(caret, len(text))
	state.from, _ = completionPlace(text, caret)
	line, column := 0, 0
	for _, r := range text[:caret] {
		if r == '\n' {
			line, column = line+1, 0
		} else {
			column += len(utf16.Encode([]rune{r}))
		}
	}
	line += panel.firstLine() - 1
	state.asked++
	asked, answers, view, file, shown := state.asked, state.answers, panel.view, panel.method.File, string(text)
	method, read := "", e.Code
	if !panel.file {
		method = panel.method.Source
	}
	go func() {
		whole, err := completionSource(read, view, file, method, shown)
		var items []Completion
		if err == nil {
			items, err = code.Complete(view, file, whole, line, column)
		}
		answers <- completionAnswer{asked, items, err}
	}()
}

// completionSource is the file as gopls must see it. A method on its own is not a file
// gopls can read, so its text goes back into the file it came from. method is empty
// when shown already is the whole file.
func completionSource(code GoCode, view, file, method, shown string) (string, error) {
	if method == "" {
		return shown, nil
	}
	whole, err := code.ReadFile(view, file)
	if err != nil {
		return "", err
	}
	if !strings.Contains(whole.Source, method) {
		return "", errors.New("the file changed outside Constructor")
	}
	return strings.Replace(whole.Source, method, shown, 1), nil
}

// tickCompletion asks when typing pauses and shows what comes back. Only the answer to
// the latest question counts, so the list keeps up with the typing.
func (e *Editor) tickCompletion() bool {
	state := &e.code.completion
	changed := false
	// Here and not on blur: pressing a row of the list takes the focus on its way.
	if state.shown && e.UI.Focused() != codeSource {
		e.closeCompletions()
		changed = true
	}
	if !state.due.IsZero() && !time.Now().Before(state.due) {
		state.due = time.Time{}
		e.askCompletions()
	}
	select {
	case answer := <-state.answers:
		if answer.asked != state.asked {
			break
		}
		switch {
		case errors.Is(answer.err, ErrNoCompletion):
			state.missing = true
			e.toolbarDirty = true
			e.showInstallOffer()
			changed = true
		case answer.err != nil:
			e.Status = "Completion: " + answer.err.Error()
		default:
			e.showCompletions(answer.items)
			changed = true
		}
	default:
	}
	select {
	case err := <-state.installed:
		state.installing = false
		if err != nil {
			e.Status = err.Error()
			e.widgets[codeInstall].Disabled = false
			e.widgets[codeInstall].Text = "Install gopls"
		} else {
			state.missing = false
			e.widgets[codeInstall].Hidden = true
			e.Status = "gopls is installed: completion is on"
			e.geometryDirty = true
		}
		changed = true
	default:
	}
	return changed
}

func (e *Editor) completionBusy() bool {
	state := &e.code.completion
	return !state.due.IsZero() || state.installing || state.asked > 0 && len(state.answers) > 0
}

// showInstallOffer says plainly what is missing, once, with the way to get it.
func (e *Editor) showInstallOffer() {
	if w := e.widgets[codeInstall]; w != nil {
		w.Hidden = false
		e.geometryDirty = true
	}
	e.Status = "Completion needs gopls, which is not on this computer. The editor works without it."
}

func (e *Editor) installCompletion() {
	state := &e.code.completion
	code := e.completer()
	if code == nil || state.installing {
		return
	}
	if state.installed == nil {
		state.installed = make(chan error, 1)
	}
	state.installing = true
	w := e.widgets[codeInstall]
	w.Disabled, w.Text = true, "Installing gopls…"
	e.Status = "Running go install golang.org/x/tools/gopls@latest"
	done := state.installed
	go func() { done <- code.InstallCompletion() }()
}

func (e *Editor) showCompletions(items []Completion) {
	state := &e.code.completion
	source := e.widgets[codeSource]
	if source == nil || e.UI.Focused() != codeSource {
		return
	}
	_, caret, _ := e.UI.Selection(codeSource)
	text := []rune(source.Text)
	caret = min(caret, len(text))
	prefix := strings.ToLower(string(text[min(state.from, caret):caret]))
	state.items = state.items[:0]
	for _, item := range items {
		if prefix == "" || strings.HasPrefix(strings.ToLower(item.Label), prefix) {
			state.items = append(state.items, item)
		}
	}
	state.selected = 0
	state.shown = len(state.items) > 0
	e.placeCompletions()
}

// placeCompletions puts the list under the caret, or over it where there is no room
// beneath, inside the panel.
func (e *Editor) placeCompletions() {
	w := e.widgets[codeCompletions]
	if w == nil {
		return
	}
	state := &e.code.completion
	w.Hidden = !state.shown
	if !state.shown {
		return
	}
	panel, ok := e.Workspace.ContentBounds(codePanelID)
	caret, found := e.UI.CaretBounds(codeSource)
	if !ok || !found {
		w.Hidden, state.shown = true, false
		return
	}
	height := float64(min(len(state.items), completionRows))*completionRow + 8
	x := min(caret.X-panel.X, panel.W-completionWidth-8)
	y := caret.Y - panel.Y + caret.H + 4
	if y+height > panel.H {
		y = caret.Y - panel.Y - height - 4
	}
	w.Bounds = fluidui.Rect{X: max(4, x), Y: max(4, y), W: completionWidth, H: height}
	if e.widgets[codeSource] != nil {
		w.Flex = nil
	}
}

func (e *Editor) closeCompletions() {
	state := &e.code.completion
	state.due, state.shown = time.Time{}, false
	state.asked++
	if w := e.widgets[codeCompletions]; w != nil {
		w.Hidden = true
	}
}

// acceptCompletion swaps what has been typed for the chosen name.
func (e *Editor) acceptCompletion() {
	state := &e.code.completion
	if !state.shown || state.selected >= len(state.items) {
		return
	}
	_, caret, _ := e.UI.Selection(codeSource)
	item := state.items[state.selected]
	e.closeCompletions()
	e.reportBuild(e.UI.SetSelection(codeSource, state.from, caret))
	e.UI.TextInput(item.Insert)
	e.closeCompletions() // the text just put in is not typing to complete
}

// completionKey gives the keys of the list to the list, while it is there.
func (e *Editor) completionKey(key fluidui.Key) bool {
	state := &e.code.completion
	if !state.shown {
		return false
	}
	switch key {
	case fluidui.KeyDown:
		state.selected = (state.selected + 1) % len(state.items)
	case fluidui.KeyUp:
		state.selected = (state.selected + len(state.items) - 1) % len(state.items)
	case fluidui.KeyEnter, fluidui.KeyTab:
		e.acceptCompletion()
	case fluidui.KeyEscape:
		e.closeCompletions()
	default:
		return false
	}
	return true
}

func (e *Editor) paintCompletions(r *fluidui.Renderer, b fluidui.Rect) {
	state := &e.code.completion
	r.Fill(b, e.Theme.Corner(fluidui.RadiusMD), e.Theme.Card)
	r.Border(b, e.Theme.Corner(fluidui.RadiusMD), 1, e.Theme.Border)
	first := max(0, state.selected-completionRows+1)
	for i := first; i < min(len(state.items), first+completionRows); i++ {
		item := state.items[i]
		row := fluidui.Rect{X: b.X + 4, Y: b.Y + 4 + float64(i-first)*completionRow, W: b.W - 8, H: completionRow}
		if i == state.selected {
			r.Fill(row, e.Theme.Corner(fluidui.RadiusSM), e.Theme.Muted)
		}
		r.Text(fluidui.Rect{X: row.X + 8, Y: row.Y + 3, W: 52, H: 18}, item.Kind, 11, 400, e.Theme.MutedForeground, false)
		r.Text(fluidui.Rect{X: row.X + 62, Y: row.Y + 3, W: 190, H: 18}, item.Label, 12, 500, e.Theme.Foreground, false)
		r.Text(fluidui.Rect{X: row.X + 256, Y: row.Y + 3, W: row.W - 262, H: 18}, item.Detail, 11, 400, e.Theme.MutedForeground, false)
	}
}

func (e *Editor) pressCompletion(ev fluidui.PointerEvent) bool {
	if ev.Phase != fluidui.PointerPress {
		return false
	}
	state := &e.code.completion
	first := max(0, state.selected-completionRows+1)
	if row := first + int((ev.Y-4)/completionRow); row >= 0 && row < len(state.items) {
		state.selected = row
		e.UI.FocusWidget(codeSource)
		e.acceptCompletion()
	}
	return true
}
