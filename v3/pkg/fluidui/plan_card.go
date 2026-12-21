package fluidui

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// PlanAction is a button at the foot of a PlanCard, such as "Implement plan".
// Value is what OnAction receives and Label is what the user reads; both are
// required. Primary draws it as the default button, for the action most people
// take.
type PlanAction struct {
	Value, Label string
	Primary      bool
}

// PlanCardProps configures a PlanCard. Text is the plan in Markdown, such as
// the plan an agent proposes before it starts work. Actions fill a "⋯" menu in
// the card's header, for things to do with the plan, such as copying it.
// Buttons sit at its foot, for what to do next, such as "Implement plan" and
// "Keep planning". OnAction receives the Value of the menu item or button the
// user chooses. Expanded starts a long plan open.
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}

// PlanCard is a plan an agent proposes, as a card in its timeline: a title, the
// plan in Markdown, and what the user can do with it.
type PlanCard struct {
	ui                *UI
	root, title, body *Widget
	fade, toggleRow   *Widget
	toggle, menu      *Widget
	view              *MarkdownView
	text, heading     string
	shown             string
	label             string
	expanded, long    bool
}

// A plan longer than planCardLongLines lines or planCardLongChars characters
// starts collapsed, showing its first planCardPreviewLines lines.
const (
	planCardLongLines    = 20
	planCardLongChars    = 900
	planCardPreviewLines = 10
	planCardFadeHeight   = 72
)

// AddPlanCard is NewPlanCard followed by AddTree.
func (ui *UI) AddPlanCard(id string, props PlanCardProps) (*PlanCard, error) {
	return addMounted[*PlanCard](ui, idNewPlanCard(id, props))
}

// NewPlanCard is a card holding a plan written in Markdown. Its header is a
// "Plan" badge and a title: the plan's first heading, which is then left out
// of the body, or "Proposed plan" when it has none. A long plan, over 20 lines
// or 900 characters, starts collapsed to its first ten lines, fading into the
// card, with an "Expand plan" button beneath to show it all and "Collapse
// plan" to fold it again. The body can be selected and copied, and its links
// and tables work as in any MarkdownView. Use Into to reach its *PlanCard:
//
//	var plan *fluidui.PlanCard
//	fluidui.NewPlanCard(fluidui.PlanCardProps{
//		Text:    proposal,
//		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
//		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
//		OnAction: func(value string) {
//			if value == "copy" {
//				_ = view.Clipboard.WriteText(plan.Text())
//			}
//		},
//	}).Into(&plan)
func NewPlanCard(props PlanCardProps) Element {
	return idNewPlanCard(placeholderID(), props)
}

