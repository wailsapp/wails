package fluidui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"reflect"
	"testing"
)

func TestSidebarNavigationAndCollapse(t *testing.T) {
	ui := NewUI()
	var navigated []string
	var states []SidebarState
	sidebar, err := ui.AddSidebar(SidebarOptions{ID: "sidebar", Active: "home", Items: []SidebarItem{
		{Value: "home", Text: "Home"}, {Value: "projects", Text: "Projects"}, {Value: "disabled", Text: "Disabled", Disabled: true},
	}, OnNavigate: func(value string) { navigated = append(navigated, value) }, OnChange: func(state SidebarState) { states = append(states, state) }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	clickElement(t, ui, "sidebar::item:projects")
	if sidebar.State().Active != "projects" || !reflect.DeepEqual(navigated, []string{"projects"}) {
		t.Fatalf("navigation state=%#v callbacks=%v", sidebar.State(), navigated)
	}
	clickElement(t, ui, "sidebar::item:disabled")
	if sidebar.State().Active != "projects" || len(navigated) != 1 {
		t.Fatal("disabled destination activated")
	}
	if err := ui.Focus("sidebar::toggle"); err != nil {
		t.Fatal(err)
	}
	// The toggle is a panel icon, named for what it does, and turns as the rail does.
	if s := sidebar.toggle; s.Text != "Collapse sidebar" || s.Icons.Leading != lucide.PanelLeftClose {
		t.Fatalf("toggle %q %v", s.Text, s.Icons.Leading)
	}
	ui.KeyDown(KeyEnter, false)
	if !sidebar.State().Collapsed || sidebar.Root().Bounds.W != 56 || sidebar.buttons[1].Text != "P" {
		t.Fatalf("keyboard toggle did not collapse rail: %#v bounds=%#v", sidebar.State(), sidebar.Root().Bounds)
	}
	if s := sidebar.toggle; s.Text != "Expand sidebar" || s.Tooltip != "Expand sidebar" || s.Icons.Leading != lucide.PanelLeftOpen {
		t.Fatalf("collapsed toggle %q %v", s.Text, s.Icons.Leading)
	}
	ui.KeyDown(KeyEnter, false)
	if sidebar.State().Collapsed || sidebar.Root().Bounds.W != 256 || sidebar.buttons[1].Text != "Projects" {
		t.Fatal("keyboard toggle did not expand rail")
	}
	if err := sidebar.SetActive("unknown"); err == nil || sidebar.State().Active != "projects" {
		t.Fatal("unknown destination changed active selection")
	}
	if err := sidebar.SetActive("home"); err != nil || len(navigated) != 1 {
		t.Fatal("programmatic selection should update state without navigating")
	}
	if len(states) < 3 {
		t.Fatal("state changes were not reported")
	}
}

func TestSidebarMobileSheetPreservesChildrenAndRestoresFocus(t *testing.T) {
	ui := NewUI()
	draft := idInput("search").Value("unfinished search").Height(Px(36))
	sidebar, err := ui.AddSidebar(SidebarOptions{ID: "sidebar", Header: []Element{draft}, Footer: []Element{idNewLabel("footer", "Signed in")},
		Items: []SidebarItem{{Value: "one", Text: "One"}, {Value: "two", Text: "Two"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if sidebar.body.Parent != "sidebar" || ui.byID["search"] != draft.Widget {
		t.Fatal("desktop body ownership is incorrect")
	}
	if err := ui.Focus("search"); err != nil {
		t.Fatal(err)
	}
	if err := sidebar.SetCollapsed(true); err != nil || ui.focused != "sidebar::toggle" {
		t.Fatalf("collapsing a focused header must return focus to its toggle: %v", err)
	}
	if err := sidebar.SetCollapsed(false); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 500, H: 700}); err != nil {
		t.Fatal(err)
	}
	if !sidebar.State().Mobile || sidebar.body.Parent != "sidebar::sheet" || ui.visible(draft.Widget) {
		t.Fatal("narrow layout did not move body into the closed modal sheet")
	}
	if err := ui.Focus("sidebar::toggle"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if !sidebar.State().Open || !ui.visible(draft.Widget) || !ui.descendant(ui.byID[ui.focused], sidebar.sheet.ID) {
		t.Fatal("mobile toggle did not open sheet and focus its controls")
	}
	if ui.byID["search"] != draft.Widget || draft.Widget.Text != "unfinished search" {
		t.Fatal("responsive move lost widget identity or input text")
	}
	clickElement(t, ui, "sidebar::item:two")
	if sidebar.State().Open || sidebar.State().Active != "two" || ui.focused != "sidebar::toggle" {
		t.Fatalf("mobile navigation did not close and restore focus: %#v focus=%q", sidebar.State(), ui.focused)
	}
	if err := sidebar.Open(); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if sidebar.State().Mobile || sidebar.State().Open || sidebar.body.Parent != "sidebar" || !ui.visible(draft.Widget) {
		t.Fatal("desktop restoration did not close sheet and restore inline body")
	}
	if err := ui.Remove("sidebar"); err != nil {
		t.Fatal(err)
	}
	if len(ui.widgets) != 0 || sidebar.Open() == nil || sidebar.SetActive("one") == nil {
		t.Fatal("removal left children or allowed stale controller mutation")
	}
}

func TestSidebarValidationAndGeneratedIDCollision(t *testing.T) {
	for _, options := range []SidebarOptions{
		{ID: "sidebar", Items: []SidebarItem{{Value: "one"}, {Value: "one"}}},
		{ID: "sidebar", Width: 40, CollapsedWidth: 60},
		{ID: "sidebar", Items: []SidebarItem{{Value: "one"}}, Active: "missing"},
	} {
		ui := NewUI()
		if _, err := ui.AddSidebar(options); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("invalid sidebar accepted or partially added: %#v %v", options, err)
		}
	}
	ui := NewUI()
	label := idNewLabel("sidebar::sheet::close", "Existing")
	if err := ui.AddTree(label); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.AddSidebar(SidebarOptions{ID: "sidebar"}); err == nil || len(ui.widgets) != 1 || ui.byID[label.Widget.ID] != label.Widget {
		t.Fatalf("collision did not preserve original UI: %v", err)
	}
}

func TestSidebarDispatchesBothThemesToGPU(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		ui := NewUI()
		_, err := ui.AddSidebar(SidebarOptions{ID: "sidebar", Header: []Element{idText("brand", "Acme").Weight(600)},
			Items: []SidebarItem{{Value: "home", Text: "Home"}, {Value: "projects", Text: "Projects"}}, Active: "home"})
		if err != nil {
			t.Fatal(err)
		}
		gpu := &recordingGPU{width: 1200, height: 800, scale: 1, opacity: 1}
		r, err := newGPURenderer(1200, 800, 1, theme, gpu)
		if err != nil {
			t.Fatal(err)
		}
		ui.MeasureWidget = r.MeasureWidget
		if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
			t.Fatal(err)
		}
		ui.Draw(r)
		r.Close()
		if gpu.texts < 4 || gpu.fills < 3 {
			t.Fatalf("sidebar was not painted via GPU commands: texts=%d fills=%d", gpu.texts, gpu.fills)
		}
	}
}

func TestSidebarItemsStartAtTheirEdge(t *testing.T) {
	ui := NewUI()
	sidebar, err := ui.AddSidebar(SidebarOptions{ID: "side", Items: []SidebarItem{{Value: "one", Text: "One"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	item := sidebar.buttons[0]
	if !item.LabelStart {
		t.Fatal("an item reads from its edge, not its centre")
	}
	if err := sidebar.SetCollapsed(true); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if item.LabelStart {
		t.Fatal("a collapsed item is a single centred letter")
	}
}
