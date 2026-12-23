package fluiduidemo

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// transitionStudy uses real retained controls. Only their layout styles change;
// navigation, editing, focus, painting and hit testing belong to FluidUI.
type transitionStudy struct {
	demo                                              *Demo
	editor                                            *transitioneditor.Editor
	navigation, panes, order                          fluidui.Element
	nav                                               []*fluidui.Widget
	projects                                          []*fluidui.Widget
	sidebar, library, inspector                       *fluidui.Widget
	heading, note, status                             *fluidui.Widget
	selected                                          int
	viewportWidth                                     float64
	effectCard                                        *fluidui.Widget
	cardExpanded                                      bool
	surfaceDark                                       bool
	sidebarOpen, libraryOpen, inspectorOpen, reversed bool
}

// NewTransitions is an interactive application scene and live transition editor.
func NewTransitions(dark bool) (*Demo, error) {
	d := &Demo{UI: fluidui.NewUI(), Dark: dark}
	d.UI.SetSkin(borealis.Skin())
	d.UI.Motion = borealis.Skin().Motion()
	s := &transitionStudy{demo: d, sidebarOpen: true, libraryOpen: true, inspectorOpen: true, surfaceDark: dark}
	d.transitions = s
	timing := fluidui.Transition{Duration: .22, Easing: fluidui.EaseOut}
	sidebar := s.buildSidebar(timing)
	library := s.buildLibrary()
	editor := s.buildDocument()
	s.panes = fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}, sidebar, library, editor).ID("transition-panes").WithLayoutGroup(timing)
	s.editor = transitioneditor.New("motion-editor", transitioneditor.Options{
		Animations: true, OnReplay: s.replay, Theme: func() fluidui.Theme { return ApplicationTheme(d.Dark) },
		OnCopy: func(code string) error {
			if d.UI.Clipboard == nil {
				return fmt.Errorf("clipboard is not available")
			}
			return d.UI.Clipboard.WriteText(code)
		},
	})
	inspector := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, s.editor.Element()).ID("transition-inspector").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(300), NoShrink: true, MinHeight: fluidui.Px(0)})
	s.inspector = inspector.Widget
	inspector.Widget.ScrollArea = &fluidui.ScrollAreaOptions{RequireChildScrollFocus: true}

	body := fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}, s.panes, inspector).ID("transition-body")
	status := studioText("transition-status", "Select a view, hide a pane, or rearrange the collection.", 12, 400, true)
	s.status, d.message = status.Widget, status.Widget
	footer := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true, Padding: fluidui.Edges{Left: 16, Right: 16}, AlignItems: fluidui.AlignCenter}, status).ID("transition-footer")
	footer.Widget.Paint = studyFlatSurface
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, s.toolbar(), body, footer).ID("transition-root")
	root.Widget.Paint = paintRoot
	root.Widget.OnStep = func(app *fluidui.UI, _ *fluidui.Widget) bool {
		s.editor.SetAnimations(!app.ReducedMotion)
		s.updateSurfaces()
		if s.viewportWidth == app.Viewport.W {
			return false
		}
		s.viewportWidth = app.Viewport.W
		s.sizePanes()
		app.SnapLayout()
		s.relayout()
		return true
	}
	root.Widget.OnStepPending = func() bool { return false }
	s.updateSurfaces()
	if err := d.UI.AddTree(root); err != nil {
		return nil, err
	}
	if err := d.UI.ConfigureComponentTransition("transition-effect-card", fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionFade, Timing: fluidui.Transition{Duration: .35, Easing: fluidui.EaseOut}}); err != nil {
		return nil, err
	}
	if err := s.editor.Attach(d.UI, "transition-panes"); err != nil {
		return nil, err
	}
	s.editor.SetTarget("transition-effect-card")
	s.editor.SetChannel(transitioneditor.AppearanceChannel)
	return d, nil
}

func (s *transitionStudy) relayout() {
	if s.demo.UI.Viewport.W > 0 {
		_ = s.demo.UI.Layout(s.demo.UI.Viewport)
	}
}

func (s *transitionStudy) setTiming(id string, timing fluidui.Transition) {
	var widget *fluidui.Widget
	switch id {
	case "navigation", "transition-navigation":
		widget = s.navigation.Widget
	case "panes", "transition-panes":
		widget = s.panes.Widget
	case "reorder", "transition-projects":
		widget = s.order.Widget
	}
	if widget != nil {
		widget.LayoutGroup = &timing
	}
	s.demo.UI.StepEffects()
}