// idNewPlanCard is NewPlanCard with the ID it is given.
func idNewPlanCard(id string, props PlanCardProps) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("plan card requires an ID"))
	}
	for i, action := range props.Buttons {
		if strings.TrimSpace(action.Value) == "" || strings.TrimSpace(action.Label) == "" {
			return failedElement(id, fmt.Errorf("plan card %q: button %d needs a value and a label", id, i))
		}
	}
	for i, action := range props.Actions {
		if action.Kind == MenuItem && strings.TrimSpace(action.Value) == "" {
			return failedElement(id, fmt.Errorf("plan card %q: action %d has no value", id, i))
		}
	}
	p := &PlanCard{ui: unmounted, expanded: props.Expanded}
	onAction := props.OnAction
	act := func(e Event) {
		if value, ok := e.Value.(string); ok && e.Type == Click && onAction != nil {
			onAction(value)
		}
	}

	p.root = &Widget{ID: id, Kind: FlexKind,
		Flex:          &FlexStyle{Direction: Column, Gap: 12, Width: Percent(100), Padding: AllEdges(16), NoShrink: true},
		Accessibility: &AccessibilityOptions{Role: AccessibilityGroup, Label: &p.label}}
	p.root.component = &componentHooks{name: "plan card", paint: func(r *Renderer, _ *Widget, b Rect) {
		radius := r.Theme.Corner(RadiusXL)
		r.Fill(b, radius, r.Theme.Card)
		r.Border(b, radius, 1, r.Theme.Border)
	}}

	badge := idNewBadge(id+"::badge", "Plan", Secondary)
	badge.Widget.Flex = &FlexStyle{NoShrink: true}
	badge.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	p.title = &Widget{ID: id + "::title", Kind: TextKind, Size: 14, Weight: 500, Truncate: true,
		Flex: &FlexStyle{Grow: 1, Shrink: 1, Basis: Px(0), MinWidth: Px(0)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	header := Element{Widget: &Widget{ID: id + "::header", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: 8, Width: Percent(100), MinHeight: Px(28), NoShrink: true}},
		Children: []Element{badge, {Widget: p.title}}}
	if len(props.Actions) > 0 {
		menuLabel := "Plan actions"
		p.menu = &Widget{ID: id + "::actions", Kind: DropdownKind, Variant: Ghost, Options: cloneSelectOptions(props.Actions),
			Icons: IconSlots{Leading: lucide.Ellipsis}, Tooltip: menuLabel,
			Flex:          &FlexStyle{Width: Px(28), Height: Px(28), NoShrink: true},
			Accessibility: &AccessibilityOptions{Label: &menuLabel}, OnEvent: act}
		header.Children = append(header.Children, Element{Widget: p.menu})
	}

	// The body holds the Markdown view, made once the card is mounted, and the
	// fade drawn over its foot while the plan is collapsed.
	p.body = &Widget{ID: id + "::body", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true}}
	p.fade = &Widget{ID: id + "::fade", Kind: CustomKind,
		Flex:          &FlexStyle{Position: Absolute, Left: Px(0), Right: Px(0), Bottom: Px(0), Height: Px(planCardFadeHeight)},
		Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	p.fade.component = &componentHooks{paint: func(r *Renderer, _ *Widget, b Rect) {
		r.FillVerticalGradient(b, 0, alpha(r.Theme.Card, 0), r.Theme.Card)
	}}
	content := Element{Widget: &Widget{ID: id + "::content", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true}},
		Children: []Element{{Widget: p.body}, {Widget: p.fade}}}

	p.toggle = sizedButton(id+"::toggle", "Expand plan", Outline, 28, 13)
	p.toggle.OnEvent = func(e Event) {
		if e.Type == Click {
			p.SetExpanded(!p.expanded)
		}
	}
	p.toggleRow = &Widget{ID: id + "::toggle-row", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, Justify: JustifyCenter, Width: Percent(100), NoShrink: true}}

	tree := Element{Widget: p.root, Children: []Element{header, content,
		{Widget: p.toggleRow, Children: []Element{{Widget: p.toggle}}}}}
	if len(props.Buttons) > 0 {
		footer := Element{Widget: &Widget{ID: id + "::footer", Kind: FlexKind,
			Flex: &FlexStyle{Direction: Row, Wrap: Wrap, Justify: JustifyEnd, Gap: 8, Width: Percent(100), NoShrink: true}}}
		for i, action := range props.Buttons {
			variant := Outline
			if action.Primary {
				variant = Default
			}
			button := sizedButton(fmt.Sprintf("%s::button:%d", id, i), action.Label, variant, 32, 13)
			value := action.Value
			button.OnEvent = func(e Event) {
				if e.Type == Click && onAction != nil {
					onAction(value)
				}
			}
			footer.Children = append(footer.Children, Element{Widget: button})
		}
		tree.Children = append(tree.Children, footer)
	}
	p.setText(props.Text)
	return mounted(tree, p, func(ui *UI) { p.ui = ui }, func(ui *UI) error {
		view := idNewMarkdownView(tree.Widget.ID+"::markdown", MarkdownViewOptions{Text: p.shown, AutoHeight: true, Padding: &Edges{}}).Into(&p.view)
		view.Widget.Parent = p.body.ID
		return ui.AddTree(view)
	})
}

// sizedButton is a button of the given height and label size, measured to fit
// its label.
func sizedButton(id, label string, variant Variant, height, size float64) *Widget {
	w := &Widget{ID: id, Kind: ButtonKind, Text: label, Variant: variant, Size: size, Weight: 500,
		Flex: &FlexStyle{Height: Px(height), NoShrink: true}}
	padding := max(10, height/2)
	w.component = &componentHooks{measure: func(ui *UI, current *Widget, _, _ float64) (float64, float64) {
		width := componentTextMeasurer(ui, current, max(size, 13), 500)(current.Text)
		if current.Icons.any() {
			width += current.Icons.extraWidth(current.Text, 16, 8)
		}
		return width + padding*2, height
	}}
	return w
}

// Root returns the card.
func (p *PlanCard) Root() *Widget { return p.root }

// Text returns the plan as given, title and all.
func (p *PlanCard) Text() string { return p.text }

// Title returns the plan's title, its first heading or "Proposed plan".
func (p *PlanCard) Title() string { return p.heading }

// SetText replaces the plan, as a streamed plan grows or a revised one arrives.
// A plan that grows long collapses unless the user has expanded it.
func (p *PlanCard) SetText(text string) {
	p.setText(text)
	if p.view != nil && p.mounted() {
		_ = p.view.SetText(p.shown)
	}
}

