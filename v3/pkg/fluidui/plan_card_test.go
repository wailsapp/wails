package fluidui

import (
	"strings"
	"testing"
)

const shortPlan = "## Rename the flag\n\n1. Rename `--cfg` to `--config`.\n2. Keep `--cfg` as an alias.\n3. Update the README."

func longPlan() string {
	var b strings.Builder
	b.WriteString("# Fix config defaults\n\nThe loader applies defaults too late.\n\n## Steps\n\n")
	for i := 1; i <= 24; i++ {
		b.WriteString("1. Step that changes something in the loader\n")
	}
	return b.String()
}

func addPlanCard(t *testing.T, props PlanCardProps) (*UI, *PlanCard) {
	t.Helper()
	ui := NewUI()
	r, _ := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	var plan *PlanCard
	if err := ui.AddTree(idFlexColumn("timeline", idNewPlanCard("plan", props).Into(&plan)).Size(560, 2000)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 560, 2000)
	layoutAt(t, ui, 560, 2000)
	return ui, plan
}

func TestPlanCardValidation(t *testing.T) {
	for name, element := range map[string]Element{
		"empty ID":      idNewPlanCard("", PlanCardProps{}),
		"button value":  idNewPlanCard("p", PlanCardProps{Buttons: []PlanAction{{Label: "Go"}}}),
		"button label":  idNewPlanCard("p", PlanCardProps{Buttons: []PlanAction{{Value: "go"}}}),
		"action values": idNewPlanCard("p", PlanCardProps{Actions: []SelectOption{{Label: "Copy"}}}),
	} {
		if element.Err() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if idNewPlanCard("p", PlanCardProps{Actions: []SelectOption{{Kind: MenuSeparator}, {Value: "copy", Label: "Copy"}}}).Err() != nil {
		t.Fatal("a separator needs no value")
	}
}

func TestPlanTitleComesFromTheFirstHeading(t *testing.T) {
	for _, c := range []struct{ text, title, body string }{
		{"# Plan A\n\nDo it.", "Plan A", "Do it."},
		{"Intro.\n\n## Steps ##\n1. One", "Steps", "Intro.\n\n1. One"},
		{"```\n# not a heading\n```\n### Real", "Real", "```\n# not a heading\n```"},
		{"#hashtag only\n\nText", "", "#hashtag only\n\nText"},
		{"    # indented code\nText", "", "# indented code\nText"},
	} {
		title, body := planTitle(c.text)
		if title != c.title || body != c.body {
			t.Errorf("planTitle(%q) = %q, %q; want %q, %q", c.text, title, body, c.title, c.body)
		}
	}
	if got := planHeadings("## Steps\n```\n## code\n```\n#### Deep\n# Top"); got != "##### Steps\n```\n## code\n```\n###### Deep\n#### Top" {
		t.Fatalf("planHeadings = %q", got)
	}
	if got := planPreview("a\n\nb\n```go\nc\nd\n```\ne", 4); got != "a\n\nb\n```go\nc\n```" {
		t.Fatalf("planPreview = %q: it keeps four lines with text and closes the code block it cuts", got)
	}
}

func TestPlanCardShortPlan(t *testing.T) {
	ui, plan := addPlanCard(t, PlanCardProps{Text: shortPlan})
	if plan.Title() != "Rename the flag" || plan.Long() || !plan.Expanded() {
		t.Fatalf("title %q long %v", plan.Title(), plan.Long())
	}
	if ui.Visible("plan::toggle") || ui.Visible("plan::fade") {
		t.Fatal("a short plan has nothing to collapse")
	}
	view, _ := ui.Lookup("plan::markdown::content")
	if view == nil || strings.Contains(*view.Accessibility.Label, "Rename the flag") || !strings.Contains(*view.Accessibility.Label, "Keep `--cfg`") {
		t.Fatalf("the body should hold the plan without its title heading: %v", view)
	}
	root, _ := ui.Bounds("plan")
	header, _ := ui.Bounds("plan::header")
	badge, _ := ui.Bounds("plan::badge")
	title, _ := ui.Bounds("plan::title")
	body, _ := ui.Bounds("plan::body")
	if header.X != root.X+16 || header.Y != root.Y+16 || header.W != root.W-32 {
		t.Fatalf("root %+v header %+v: the card is padded 16 on every side", root, header)
	}
	if badge.X != header.X || title.X <= badge.X+badge.W || body.Y < header.Y+header.H || body.H < 40 {
		t.Fatalf("badge %+v title %+v body %+v", badge, title, body)
	}
	if _, ok := ui.Lookup("plan::actions"); ok {
		t.Fatal("a card with no actions shows a menu")
	}
	if _, ok := ui.Lookup("plan::footer"); ok {
		t.Fatal("a card with no buttons has a footer")
	}
	if ui.HasPendingTimers() {
		t.Fatal("a resting plan asks for frames")
	}
}

func TestPlanCardWithoutHeading(t *testing.T) {
	_, plan := addPlanCard(t, PlanCardProps{Text: "Just do the obvious thing."})
	if plan.Title() != "Proposed plan" {
		t.Fatalf("title %q", plan.Title())
	}
}

func TestPlanCardLongPlanCollapses(t *testing.T) {
	ui, plan := addPlanCard(t, PlanCardProps{Text: longPlan()})
	if !plan.Long() || plan.Expanded() || !ui.Visible("plan::toggle") || !ui.Visible("plan::fade") {
		t.Fatal("a long plan starts collapsed, with a fade and a button")
	}
	toggle, _ := ui.Lookup("plan::toggle")
	if toggle.Text != "Expand plan" || toggle.Variant != Outline {
		t.Fatalf("toggle %q %v", toggle.Text, toggle.Variant)
	}
	collapsed, _ := ui.Bounds("plan::body")
	fade, _ := ui.Bounds("plan::fade")
	content, _ := ui.Bounds("plan::content")
	if fade.Y+fade.H != content.Y+content.H || fade.W != content.W || fade.H != planCardFadeHeight {
		t.Fatalf("fade %+v content %+v: the fade covers the foot of the body", fade, content)
	}
	if hit := ui.hit(fade.X+fade.W/2, fade.Y+fade.H/2); hit == nil || hit.ID == "plan::fade" {
		t.Fatalf("the fade takes presses meant for the plan beneath: %v", hit)
	}
	row, _ := ui.Bounds("plan::toggle-row")
	button, _ := ui.Bounds("plan::toggle")
	if d := (button.X + button.W/2) - (row.X + row.W/2); d > .5 || d < -.5 {
		t.Fatalf("the toggle is not centred: %+v in %+v", button, row)
	}
	clickWidget(t, ui, "plan::toggle")
	layoutAt(t, ui, 560, 2000)
	layoutAt(t, ui, 560, 2000)
	expanded, _ := ui.Bounds("plan::body")
	if !plan.Expanded() || ui.Visible("plan::fade") || toggle.Text != "Collapse plan" || expanded.H <= collapsed.H*1.5 {
		t.Fatalf("expanding: body %v -> %v", collapsed.H, expanded.H)
	}
	if err := ui.Focus("plan::toggle"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if plan.Expanded() || ui.focused != "plan::toggle" {
		t.Fatal("Enter on Collapse plan collapses it and keeps the keyboard on the button")
	}
	ui.KeyDown(KeySpace, false)
	if !plan.Expanded() {
		t.Fatal("Space on Expand plan")
	}
}

func TestPlanCardLongByCharacters(t *testing.T) {
	_, plan := addPlanCard(t, PlanCardProps{Text: "# One line\n\n" + strings.Repeat("word ", 200)})
	if !plan.Long() || plan.Expanded() {
		t.Fatal("a plan over 900 characters is long")
	}
}

func TestPlanCardActions(t *testing.T) {
	var heard []string
	ui, _ := addPlanCard(t, PlanCardProps{Text: shortPlan,
		Actions:  []SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons:  []PlanAction{{Value: "revise", Label: "Keep planning"}, {Value: "implement", Label: "Implement plan", Primary: true}},
		OnAction: func(v string) { heard = append(heard, v) }})
	keep, _ := ui.Lookup("plan::button:0")
	implement, _ := ui.Lookup("plan::button:1")
	if keep.Variant != Outline || implement.Variant != Default {
		t.Fatal("the primary button is the default one")
	}
	kb, _ := ui.Bounds("plan::button:0")
	ib, _ := ui.Bounds("plan::button:1")
	root, _ := ui.Bounds("plan")
	if ib.X+ib.W != root.X+root.W-16 || kb.X+kb.W+8 != ib.X || kb.H != 32 {
		t.Fatalf("keep %+v implement %+v: buttons sit at the card's foot, to the right", kb, ib)
	}
	clickWidget(t, ui, "plan::button:1")
	if err := ui.Focus("plan::button:0"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	menu, _ := ui.Lookup("plan::actions")
	ui.openSelect(menu)
	ui.chooseSelect(0)
	if strings.Join(heard, " ") != "implement revise copy" {
		t.Fatalf("OnAction heard %v", heard)
	}
	header, _ := ui.Bounds("plan::header")
	mb, _ := ui.Bounds("plan::actions")
	if mb.X+mb.W != header.X+header.W || mb.W != 28 || mb.H != 28 {
		t.Fatalf("menu %+v: a small trigger at the header's end", mb)
	}
	if node := accessibleNode(t, ui, "plan::actions"); node.Name != "Plan actions" {
		t.Fatalf("the menu is named %q", node.Name)
	}
}

func TestPlanCardIsAGroupNamedByItsTitle(t *testing.T) {
	ui, plan := addPlanCard(t, PlanCardProps{Text: shortPlan})
	if node := accessibleNode(t, ui, "plan"); node.Role != AccessibilityGroup || node.Name != "Plan: Rename the flag" {
		t.Fatalf("node %+v", node)
	}
	plan.SetText("# Another plan\n\nDo something else.")
	if node := accessibleNode(t, ui, "plan"); node.Name != "Plan: Another plan" {
		t.Fatalf("node %+v", node)
	}
}

func TestPlanCardSetText(t *testing.T) {
	ui, plan := addPlanCard(t, PlanCardProps{Text: shortPlan})
	plan.SetText(longPlan())
	layoutAt(t, ui, 560, 2000)
	if plan.Text() != longPlan() || plan.Title() != "Fix config defaults" || !plan.Long() || plan.Expanded() || !ui.Visible("plan::toggle") {
		t.Fatal("a plan that grows long collapses")
	}
	if title, _ := ui.Lookup("plan::title"); title.Text != "Fix config defaults" {
		t.Fatalf("title %q", title.Text)
	}
	view, _ := ui.Lookup("plan::markdown::content")
	if strings.Count(*view.Accessibility.Label, "Step that changes") != 8 {
		t.Fatalf("collapsed, the body shows the first ten lines: %q", *view.Accessibility.Label)
	}
	plan.SetExpanded(true)
	if strings.Count(*view.Accessibility.Label, "Step that changes") != 24 {
		t.Fatal("expanded, the body shows the whole plan")
	}
	plan.SetText(longPlan() + "1. One more\n")
	if !plan.Expanded() {
		t.Fatal("a plan the user expanded stays expanded as it grows")
	}
}

func TestPlanCardControllerBeforeMount(t *testing.T) {
	var plan *PlanCard
	element := idNewPlanCard("plan", PlanCardProps{Text: shortPlan}).Into(&plan)
	plan.SetText(longPlan())
	plan.SetExpanded(true)
	if plan.Title() != "Fix config defaults" || !plan.Expanded() {
		t.Fatal("the controller works before mounting")
	}
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("timeline", element).Size(560, 2000)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 560, 2000)
	view, _ := ui.Lookup("plan::markdown::content")
	if view == nil || strings.Count(*view.Accessibility.Label, "Step that changes") != 24 {
		t.Fatal("the mounted body is not the plan set before mounting")
	}
	if toggle, _ := ui.Lookup("plan::toggle"); toggle.Text != "Collapse plan" {
		t.Fatalf("toggle %q", toggle.Text)
	}
	added, err := ui.AddPlanCard("second", PlanCardProps{Text: "Short."})
	if err != nil || added.Root().ID != "second" {
		t.Fatalf("AddPlanCard: %v", err)
	}
}
