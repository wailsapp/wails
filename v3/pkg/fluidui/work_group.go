package fluidui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// WorkGroupProps configures a WorkGroup. Summary is the line that stands for
// the folded entries, such as "Ran 3 commands and read 2 files" once they are
// done, or the step under way, such as "Running go test", while Active. Active
// sweeps a shimmer across the summary. Failed colours it as an error, for a
// group whose latest step failed. Open starts it open. OnOpenChange is called when the
// user opens or closes it.
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}

// WorkGroup folds an agent's consecutive steps, usually ToolCall rows, under
// one quiet line, so a long run reads as a few sentences.
type WorkGroup struct {
	ui                   *UI
	root, header, body   *Widget
	label                *Widget
	entries              []string
	summary, accessible  string
	active, failed, open bool
}

// workGroupIndent is how far an open group's entries sit in from its summary.
const workGroupIndent = 20

// AddWorkGroup is NewWorkGroup followed by AddTree.
func (ui *UI) AddWorkGroup(id string, props WorkGroupProps, entries ...Element) (*WorkGroup, error) {
	return addMounted[*WorkGroup](ui, idNewWorkGroup(id, props, entries...))
}

// NewWorkGroup folds entries, an agent's steps such as ToolCall rows, under a
// one-line summary and a chevron. Pointer, Enter and Space open it to list
// them. A group of one entry has nothing to fold, so it shows just that entry;
// the summary line appears once a second entry arrives. Append adds entries as
// the agent works. Use Into to reach its *WorkGroup:
//
//	var work *fluidui.WorkGroup
//	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
//	// when the run ends
//	work.SetActive(false)
//	work.SetSummary("Ran 1 command and read 1 file")
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element {
	return idNewWorkGroup(placeholderID(), props, entries...)
}

