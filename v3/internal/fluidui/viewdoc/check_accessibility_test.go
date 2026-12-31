package viewdoc

import (
	"encoding/json"
	"errors"
	"image/color"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func accessProject(children ...*Node) *Project {
	return &Project{Version: SchemaVersion, Windows: []*Window{{ID: "main", Name: "Main", Title: "Main", Width: 480, Height: 360,
		Root: &Node{ID: "page", Type: "page", Children: children}}}}
}

func node(id, kind string, props map[string]any, children ...*Node) *Node {
	return &Node{ID: id, Type: kind, Props: props, Children: children}
}

// heading keeps the outline check quiet in tests about something else.
func heading() *Node { return node("title", "heading", map[string]any{"text": "Title", "level": 1.}) }

func problemsAbout(problems []Problem, nodeID string) []Problem {
	var out []Problem
	for _, p := range problems {
		if p.Node == nodeID {
			out = append(out, p)
		}
	}
	return out
}

func codes(problems []Problem) []string {
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i] = p.Code
	}
	return out
}

func onlyProblem(t *testing.T, problems []Problem, nodeID, code string) Problem {
	t.Helper()
	about := problemsAbout(problems, nodeID)
	if len(about) != 1 || about[0].Code != code {
		t.Fatalf("problems about %q: %v, want one %s (all: %+v)", nodeID, codes(about), code, problems)
	}
	return about[0]
}

func TestControlsWithoutNamesAreReported(t *testing.T) {
	project := accessProject(heading(),
		node("save", "button", map[string]any{"label": ""}),
		node("more", "iconbutton", map[string]any{"icon": "ellipsis"}),
		node("photo", "image", map[string]any{"src": "a.png"}),
		node("docs", "link", map[string]any{"text": ""}),
		node("empty", "heading", map[string]any{"text": "", "level": 2.}),
		node("menu", "dropdown", map[string]any{"label": ""}),
	)
	problems := CheckDesign(project, DesignOptions{Views: true})
	for id, fix := range map[string]string{"save": FixSetLabel, "more": FixSetTitle, "photo": FixSetAlt, "docs": FixSetText, "empty": FixSetText, "menu": FixSetLabel} {
		p := onlyProblem(t, problems, id, CodeAccessibleName)
		if len(p.Fixes) != 1 || p.Fixes[0].ID != fix || p.Fixes[0].Value == nil {
			t.Fatalf("%s offers %+v, want %s with a value", id, p.Fixes, fix)
		}
		if p.Severity != SeverityWarning || p.Group != GroupAccessibility || p.Window != "main" || p.ID == "" {
			t.Fatalf("%s: %+v", id, p)
		}
	}
}

func TestANamedDesignHasNoAccessibilityProblems(t *testing.T) {
	project := accessProject(heading(),
		node("save", "button", map[string]any{"label": "Save"}),
		node("more", "iconbutton", map[string]any{"icon": "ellipsis", "title": "More"}),
		node("photo", "image", map[string]any{"src": "a.png", "alt": "A lighthouse"}),
		node("name", "input", map[string]any{"label": "Name"}),
		node("agree", "checkbox", map[string]any{"label": "I agree"}),
	)
	if problems := CheckDesign(project, DesignOptions{Views: true}); len(problems) != 0 {
		t.Fatalf("problems in a named design: %+v", problems)
	}
}

// A bound property shows the model's value, so it is not empty however the file
// leaves it.
func TestABoundNameCounts(t *testing.T) {
	title := node("greeting", "heading", map[string]any{"text": "", "level": 1.})
	title.Extra = map[string]json.RawMessage{"bindings": json.RawMessage(`{"text":{"source":"prefs.name","mode":"one-way"}}`)}
	if bindings, err := title.Bindings(); err != nil || len(bindings) != 1 {
		t.Fatalf("bindings %v, %v", bindings, err)
	}
	problems := CheckDesign(accessProject(title), DesignOptions{Views: true})
	if about := problemsAbout(problems, "greeting"); len(about) != 0 {
		t.Fatalf("a bound heading is reported: %+v", about)
	}
}

