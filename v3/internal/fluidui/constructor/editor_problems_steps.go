package constructor

import (
	"fmt"
	"image/color"
	"slices"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Problems can be reached from Design: View › Show Problems, the Problems button in the
// canvas's header, which says how many there are in the window on the canvas, and F8 and
// Shift+F8, which go to the next and the previous problem from anywhere, as pressing its
// row does.

const (
	problemsToggleID   = "toggle-problems"
	problemNextID      = "problem-next"
	problemPreviousID  = "problem-previous"
	problemsButtonID   = "editor:problems"
	problemsButtonWide = 48. // the icon and a count
)

// problemsHint is how many problems the window on the canvas has, for the canvas's
// Problems button while the panel is hidden. It checks that window alone, which the
// canvas compiles anyway, and not the whole design.
type problemsHint struct {
	document *Document
	revision uint64
	path     string
	window   string
	theme    fluidui.Theme
	count    int
	at, due  time.Time // when it was counted, and when a count put off is due
}

// The count checks the whole window. On a window of problemsSettleSize components or
// more that takes longer than a frame, so while edits come one after another, as they
// do while a field is typed in, the button keeps the count it has and counts again at
// most every problemsSettle, and once more when they stop.
const (
	problemsSettleSize = 200
	problemsSettle     = 250 * time.Millisecond
)

// problemsClock is the time the count is put off by; tests move it.
var problemsClock = time.Now

// problemsMenuCommands go in the View menu, after the zoom.
func problemsMenuCommands() []AppCommand {
	return []AppCommand{
		{ID: problemsToggleID, Label: "Show Problems", Separator: true},
		{ID: problemNextID, Label: "Next Problem", Key: fluidui.KeyF8, Plain: true},
		{ID: problemPreviousID, Label: "Previous Problem", Key: fluidui.KeyF8, Plain: true, Shift: true},
	}
}

// problemsMenuStates says how the Problems commands read now.
func (e *Editor) problemsMenuStates(states map[string]CommandState) {
	document := e.start == nil
	label := "Show Problems"
	if document && e.problemsPanelShown() {
		label = "Hide Problems"
	}
	states[problemsToggleID] = CommandState{label, !document}
	states[problemNextID] = CommandState{"Next Problem", !document}
	states[problemPreviousID] = CommandState{"Previous Problem", !document}
}

// ToggleProblems shows the Problems panel, or hides it when it shows. A stage without
// one goes to Design, which has.
func (e *Editor) ToggleProblems() {
	if e.Workspace == nil || e.start != nil {
		return
	}
	if e.problemsPanelShown() {
		e.reportBuild(e.Workspace.SetVisible(problemsPanel, false))
		e.problemsShown = ""
		return
	}
	if !slices.Contains(stagePanels(e.stage), problemsPanel) {
		e.ShowStage(stageDesign)
	}
	e.ShowProblems()
}

// problemKey is F8 and Shift+F8, from anywhere, a field included.
func (e *Editor) problemKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key != fluidui.KeyF8 || mods.Meta || mods.Control || mods.Alt {
		return false
	}
	e.StepProblem(!mods.Shift)
	return true
}

// problemStep is one place F8 can go: a line of the code, or what the design check
// found.
type problemStep struct {
	key     string
	message string
	visit   func()
}

func designCursor(p viewdoc.Problem) string { return "design:" + p.ID }

// problemSteps are the problems in the order the panel lists them: the code's, then the
// design's.
func (e *Editor) problemSteps() []problemStep {
	var steps []problemStep
	for _, issue := range e.problems() {
		steps = append(steps, problemStep{key: fmt.Sprintf("code:%s:%d:%s", issue.file, issue.line, issue.message), message: issue.message, visit: func() { e.openProblem(issue.file, issue.line, "this problem") }})
	}
	shown, _ := e.shownDesignProblems()
	for _, p := range shown {
		steps = append(steps, problemStep{key: designCursor(p), message: p.Message, visit: func() { e.NavigateProblem(p) }})
	}
	return steps
}

// StepProblem goes to the next problem, or the previous one, after the one it last went
// to, round to the start, as pressing its row does. The panel is shown, so that where it
// has got to can be seen there.
func (e *Editor) StepProblem(forward bool) {
	if e.start != nil {
		return
	}
	steps := e.problemSteps()
	if len(steps) == 0 {
		e.Status = "There are no problems to go to"
		return
	}
	at := -1
	for i, step := range steps {
		if step.key == e.designProblems.cursor {
			at = i
		}
	}
	next := 0
	switch {
	case at < 0 && !forward:
		next = len(steps) - 1
	case at >= 0 && forward:
		next = (at + 1) % len(steps)
	case at >= 0:
		next = (at - 1 + len(steps)) % len(steps)
	}
	step := steps[next]
	e.designProblems.cursor = step.key
	step.visit()
	if !e.problemsPanelShown() {
		e.ShowProblems()
	}
	e.problemsShown = ""
	e.Status = fmt.Sprintf("Problem %d of %d: %s", next+1, len(steps), step.message)
}

