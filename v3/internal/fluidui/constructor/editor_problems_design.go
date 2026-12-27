package constructor

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The Problems panel lists the design's problems beside the code's: what the design
// checks find, such as a control a screen reader cannot name, what compiling each
// window says, and what the Logic and Database checks last found. A row goes to the
// component it is about, and a fix is a button beside it, one edit that Undo takes
// back. Notes, which change nothing, are folded away until asked for.

// designProblemsState is what the design checks found, for the document as it was.
type designProblemsState struct {
	document *Document
	revision uint64
	path     string
	theme    fluidui.Theme // contrast depends on it, so a switch to dark checks again
	checked  bool
	checks   int // how many times the design has been checked, for the panel to follow
	found    []viewdoc.Problem
	notes    bool   // the person asked to see the notes
	cursor   string // what F8 last went to (editor_problems_steps.go)
	hint     problemsHint
}

// designCheckOptions check the design as a running application shows it, in the
// project's theme, with its pictures.
func (e *Editor) designCheckOptions() viewdoc.DesignOptions {
	return e.designCheckOptionsIn(e.canvasTheme())
}

// designCheckOptionsIn check the design in theme, as the canvas shows it now.
func (e *Editor) designCheckOptionsIn(theme fluidui.Theme) viewdoc.DesignOptions {
	options := viewdoc.DesignOptions{Theme: &theme, Views: viewdoc.IsViewFile(e.Path), Compile: func(w *viewdoc.Window) ([]*fluidui.Widget, []viewdoc.Issue, error) {
		options := e.designOptions(&theme)
		// Not on the canvas, where controls are inert, and not into the editor's UI.
		options.Design, options.UI, options.Forms, options.DatabaseForms = false, nil, nil, nil
		return viewdoc.BuildWidgetsWithOptions(w, "", options)
	}}
	if options.Views && e.Path != "" {
		// What the view's data-sources ask of the data files beside it.
		options.Data = os.DirFS(filepath.Dir(e.Path))
	}
	return options
}

// DesignProblems is what is wrong with the design now: the design checks, then what
// the Logic and Database checks last found. The design is checked once for each
// change to it, as a check compiles every window, and again when the canvas switches
// between light and dark, as contrast does.
func (e *Editor) DesignProblems() []viewdoc.Problem {
	s := &e.designProblems
	theme := e.canvasTheme()
	if !s.checked || s.document != e.Document || s.revision != e.Document.Revision || s.path != e.Path || s.theme != theme {
		s.found = viewdoc.CheckDesign(e.Document.Project, e.designCheckOptionsIn(theme))
		s.document, s.revision, s.path, s.theme, s.checked = e.Document, e.Document.Revision, e.Path, theme, true
		s.checks++
	}
	found := slices.Clone(s.found)
	for _, issue := range e.LogicIssues {
		found = append(found, viewdoc.Problem{ID: "logic:" + issue.NodeID + ":" + issue.Message, Code: "logic.invalid", Severity: viewdoc.SeverityError, Group: viewdoc.GroupLogic, Node: issue.NodeID, Message: issue.Message})
	}
	for _, issue := range e.DatabaseIssues {
		found = append(found, viewdoc.Problem{ID: "database:" + issue.NodeID + ":" + issue.Message, Code: "database.schema", Severity: viewdoc.SeverityError, Group: viewdoc.GroupDatabase, Node: issue.NodeID, Message: issue.Message})
	}
	return found
}

// designProblemsKey changes whenever the rows the panel shows for the design would.
func (e *Editor) designProblemsKey() string {
	e.syncProblemsButton() // editor_problems_steps.go
	if !e.problemsPanelShown() {
		count, _ := e.problemsCount()
		return fmt.Sprint("hidden ", count)
	}
	e.DesignProblems()
	s := &e.designProblems
	return fmt.Sprint(s.checks, s.revision, len(s.found), s.notes, s.cursor, e.LogicIssues, e.DatabaseIssues)
}

// problemsPanelShown is whether the Problems panel is on screen, which is when the
// design is worth checking: a check compiles every window.
func (e *Editor) problemsPanelShown() bool {
	return e.Workspace != nil && e.Workspace.Showing(problemsPanel)
}

// ShowProblems puts the Problems panel on screen in this stage.
func (e *Editor) ShowProblems() {
	if e.Workspace == nil {
		return
	}
	e.reportBuild(e.Workspace.SetVisible(problemsPanel, true))
	e.problemsShown = ""
}

var severityRank = map[string]int{viewdoc.SeverityError: 0, viewdoc.SeverityWarning: 1, viewdoc.SeverityInfo: 2}