// A control needs its own label in a view, where an application ignores a label
// component's for; in Constructor's own projects the label component names it.
func TestAControlNeedsItsOwnLabelInAView(t *testing.T) {
	project := func() *Project {
		return accessProject(heading(),
			node("email-label", "label", map[string]any{"text": "Email", "for": "email"}),
			node("email", "input", map[string]any{"placeholder": "you@example.com"}),
		)
	}
	p := onlyProblem(t, CheckDesign(project(), DesignOptions{Views: true}), "email", CodeControlLabel)
	if len(p.Fixes) != 1 || p.Fixes[0].ID != FixSetLabel || p.Fixes[0].Value.Suggestion != "you@example.com" {
		t.Fatalf("label fix %+v", p.Fixes)
	}
	if !strings.Contains(p.Message, "placeholder is not a label") {
		t.Fatalf("message %q", p.Message)
	}
	if about := problemsAbout(CheckDesign(project(), DesignOptions{}), "email"); len(about) != 0 {
		t.Fatalf("a label component's for does not count in a project: %+v", about)
	}
}

func TestSettingALabelFixesItInOneChange(t *testing.T) {
	project := accessProject(heading(), node("name", "input", nil))
	problem := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "name", CodeControlLabel)
	next, result, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Problem: problem.ID, Fix: FixSetLabel, Value: "Name"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Applied != 1 || result.Problem != problem.ID || result.Fix != FixSetLabel {
		t.Fatalf("result %+v", result)
	}
	if got := next.Windows[0].Root.Children[1].Props["label"]; got != "Name" {
		t.Fatalf("label %v", got)
	}
	if project.Windows[0].Root.Children[1].Props != nil {
		t.Fatal("ApplyFix changed the project it was given")
	}
	if left := CheckDesign(next, DesignOptions{Views: true}); len(left) != 0 {
		t.Fatalf("still reported: %+v", left)
	}
}

// Each fix with words sets the property it is about, and the problem goes.
func TestEachValueFixSetsItsProperty(t *testing.T) {
	for _, c := range []struct{ id, kind, fix, property string }{
		{"save", "button", FixSetLabel, "label"},
		{"more", "iconbutton", FixSetTitle, "title"},
		{"docs", "link", FixSetText, "text"},
		{"photo", "image", FixSetAlt, "alt"},
		{"name", "input", FixSetLabel, "label"},
	} {
		project := accessProject(heading(), node(c.id, c.kind, map[string]any{c.property: ""}))
		next, result, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Node: c.id, Fix: c.fix, Value: "  Words  "})
		if err != nil {
			t.Fatalf("%s: %v", c.fix, err)
		}
		if got := next.Windows[0].Root.Children[1].Props[c.property]; got != "Words" || result.Applied != 1 {
			t.Fatalf("%s on a %s set %s to %v", c.fix, c.kind, c.property, got)
		}
		if left := problemsAbout(CheckDesign(next, DesignOptions{Views: true}), c.id); len(left) != 0 {
			t.Fatalf("%s left %+v", c.fix, left)
		}
		if project.Windows[0].Root.Children[1].Props[c.property] != "" {
			t.Fatalf("%s changed the project it was given", c.fix)
		}
	}
}

func TestFixesAreRefusedWhenTheyCannotApply(t *testing.T) {
	locked := node("photo", "image", map[string]any{"src": "a.png"})
	locked.Locked = true
	project := accessProject(heading(), node("name", "input", nil), locked)
	options := DesignOptions{Views: true}
	label := onlyProblem(t, CheckDesign(project, options), "name", CodeControlLabel)
	for name, request := range map[string]FixRequest{
		"no value":           {Problem: label.ID, Fix: FixSetLabel},
		"stale problem":      {Problem: "accessibility.label:main:gone:1", Fix: FixSetLabel, Value: "x"},
		"no such fix":        {Problem: label.ID, Fix: FixSetAlt, Value: "x"},
		"all of a value fix": {Problem: label.ID, Fix: FixSetLabel, Value: "x", All: true},
		"locked":             {Node: "photo", Fix: FixSetAlt, Value: "A photo"},
		"nothing named":      {Fix: FixSetLabel, Value: "x"},
	} {
		if _, _, err := ApplyFix(project, options, request); err == nil {
			t.Fatalf("%s: applied", name)
		} else if name == "stale problem" && !errors.Is(err, ErrStaleProblem) {
			t.Fatalf("stale: %v", err)
		}
	}
	if _, _, err := ApplyFix(project, options, FixRequest{Node: "name", Fix: FixSetLabel, Value: "Name"}); err != nil {
		t.Fatalf("by node: %v", err)
	}
}