// problemsCount is how many problems the canvas's Problems button counts, notes left
// out, and whether that is the whole design: with the panel hidden it is the window on
// the canvas alone.
func (e *Editor) problemsCount() (int, bool) {
	if e.start != nil || e.Document == nil {
		return 0, false
	}
	if e.problemsPanelShown() {
		n := 0
		for _, p := range e.DesignProblems() {
			if p.Severity != viewdoc.SeverityInfo {
				n++
			}
		}
		return n, true
	}
	if e.stage != stageDesign {
		return 0, false
	}
	h := &e.designProblems.hint
	theme, window := e.canvasTheme(), e.Document.WindowID
	if h.document != e.Document || h.revision != e.Document.Revision || h.path != e.Path || h.window != window || h.theme != theme {
		now := problemsClock()
		if h.document == e.Document && h.path == e.Path && h.window == window && h.theme == theme && now.Sub(h.at) < problemsSettle && windowSize(e.Document.CurrentWindow()) >= problemsSettleSize {
			h.due = h.at.Add(problemsSettle)
			return h.count, false
		}
		options := e.designCheckOptionsIn(theme)
		options.Window = window
		n := 0
		for _, p := range viewdoc.CheckDesign(e.Document.Project, options) {
			if p.Severity != viewdoc.SeverityInfo {
				n++
			}
		}
		for _, issues := range [][]viewdoc.Issue{e.LogicIssues, e.DatabaseIssues} {
			for _, issue := range issues {
				if issue.NodeID == "" || e.windowOf(issue.NodeID) == window {
					n++
				}
			}
		}
		*h = problemsHint{document: e.Document, revision: e.Document.Revision, path: e.Path, window: window, theme: theme, count: n, at: now}
	}
	return h.count, false
}

// problemsWait is how long until a count put off is due, or a negative duration.
func (e *Editor) problemsWait(now time.Time) time.Duration {
	if due := e.designProblems.hint.due; due.After(now) {
		return due.Sub(now)
	}
	return -1
}

func windowSize(w *viewdoc.Window) int {
	n := 0
	if w != nil {
		w.Root.Walk(func(*viewdoc.Node) bool { n++; return true })
	}
	return n
}

// syncProblemsButton keeps the canvas's Problems button saying how many there are.
func (e *Editor) syncProblemsButton() {
	w := e.widgets[problemsButtonID]
	if w == nil {
		return
	}
	if w.PaintControl == nil {
		icon, _ := lucide.Lookup("circle-alert")
		w.PaintControl = e.paintProblemsButton(icon)
	}
	count, whole := e.problemsCount()
	shown := e.problemsPanelShown()
	switch {
	case count == 0 && whole:
		w.Tooltip = "Problems: none in the design · F8 goes to each"
	case count == 0:
		w.Tooltip = "Problems: none in this window"
	case whole:
		w.Tooltip = fmt.Sprintf("Problems: %s in the design · F8 goes to each", countOf(count, "problem"))
	default:
		w.Tooltip = fmt.Sprintf("Problems: %s in this window · F8 goes to each", countOf(count, "problem"))
	}
	if shown {
		w.Tooltip = "Hide " + w.Tooltip
	}
	w.Text = "Problems"
	if count > 0 {
		w.Text = fmt.Sprintf("Problems: %d", count) // what a screen reader says
	}
}

// paintProblemsButton is the icon, and how many there are beside it.
func (e *Editor) paintProblemsButton(icon lucide.Icon) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		count, _ := e.problemsCount()
		ink := color.Color(r.Theme.Foreground)
		if count > 0 {
			ink = r.Theme.Destructive
		}
		if state.Disabled {
			ink = withAlpha(r.Theme.MutedForeground, 110)
		} else if state.Hovered || state.Pressed || e.problemsPanelShown() {
			r.Fill(b, r.Theme.Corner(fluidui.RadiusMD), r.Theme.Muted)
		}
		if state.Focused {
			r.Border(b, r.Theme.Corner(fluidui.RadiusMD), 1, r.Theme.Ring)
		}
		x := b.X + (b.W-17)/2
		if count > 0 {
			x = b.X + 6
		}
		_ = r.DrawIcon(fluidui.Rect{X: x, Y: b.Y + (b.H-17)/2, W: 17, H: 17}, icon, fluidui.IconOptions{Color: ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
		if count > 0 {
			label := fmt.Sprint(count)
			if count > 99 {
				label = "99+"
			}
			r.Text(fluidui.Rect{X: x + 20, Y: b.Y + (b.H-18)/2, W: b.W - (x + 20 - b.X) - 2, H: 18}, label, 12, 600, ink, false)
		}
		return true
	}
}