// shownDesignProblems are the problems the panel lists, errors first, then by group,
// with the notes left out until asked for. It also counts the notes.
func (e *Editor) shownDesignProblems() (shown []viewdoc.Problem, notes int) {
	for _, p := range e.DesignProblems() {
		if p.Severity == viewdoc.SeverityInfo {
			notes++
			if !e.designProblems.notes {
				continue
			}
		}
		shown = append(shown, p)
	}
	slices.SortStableFunc(shown, func(a, b viewdoc.Problem) int {
		if d := severityRank[a.Severity] - severityRank[b.Severity]; d != 0 {
			return d
		}
		return slices.Index(viewdoc.ProblemGroups, a.Group) - slices.Index(viewdoc.ProblemGroups, b.Group)
	})
	return shown, notes
}

// designProblemRows are the panel's rows for the design, below the code's.
func (e *Editor) designProblemRows() []*fluidui.Widget {
	if !e.problemsPanelShown() {
		return nil
	}
	shown, notes := e.shownDesignProblems()
	var rows []*fluidui.Widget
	if len(shown) > 0 {
		rows = append(rows, &fluidui.Widget{ID: "problems:design:head", Parent: "problems:rows", Kind: fluidui.CustomKind, Inert: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), AlignSelf: fluidui.AlignStretch, NoShrink: true}, Paint: paintDesignProblemHead})
	}
	for i, p := range shown {
		row := fmt.Sprintf("problems:design:%d", i)
		rows = append(rows, &fluidui.Widget{ID: row, Parent: "problems:rows", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Height: fluidui.Px(26), AlignSelf: fluidui.AlignStretch, NoShrink: true, Gap: 4}})
		text := problemText(p)
		variant := fluidui.Ghost
		if e.designProblems.cursor == designCursor(p) {
			variant = fluidui.Secondary // where F8 has got to
		}
		rows = append(rows, &fluidui.Widget{ID: row + ":go", Parent: row, Kind: fluidui.ButtonKind, Text: text, Tooltip: text, Size: 12, Variant: variant, Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(26)}, PaintControl: paintDesignProblemRow(p, e.Document.Node(p.Node)), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.NavigateProblem(p)
			}
		}})
		for j, fix := range p.Fixes {
			rows = append(rows, &fluidui.Widget{ID: fmt.Sprintf("%s:fix:%d", row, j), Parent: row, Kind: fluidui.ButtonKind, Text: fix.Title, Tooltip: fixTooltip(fix), Size: 12, Variant: fluidui.Outline, Flex: &fluidui.FlexStyle{Width: fluidui.Px(buttonWidth(fix.Title)), Height: fluidui.Px(24), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.ChooseFix(p, fix)
				}
			}})
		}
	}
	if notes > 0 {
		label := fmt.Sprintf("Show %s", countOf(notes, "note"))
		if e.designProblems.notes {
			label = "Hide the notes"
		}
		rows = append(rows, &fluidui.Widget{ID: "problems:notes", Parent: "problems:rows", Kind: fluidui.ButtonKind, Text: label, Tooltip: "Notes are worth knowing, but change nothing", Size: 12, Variant: fluidui.Ghost, Flex: &fluidui.FlexStyle{Width: fluidui.Px(buttonWidth(label)), Height: fluidui.Px(26), AlignSelf: fluidui.AlignStart, NoShrink: true}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.designProblems.notes = !e.designProblems.notes
				e.problemsShown = ""
			}
		}})
	}
	return rows
}

// buttonWidth is room for a short label at 12px, with the button's padding.
func buttonWidth(label string) float64 { return 7*float64(len([]rune(label))) + 24 }

func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// problemText says a problem in one line, for automation and the tooltip.
func problemText(p viewdoc.Problem) string {
	where := p.Node
	if where == "" {
		where = p.Window
	}
	if where == "" {
		return p.Message
	}
	return where + "  " + p.Message
}

func fixTooltip(fix viewdoc.Fix) string {
	if fix.Value != nil {
		return fix.Title + ": type " + strings.ToLower(fix.Value.Label) + " in the Inspector"
	}
	return fix.Title
}

// designProblemColumns are where the design rows' columns begin: how bad it is, what
// it is about, the component, and what is wrong.
var designProblemColumns = [4]float64{10, 82, 222, 374}

func paintDesignProblemHead(r *fluidui.Renderer, b fluidui.Rect) {
	for i, name := range []string{"Kind", "Area", "Component", "Design problem"} {
		x := b.X + designProblemColumns[i]
		width := b.X + b.W - 10 - x
		if i+1 < len(designProblemColumns) {
			width = designProblemColumns[i+1] - designProblemColumns[i] - 8
		}
		r.Text(fluidui.Rect{X: x, Y: b.Y + (b.H-16)/2, W: max(0, width), H: 16}, name, 11, 600, r.Theme.MutedForeground, false)
	}
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
}