func TestAWindowWithoutAHeadingGetsOneAtTheTop(t *testing.T) {
	project := accessProject(node("note", "text", map[string]any{"text": "Hello"}))
	problems := CheckDesign(project, DesignOptions{Views: true})
	if len(problems) != 1 || problems[0].Code != CodeHeadings || problems[0].Node != "" {
		t.Fatalf("problems %+v", problems)
	}
	fix := problems[0].Fixes[0]
	if fix.ID != FixAddHeading || fix.Value.Suggestion != "Main" {
		t.Fatalf("fix %+v", fix)
	}
	next, result, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Window: "main", Fix: FixAddHeading, Value: "Welcome"})
	if err != nil {
		t.Fatal(err)
	}
	first := next.Windows[0].Root.Children[0]
	if result.Node != first.ID || first.Type != "heading" || first.Props["text"] != "Welcome" || first.Props["level"] != 1. {
		t.Fatalf("added %+v, result %+v", first, result)
	}
	if left := CheckDesign(next, DesignOptions{Views: true}); len(left) != 0 {
		t.Fatalf("still reported: %+v", left)
	}
}

func TestHeadingLevelsThatSkipAreClosedUpKeepingTheirSize(t *testing.T) {
	project := accessProject(heading(),
		node("a", "heading", map[string]any{"text": "A", "level": 3.}),
		node("b", "heading", map[string]any{"text": "B", "level": 1.}),
		node("c", "heading", map[string]any{"text": "C", "level": 4.}),
	)
	problems := CheckDesign(project, DesignOptions{Views: true})
	a := onlyProblem(t, problems, "a", CodeHeadings)
	onlyProblem(t, problems, "c", CodeHeadings)
	if !a.Fixes[0].All || a.Fixes[0].ID != FixSetHeadingLevel {
		t.Fatalf("fix %+v", a.Fixes)
	}
	next, result, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Problem: a.ID, Fix: FixSetHeadingLevel, All: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Applied != 2 {
		t.Fatalf("applied %d", result.Applied)
	}
	children := next.Windows[0].Root.Children
	if children[1].Props["level"] != 2. || children[1].Style["font-size"] != "24px" || children[3].Props["level"] != 2. || children[3].Style["font-size"] != "20px" {
		t.Fatalf("headings %+v %+v", children[1], children[3])
	}
	if left := CheckDesign(next, DesignOptions{Views: true}); len(left) != 0 {
		t.Fatalf("still reported: %+v", left)
	}
}

// Closing up one gap moves the headings after it, so All checks again after each fix.
func TestClosingUpHeadingsFollowsTheOutlineAsItChanges(t *testing.T) {
	project := accessProject(heading(),
		node("a", "heading", map[string]any{"text": "A", "level": 3.}),
		node("b", "heading", map[string]any{"text": "B", "level": 5.}),
	)
	a := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "a", CodeHeadings)
	next, result, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Problem: a.ID, Fix: FixSetHeadingLevel, All: true})
	if err != nil {
		t.Fatal(err)
	}
	children := next.Windows[0].Root.Children
	if result.Applied != 2 || children[1].Props["level"] != 2. || children[2].Props["level"] != 3. {
		t.Fatalf("applied %d, levels %v and %v", result.Applied, children[1].Props["level"], children[2].Props["level"])
	}
	if children[2].Style["font-size"] != "18px" {
		t.Fatalf("the level-5 heading did not keep its size: %v", children[2].Style)
	}
	if left := CheckDesign(next, DesignOptions{Views: true}); len(left) != 0 {
		t.Fatalf("still reported: %+v", left)
	}
}