func (s *transitionStudy) replay(id string) {
	switch id {
	case "navigation", "transition-navigation":
		s.selectNav((s.selected + 1) % len(s.nav))
	case "panes", "transition-panes":
		s.togglePane(true)
	case "reorder", "transition-projects":
		s.reorder()
	}
}

func (s *transitionStudy) selectNav(index int) {
	s.selected = index
	for i, w := range s.nav {
		w.Checked = i == index
		width := 36.0
		if w.Checked {
			width = 112
		}
		w.Flex.Width = fluidui.Px(width)
	}
	s.heading.Text = []string{"Inbox", "All notes", "Recent"}[index]
	s.relayout()
}

func (s *transitionStudy) togglePane(sidebar bool) {
	if sidebar {
		s.sidebarOpen = !s.sidebarOpen
	} else {
		s.libraryOpen = !s.libraryOpen
	}
	s.sizePanes()
	s.relayout()
}

func (s *transitionStudy) sizePanes() {
	available := s.demo.UI.Viewport.W
	if s.inspectorOpen {
		available -= 300
	}
	s.sizePane(s.sidebar, 232, s.sidebarOpen && available >= 850)
	s.sizePane(s.library, 252, s.libraryOpen && available >= 650)
}

func (s *transitionStudy) sizePane(w *fluidui.Widget, width float64, open bool) {
	if !open {
		width = 0
	}
	w.Flex.Width = fluidui.Px(width)
	w.Inert = width == 0
	// Hiding a pane removes its controls from keyboard navigation immediately.
	// Preserve focus in the document; move it there only if the closing pane owned it.
	if w.Inert {
		focused, _ := s.demo.UI.Lookup(s.demo.UI.Focused())
		for focused != nil {
			if focused == w {
				_ = s.demo.UI.Focus(s.note.ID)
				break
			}
			focused, _ = s.demo.UI.Lookup(focused.Parent)
		}
	}
}

func (s *transitionStudy) reorder() {
	s.reversed = !s.reversed
	for i, w := range s.projects {
		w.Flex.Order = i
		if s.reversed {
			w.Flex.Order = len(s.projects) - 1 - i
		}
	}
	s.relayout()
}

func (s *transitionStudy) toolbar() fluidui.Element {
	action := func(id, label string, icon lucide.Icon, fn func()) fluidui.Element {
		return fluidui.NewButton(label, fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: icon}, OnClick: fn}).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	}
	theme := action("transition-theme", "Appearance", lucide.SunMoon, func() { s.demo.setDark(!s.demo.Dark) })
	bar := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(56), NoShrink: true, Padding: fluidui.Edges{Left: 16, Right: 12}, Gap: 8, AlignItems: fluidui.AlignCenter},
		studioText("transition-brand", "Borealis", 17, 600, false),
		studioText("transition-caption", "Transition studio", 12, 400, true).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		action("transition-sidebar-toggle", "Sidebar", lucide.PanelLeft, func() { s.togglePane(true) }),
		action("transition-list-toggle", "Notes", lucide.Columns2, func() { s.togglePane(false) }), theme,
		action("transition-inspector-toggle", "Motion", lucide.SlidersHorizontal, func() {
			s.inspectorOpen = !s.inspectorOpen
			s.inspector.Hidden = !s.inspectorOpen
			s.sizePanes()
			s.demo.UI.SnapLayout()
			s.relayout()
		})).ID("transition-toolbar")
	bar.Widget.Paint = studyFlatSurface
	return bar
}