// paintDesignProblemRow draws a design problem in the columns of its head.
func paintDesignProblemRow(p viewdoc.Problem, n *viewdoc.Node) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	kind := map[string]string{viewdoc.SeverityError: "Error", viewdoc.SeverityWarning: "Warning", viewdoc.SeverityInfo: "Note"}[p.Severity]
	component := p.Node
	if n != nil && n.Name != "" {
		component = n.Name
	}
	if component == "" {
		component = p.Window
	}
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		corner := r.Theme.Corner(fluidui.RadiusSM)
		if state.Hovered || state.Pressed {
			r.Fill(b, corner, r.Theme.Muted)
		}
		if state.Focused {
			r.Border(b, corner, 1, r.Theme.Ring)
		}
		y := b.Y + (b.H-18)/2
		cell := func(i int, text string, weight int, ink color.Color) {
			x := b.X + designProblemColumns[i]
			width := b.X + b.W - 10 - x
			if i+1 < len(designProblemColumns) {
				width = designProblemColumns[i+1] - designProblemColumns[i] - 8
			}
			r.Text(fluidui.Rect{X: x, Y: y, W: max(0, width), H: 18}, text, 12, weight, ink, false)
		}
		kindInk := color.Color(r.Theme.MutedForeground)
		if p.Severity == viewdoc.SeverityError {
			kindInk = r.Theme.Destructive
		}
		cell(0, kind, 600, kindInk)
		cell(1, p.Group, 400, r.Theme.MutedForeground)
		cell(2, component, 400, r.Theme.MutedForeground)
		cell(3, p.Message, 400, r.Theme.Foreground)
		return true
	}
}

// NavigateProblem goes to what a problem is about: its window, in Design, with its
// component selected and the property at fault in the Inspector.
func (e *Editor) NavigateProblem(p viewdoc.Problem) {
	window := p.Window
	if window == "" && p.Node != "" {
		window = e.windowOf(p.Node)
	}
	if window != "" && window != e.Document.WindowID {
		e.Document.WindowID = window
		e.Document.Select(e.Document.CurrentWindow().Root.ID, false)
		e.refresh()
	}
	if e.stage != stageDesign {
		e.ShowStage(stageDesign)
	}
	if p.Group == viewdoc.GroupLogic && !viewdoc.IsViewFile(e.Path) {
		e.navigateLogicIssue(viewdoc.Issue{NodeID: p.Node, Message: p.Message}) // its Logic tab; a view's logic is Go
		return
	}
	if p.Node != "" && e.Document.Node(p.Node) != nil {
		e.selectNode(p.Node)
		if p.Property != "" {
			e.inspectorFocus = "property:" + p.Property
		}
	}
	e.Status = p.Message
	e.inspectorDirty = true
}

// windowOf is the window a node is in.
func (e *Editor) windowOf(id string) string {
	for _, w := range e.Document.Project.Windows {
		found := false
		w.Root.Walk(func(n *viewdoc.Node) bool {
			found = found || n.ID == id
			return !found
		})
		if found {
			return w.ID
		}
	}
	return ""
}

// ChooseFix is pressing a fix's button. A fix that needs words goes to the property
// for the person to type them, as the fix's title says; any other is applied.
func (e *Editor) ChooseFix(p viewdoc.Problem, fix viewdoc.Fix) {
	if fix.Value != nil && fix.Property != "" && p.Node != "" {
		e.NavigateProblem(viewdoc.Problem{Window: p.Window, Node: p.Node, Property: fix.Property, Message: fixTooltip(fix)})
		return
	}
	value := ""
	if fix.Value != nil {
		value = fix.Value.Suggestion
	}
	if _, err := e.ApplyFix(viewdoc.FixRequest{Problem: p.ID, Fix: fix.ID, Value: value}); err != nil {
		e.report(err)
	}
}

// ApplyFix applies a fix to the open project as one edit, which Undo takes back, and
// selects what it added.
func (e *Editor) ApplyFix(request viewdoc.FixRequest) (viewdoc.FixResult, error) {
	next, result, err := viewdoc.ApplyFix(e.Document.Project, e.designCheckOptions(), request)
	if err != nil {
		return result, err
	}
	if err := e.Document.ReplaceProject(result.Title, next); err != nil {
		return result, err
	}
	if result.Node != "" {
		e.Document.WindowID = e.windowOf(result.Node)
		e.Document.Select(result.Node, false)
	}
	e.refresh()
	e.problemsShown = ""
	if result.Applied > 1 {
		e.Status = fmt.Sprintf("%s: fixed %d problems", result.Title, result.Applied)
	} else {
		e.Status = result.Title
	}
	return result, nil
}