func TestLowContrastTextOffersTheNearestColourThatReads(t *testing.T) {
	faint := node("faint", "text", map[string]any{"text": "Hard to read"})
	faint.Style = map[string]string{"color": "#bbbbbb"}
	plain := node("plain", "text", map[string]any{"text": "Theme colours"})
	project := accessProject(heading(), faint, plain)
	problems := CheckDesign(project, DesignOptions{Views: true})
	p := onlyProblem(t, problems, "faint", CodeContrast)
	if len(problemsAbout(problems, "plain")) != 0 {
		t.Fatal("the theme's own colours are checked")
	}
	if len(p.Fixes) != 1 || p.Fixes[0].ID != FixSetTextColour {
		t.Fatalf("fixes %+v", p.Fixes)
	}
	next, _, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Node: "faint", Fix: FixSetTextColour})
	if err != nil {
		t.Fatal(err)
	}
	colour, ok := parseColor(next.Windows[0].Root.Children[1].Style["color"], designTheme(next, DesignOptions{}))
	if !ok || ContrastRatio(colour, color.NRGBA{R: 255, G: 255, B: 255, A: 255}) < contrastNormal-0.3 {
		t.Fatalf("colour %v", next.Windows[0].Root.Children[1].Style)
	}
	if left := problemsAbout(CheckDesign(next, DesignOptions{Views: true}), "faint"); len(left) != 0 {
		t.Fatalf("still reported: %+v", left)
	}
}

func TestContrastRatioMatchesTheStandard(t *testing.T) {
	black, white := color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if got := ContrastRatio(black, white); got < 20.99 || got > 21.01 {
		t.Fatalf("black on white %.3f", got)
	}
	if got := ContrastRatio(white, white); got != 1 {
		t.Fatalf("white on white %.3f", got)
	}
	grey := color.NRGBA{R: 0x76, G: 0x76, B: 0x76, A: 255}
	if got := ContrastRatio(grey, white); got < 4.5 || got > 4.6 {
		t.Fatalf("#767676 on white %.3f", got)
	}
}

// An ID stays while its problem is reported, so a fix chosen from an earlier check
// still finds it after something else changes.
func TestProblemIDsSurviveOtherEdits(t *testing.T) {
	project := accessProject(heading(), node("name", "input", nil))
	before := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "name", CodeControlLabel)
	project.Windows[0].Root.Children = append(project.Windows[0].Root.Children, node("note", "text", map[string]any{"text": "More"}))
	after := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "name", CodeControlLabel)
	if before.ID != after.ID {
		t.Fatalf("ID changed from %s to %s", before.ID, after.ID)
	}
}

// A problem's ID is about what it concerns, not its words, which can change with it.
func TestRenamingAWindowKeepsItsProblemsIDs(t *testing.T) {
	project := accessProject(node("note", "text", map[string]any{"text": "No heading here"}))
	before := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "", CodeHeadings)
	project.Windows[0].Name, project.Windows[0].Title = "Settings", "Settings"
	after := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "", CodeHeadings)
	if before.ID != after.ID {
		t.Fatalf("ID changed from %s to %s", before.ID, after.ID)
	}
	if _, _, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Problem: before.ID, Fix: FixAddHeading, Value: "Settings"}); err != nil {
		t.Fatalf("the earlier ID no longer applies: %v", err)
	}
}

// In a Constructor project a label component names its control, but not an empty one.
func TestAnEmptyLabelNamesNothing(t *testing.T) {
	project := accessProject(heading(),
		node("email", "input", map[string]any{"label": "", "placeholder": ""}),
		node("caption", "label", map[string]any{"text": "", "for": "email"}),
	)
	onlyProblem(t, CheckDesign(project, DesignOptions{}), "email", CodeControlLabel)
	project.Windows[0].Root.Children[2].Props["text"] = "Email"
	if left := problemsAbout(CheckDesign(project, DesignOptions{}), "email"); len(left) != 0 {
		t.Fatalf("a label with words still leaves the control unnamed: %+v", left)
	}
}

func TestAProjectThatCannotLoadHasNoDesignProblems(t *testing.T) {
	if got := CheckDesign(&Project{Version: SchemaVersion}, DesignOptions{}); got == nil || len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestDesignChecksRegisterOnce(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a second check under one name was accepted")
		}
	}()
	RegisterDesignCheck("accessibility", func(*Project, *DesignContext) []Problem { return nil })
}