// Long reports whether the plan is long enough to collapse.
func (p *PlanCard) Long() bool { return p.long }

// Expanded reports whether the whole plan shows. A short plan always does.
func (p *PlanCard) Expanded() bool { return p.expanded || !p.long }

// SetExpanded shows the whole plan, or collapses a long plan to its first
// lines.
func (p *PlanCard) SetExpanded(expanded bool) {
	if p.expanded == expanded {
		return
	}
	p.expanded = expanded
	p.refresh()
	if p.view != nil && p.mounted() {
		_ = p.view.SetText(p.shown)
	}
}

func (p *PlanCard) mounted() bool {
	return p.ui != unmounted && p.ui.byID[p.root.ID] == p.root
}

func (p *PlanCard) setText(text string) {
	p.text = text
	p.long = strings.Count(text, "\n")+1 > planCardLongLines || len([]rune(text)) > planCardLongChars
	p.refresh()
}

func (p *PlanCard) refresh() {
	title, body := planTitle(p.text)
	p.heading = title
	if p.heading == "" {
		p.heading = "Proposed plan"
	}
	collapsed := p.long && !p.expanded
	body = planHeadings(body)
	p.shown = body
	if collapsed {
		p.shown = planPreview(body, planCardPreviewLines)
	}
	p.title.Text = p.heading
	p.label = "Plan: " + p.heading
	p.fade.Hidden = !collapsed
	p.toggleRow.Hidden = !p.long
	p.toggle.Text = "Expand plan"
	if p.expanded {
		p.toggle.Text = "Collapse plan"
	}
}

// planTitle finds a plan's first ATX heading, outside code, and returns its
// text and the plan without that line or the blank lines that begin it.
func planTitle(text string) (string, string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	fence := ""
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if marker := planFence(trimmed); marker != "" {
			switch {
			case fence == "":
				fence = marker
			case strings.HasPrefix(trimmed, fence) && strings.TrimLeft(trimmed, fence[:1]) == "":
				fence = ""
			}
			continue
		}
		if fence != "" || len(line)-len(strings.TrimLeft(line, " ")) > 3 {
			continue
		}
		heading := strings.TrimLeft(trimmed, "#")
		level := len(trimmed) - len(heading)
		if level < 1 || level > 6 || heading != "" && heading[0] != ' ' && heading[0] != '\t' {
			continue
		}
		heading = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(heading), "#"))
		if heading == "" {
			continue
		}
		rest := append(append([]string(nil), lines[:i]...), lines[i+1:]...)
		return heading, strings.TrimSpace(strings.Join(rest, "\n"))
	}
	return "", strings.TrimSpace(strings.Join(lines, "\n"))
}

// planHeadings sets a plan's own headings three levels down, at most to level
// six, so that they read as sections under the card's title rather than above
// it.
func planHeadings(body string) string {
	lines := strings.Split(body, "\n")
	fence := ""
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if marker := planFence(trimmed); marker != "" {
			switch {
			case fence == "":
				fence = marker
			case strings.HasPrefix(trimmed, fence) && strings.TrimLeft(trimmed, fence[:1]) == "":
				fence = ""
			}
			continue
		}
		if fence != "" || len(line)-len(strings.TrimLeft(line, " ")) > 3 {
			continue
		}
		text := strings.TrimLeft(trimmed, "#")
		level := len(trimmed) - len(text)
		if level < 1 || level > 6 || text != "" && text[0] != ' ' && text[0] != '\t' {
			continue
		}
		lines[i] = strings.Repeat("#", min(6, level+3)) + text
	}
	return strings.Join(lines, "\n")
}

// planFence returns the run of backticks or tildes that opens or closes a
// fenced code block, or "".
func planFence(line string) string {
	for _, c := range []string{"```", "~~~"} {
		if strings.HasPrefix(line, c) {
			return line[:len(line)-len(strings.TrimLeft(line, c[:1]))]
		}
	}
	return ""
}

// planPreview keeps the first lines of a plan that have text, closing a code
// block it cuts through.
func planPreview(body string, lines int) string {
	var kept []string
	shown, fence := 0, ""
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) != "" {
			if shown == lines {
				break
			}
			shown++
		}
		kept = append(kept, line)
		if marker := planFence(strings.TrimSpace(line)); marker != "" {
			switch {
			case fence == "":
				fence = marker
			case strings.HasPrefix(strings.TrimSpace(line), fence):
				fence = ""
			}
		}
	}
	preview := strings.TrimRight(strings.Join(kept, "\n"), "\n ")
	if fence != "" {
		preview += "\n" + fence
	}
	return preview
}