func (s *transitionStudy) buildSidebar(timing fluidui.Transition) fluidui.Element {
	s.navigation = fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Height: fluidui.Px(36), NoShrink: true}).ID("transition-navigation").WithLayoutGroup(timing)
	for i, item := range []struct {
		label string
		icon  lucide.Icon
	}{{"Inbox", lucide.Inbox}, {"All notes", lucide.Files}, {"Recent", lucide.Clock}} {
		e := fluidui.NewToggle(item.label, fluidui.ToggleProps{Pressed: i == 0, OnChange: func(bool) { s.selectNav(i) }}).ID(fmt.Sprintf("transition-nav-%d", i))
		width := 36.0
		if i == 0 {
			width = 112
		}
		e = e.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(width), Height: fluidui.Px(36), NoShrink: true})
		e.Widget.Icons.Leading = item.icon
		e.Widget.PaintControl = paintExpandingNavigation
		e.Widget.Tooltip = item.label
		s.nav = append(s.nav, e.Widget)
		s.navigation.Children = append(s.navigation.Children, e)
	}
	s.order = fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4}).ID("transition-projects").WithLayoutGroup(timing)
	for i, title := range []string{"Field journal", "Ideas & fragments", "Reading notes", "Archive"} {
		row := fluidui.NewButton(title, fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Folder}, OnClick: func() { s.status.Text = title + " selected" }}).ID(fmt.Sprintf("transition-project-%d", i))
		row = row.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(34), NoShrink: true, Order: i})
		row.Widget.PaintControl = paintProjectRow
		s.projects = append(s.projects, row.Widget)
		s.order.Children = append(s.order.Children, row)
	}
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(232), NoShrink: true, Padding: fluidui.AllEdges(16), Gap: 14},
		studioText("transition-workspace-name", "Fieldnotes", 23, 600, false),
		studioText("transition-workspace-subtitle", "A little room to think.", 12, 400, true), s.navigation,
		studioText("transition-collections-label", "COLLECTIONS", 10, 600, true).WithFlex(fluidui.FlexStyle{Margin: fluidui.Edges{Top: 24}, Height: fluidui.Px(20)}), s.order,
		fluidui.NewButton("Reverse order", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.ArrowDownUp}, OnClick: s.reorder}).ID("transition-reorder"),
		studioText("transition-sidebar-hint", "Your notes stay where you left them.", 11, 400, true)).ID("transition-sidebar-content")
	viewport := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("transition-sidebar").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(232), NoShrink: true, MinWidth: fluidui.Px(0)})
	viewport.Widget.ScrollArea = &fluidui.ScrollAreaOptions{Scrollbars: &fluidui.ScrollbarStyle{Mode: fluidui.ScrollbarsOverlay}}
	s.sidebar = viewport.Widget
	return viewport
}

func (s *transitionStudy) buildLibrary() fluidui.Element {
	heading := studioText("transition-library-heading", "Inbox", 18, 600, false)
	s.heading = heading.Widget
	search := fluidui.NewInput(fluidui.InputProps{Placeholder: "Find a note…", OnChange: func(value string) {
		for i, title := range transitionTitles {
			if w, ok := s.demo.UI.Lookup(fmt.Sprintf("transition-document-%d", i)); ok {
				w.Hidden = !strings.Contains(strings.ToLower(title), strings.ToLower(value))
			}
		}
		s.relayout()
	}}).ID("transition-search")
	items := []fluidui.Element{heading, studioText("transition-library-count", "3 notes · local drafts", 11, 400, true), search}
	for i, title := range transitionTitles {
		row := fluidui.NewButton(title, fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { s.status.Text = title + " · preview selected; your draft is kept below" }}).ID(fmt.Sprintf("transition-document-%d", i))
		row.Widget.Content = []string{"A quieter place for ideas.", "Small details, lasting impressions.", "Leave enough room to notice."}[i]
		row.Widget.PaintControl = paintDocumentRow
		items = append(items, row.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(76), NoShrink: true}))
	}
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(252), NoShrink: true, Padding: fluidui.AllEdges(16), Gap: 10}, items...).ID("transition-library-content")
	viewport := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("transition-library").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(252), NoShrink: true, MinWidth: fluidui.Px(0)})
	viewport.Widget.ScrollArea = &fluidui.ScrollAreaOptions{Scrollbars: &fluidui.ScrollbarStyle{Mode: fluidui.ScrollbarsOverlay}}
	s.library = viewport.Widget
	return viewport
}

var transitionTitles = []string{"The shape of a good day", "Working notes", "Along the coast"}

func (s *transitionStudy) buildDocument() fluidui.Element {
	note := fluidui.NewTextarea(fluidui.TextareaProps{Value: "Some ideas need a little space.\n\nGood tools make room for the work. Their controls stay familiar as the workspace changes around them.\n\nWrite here, then try the transitions below. Your draft, selection and undo history stay in place.", OnChange: func(string) { s.status.Text = "Draft kept in this session" }}).ID("transition-note")
	note.Widget.Size = 16
	note.Widget.PaintFrame = func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool { return true }
	note = note.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180), NoShrink: true, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
	s.note = note.Widget
	note.Widget.Accessibility = &fluidui.AccessibilityOptions{Description: "Editable draft. Pane transitions preserve your text and editing state."}
	name := "Draft text"
	note.Widget.Accessibility.Label = &name
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), NoShrink: true, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0), Padding: fluidui.AllEdges(28), Gap: 18},
		studioText("transition-document-kicker", "FIELD JOURNAL  /  DRAFT", 10, 600, true),
		studioText("transition-document-title", transitionTitles[0], 26, 600, false),
		studioText("transition-document-meta", "Personal notes   ·   Just now", 12, 400, true), note, controlMorphExample(s.demo, "transition-control-morph"), s.buildEffectLab()).ID("transition-document")
	content.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, r.Theme.Background) }
	return fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("transition-document-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
}