// The compiled window is checked too, for what the design's own checks cannot see: a
// search field has no label of its own, and with no placeholder it has no name.
func TestTheCompiledWindowIsChecked(t *testing.T) {
	project := accessProject(heading(), node("find", "search", map[string]any{"placeholder": ""}))
	p := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "find", CodeExposedName)
	if !strings.Contains(p.Message, "text field with no name") {
		t.Fatalf("message %q", p.Message)
	}
	compiled := 0
	options := DesignOptions{Views: true, Compile: func(w *Window) ([]*fluidui.Widget, []Issue, error) {
		compiled++
		return BuildWidgets(w, "", false)
	}}
	CheckDesign(project, options)
	if compiled != 1 {
		t.Fatalf("the window was compiled %d times", compiled)
	}
}

// What compiling a window says is listed with the rest, and a note is only a note.
func TestRenderNotesAreListed(t *testing.T) {
	project := accessProject(heading(), node("save", "button", map[string]any{"label": "Save"}))
	options := DesignOptions{Views: true, Compile: func(w *Window) ([]*fluidui.Widget, []Issue, error) {
		widgets, _, err := BuildWidgets(w, "", false)
		return widgets, []Issue{{NodeID: "save", Property: "variant", Message: "variant is odd"}, {NodeID: "save", Message: "works with less", Note: true}}, err
	}}
	problems := CheckDesign(project, options)
	if len(problems) != 2 || problems[0].Code != CodeRenderProperty || problems[0].Severity != SeverityWarning || problems[0].Property != "variant" ||
		problems[1].Code != CodeRenderNote || problems[1].Severity != SeverityInfo || problems[1].Group != GroupLayout {
		t.Fatalf("problems %+v", problems)
	}
	broken := DesignOptions{Compile: func(*Window) ([]*fluidui.Widget, []Issue, error) { return nil, nil, errors.New("no root") }}
	if got := CheckDesign(project, DesignOptions{}); len(got) != 0 {
		t.Fatalf("notes from a compile without the host's services: %+v", got)
	}
	if got := CheckDesign(project, broken); len(got) != 1 || got[0].Code != CodeRenderFailed || got[0].Severity != SeverityError {
		t.Fatalf("a window that cannot be drawn: %+v", got)
	}
}

// The check asks a search field with no name for a label, as it asks an input, and a
// search field used to take none: validation refused the label the check asked for.
// It takes a label and help text as an input does, the check's fix sets one, starting
// from the placeholder, and once it is set the field is named.
func TestASearchFieldTakesTheLabelTheCheckAsksFor(t *testing.T) {
	project := accessProject(heading(), node("find", "search", map[string]any{"placeholder": "Search contacts…"}))
	p := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "find", CodeExposedName)
	if !strings.Contains(p.Message, "Set its label.") || len(p.Fixes) != 1 || p.Fixes[0].ID != FixSetLabel || p.Fixes[0].Value == nil || p.Fixes[0].Value.Suggestion != "Search contacts" {
		t.Fatalf("the search field's problem is %+v", p)
	}
	next, _, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Problem: p.ID, Fix: FixSetLabel, Value: "Find a contact"})
	if err != nil {
		t.Fatal(err)
	}
	if left := problemsAbout(CheckDesign(next, DesignOptions{Views: true}), "find"); len(left) != 0 {
		t.Fatalf("a labelled search field: %+v", left)
	}
	labelled := next.Windows[0].Root.Children[1]
	labelled.Props["helpText"] = "By name or email"
	if issues := ValidateNode(labelled); len(issues) > 0 {
		t.Fatalf("a search field with a label and help text does not validate: %v", issues)
	}
	widgets, _, err := BuildWidgets(next.Windows[0], "", false)
	if err != nil {
		t.Fatal(err)
	}
	tree := fluidui.NewUI()
	for _, w := range widgets {
		if err := tree.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	named := false
	for _, n := range tree.AccessibilityTree() {
		named = named || n.Role == fluidui.AccessibilityTextField && n.Name == "Find a contact"
	}
	if !named {
		t.Fatal("the labelled search field is not named by its label")
	}
}