// idNewWorkGroup is NewWorkGroup with the ID it is given.
func idNewWorkGroup(id string, props WorkGroupProps, entries ...Element) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("work group requires an ID"))
	}
	g := &WorkGroup{ui: unmounted, summary: props.Summary, active: props.Active, failed: props.Failed, open: props.Open}
	g.root = &Widget{ID: id, Kind: CollapsibleKind,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true},
		OnEvent: elementValue(OpenChange, func(open bool) {
			g.open = open
			if props.OnOpenChange != nil {
				props.OnOpenChange(open)
			}
		})}
	g.header = &Widget{ID: id + "::header", Kind: FlexKind, Trigger: id,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: 6, MinHeight: Px(28), Width: Percent(100),
			Padding: Edges{Top: 4, Right: 10, Bottom: 4, Left: 10}, NoShrink: true},
		OnKey:         func(Key, Modifiers) bool { return false },
		Accessibility: &AccessibilityOptions{Role: AccessibilityButton, Label: &g.accessible}}
	g.header.component = &componentHooks{paint: func(r *Renderer, w *Widget, b Rect) { g.paintHeader(r, w, b) }}
	g.label = &Widget{ID: id + "::summary", Kind: TextKind, Text: props.Summary, Size: 13, Truncate: true,
		Flex: &FlexStyle{Shrink: 1, MinWidth: Px(0)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron := &Widget{ID: id + "::chevron", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(14), Height: Px(14), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron.Paint = func(r *Renderer, b Rect) {
		glyph := lucide.ChevronRight
		if g.root.Open {
			glyph = lucide.ChevronDown
		}
		_ = r.DrawIcon(b, glyph, IconOptions{Color: r.Theme.MutedForeground})
	}
	g.body = &Widget{ID: id + "::body", Kind: CollapsibleContentKind,
		Flex: &FlexStyle{Direction: Column, Gap: 2, Width: Percent(100)}}
	g.body.component = &componentHooks{paint: func(r *Renderer, _ *Widget, b Rect) {
		// A folded group's entries hang from a guide line under its summary, so
		// it is clear where the group ends.
		if g.folds() {
			r.Fill(Rect{b.X + workGroupIndent/2, b.Y + 2, 1, max(0, b.H-4)}, 0, r.Theme.Border)
		}
	}}
	g.refresh()
	tree := Element{Widget: g.root, Children: []Element{
		{Widget: g.header, Children: []Element{{Widget: g.label}, {Widget: chevron}}},
		{Widget: g.body},
	}}
	return mounted(tree, g, func(ui *UI) { g.ui = ui }, func(*UI) error { return g.Append(entries...) })
}

// Root returns the group's collapsible widget.
func (g *WorkGroup) Root() *Widget { return g.root }

// Len reports how many entries the group holds.
func (g *WorkGroup) Len() int { return len(g.entries) }

// Append adds entries at the end of the group, as an agent takes more steps.
func (g *WorkGroup) Append(entries ...Element) error {
	if len(entries) == 0 {
		return nil
	}
	if g.ui == unmounted || g.ui.byID[g.root.ID] != g.root {
		return fmt.Errorf("work group %q is not mounted", g.root.ID)
	}
	for _, e := range entries {
		if e.Widget == nil {
			return fmt.Errorf("work group %q: an entry has no widget", g.root.ID)
		}
		e.Widget.Parent = g.body.ID
	}
	if err := g.ui.AddTree(entries...); err != nil {
		return err
	}
	for _, e := range entries {
		g.entries = append(g.entries, e.Widget.ID)
	}
	g.refresh()
	return nil
}

// Summary returns the line that stands for the folded entries.
func (g *WorkGroup) Summary() string { return g.summary }

// SetSummary replaces the summary line.
func (g *WorkGroup) SetSummary(summary string) {
	g.summary, g.label.Text = summary, summary
	g.refresh()
}

// Active reports whether the group shows work under way.
func (g *WorkGroup) Active() bool { return g.active }

// SetActive starts or stops the shimmer on the summary. A group that is not
// active asks for no frames.
func (g *WorkGroup) SetActive(active bool) {
	g.active = active
	g.refresh()
}

// SetFailed colours the summary as an error, or back again.
func (g *WorkGroup) SetFailed(failed bool) {
	g.failed = failed
	g.refresh()
}

// Open reports whether the group lists its entries. A group of one entry
// always shows it.
func (g *WorkGroup) Open() bool { return g.root.Open }

// SetOpen opens or closes the group, as the user would, so OnOpenChange is called.
func (g *WorkGroup) SetOpen(open bool) {
	if g.folds() && g.ui != unmounted && g.ui.byID[g.root.ID] == g.root {
		_ = g.ui.SetCollapsibleOpen(g.root.ID, open)
		return
	}
	g.open = open
	g.refresh()
}

// folds reports whether there is more than one entry to fold.
func (g *WorkGroup) folds() bool { return len(g.entries) > 1 }

func (g *WorkGroup) refresh() {
	folds := g.folds()
	// A single entry needs no summary line: the group shows the entry itself.
	g.header.Hidden = !folds
	g.body.Flex.Padding.Left = 0
	if folds {
		g.body.Flex.Padding.Left = workGroupIndent
	}
	g.root.Open = g.open || !folds
	g.label.Tone = ToneMuted
	if g.failed {
		g.label.Tone = ToneDestructive
	}
	g.label.setShimmer(g.active && !g.failed)
	g.accessible = g.summary
	g.header.Accessibility.Busy = g.active
	g.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &g.accessible}
}

// paintHeader shows the line's hover and keyboard focus, and brings the summary
// up to full strength under the pointer.
func (g *WorkGroup) paintHeader(r *Renderer, w *Widget, b Rect) {
	ui := g.ui
	enabled := ui.enabled(w)
	radius := r.Theme.Corner(RadiusMD)
	hover := enabled && ui.hover == w.ID
	if hover {
		r.Fill(b, radius, alpha(r.Theme.Foreground, .05))
	}
	if !g.failed {
		g.label.Tone = ToneMuted
		if hover {
			g.label.Tone = ""
		}
	}
	if enabled && ui.focused == w.ID && ui.focusVisible {
		r.Border(b.Inset(1), max(0, radius-1), 2, r.Theme.Ring)
	}
}
