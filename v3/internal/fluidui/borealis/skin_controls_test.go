package borealis

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func testUI(t *testing.T, elements ...fluidui.Element) *fluidui.UI {
	t.Helper()
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8}, elements...).ID("root")); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 400, H: 700}); err != nil {
		t.Fatal(err)
	}
	return view
}
func enter(t *testing.T, view *fluidui.UI, id, value string) {
	t.Helper()
	if err := view.Focus(id); err != nil {
		t.Fatal(err)
	}
	w, _ := view.Lookup(id)
	if err := view.SetSelection(id, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	view.TextInput(value)
	view.KeyDown(fluidui.KeyEnter, false)
}
func click(t *testing.T, view *fluidui.UI, id string) {
	t.Helper()
	b, ok := view.Bounds(id)
	if !ok {
		t.Fatal(id)
	}
	view.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	view.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	view.PointerUp(b.X+b.W/2, b.Y+b.H/2)
}
func TestNativeActionsDisabledFocusAndDismiss(t *testing.T) {
	calls, dismiss := 0, 0
	view := testUI(t, fluidui.Button("Action").ID("button").OnClick(func() { calls++ }), fluidui.Button("Disabled").ID("disabled").Disabled().OnClick(func() { calls++ }), fluidui.NewNotification(fluidui.NotificationProps{Title: "Saved", OnDismiss: func() { dismiss++ }}).ID("notice"))
	click(t, view, "button")
	click(t, view, "disabled")
	if calls != 1 {
		t.Fatal("button semantics changed")
	}
	if err := view.Focus("button"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	if calls != 2 {
		t.Fatal("keyboard action lost")
	}
	click(t, view, "notice::dismiss")
	w, _ := view.Lookup("notice")
	if !w.Hidden || dismiss != 1 {
		t.Fatal("notice did not dismiss")
	}
	if err := view.Focus("notice::dismiss"); err == nil {
		t.Fatal("hidden notice still focusable")
	}
}

func TestDisclosureDialAndVerticalTabs(t *testing.T) {
	dial := 0.
	view := testUI(t, fluidui.NewCollapsible(fluidui.CollapsibleProps{}, fluidui.Button("Properties").ID("panel::trigger").Trigger("panel"), fluidui.NewCollapsibleContent(fluidui.Input().ID("hidden-input")).ID("panel::content")).ID("panel"),
		fluidui.NewDial(fluidui.SliderProps{Value: 50, OnChange: func(v float64) { dial = v }}).ID("dial"),
		fluidui.NewTabs(fluidui.TabsProps{Orientation: fluidui.TabsVertical, Items: []fluidui.TabItem{{Value: "a", Text: "One", Children: []fluidui.Element{fluidui.NewText("First", fluidui.TextProps{Truncate: true}).ID("a-text")}}, {Value: "b", Text: "Two", Children: []fluidui.Element{fluidui.NewText("Second", fluidui.TextProps{Truncate: true}).ID("b-text")}}}}).ID("tabs"))
	if err := view.Focus("hidden-input"); err == nil {
		t.Fatal("collapsed content focusable")
	}
	click(t, view, "panel::trigger")
	if err := view.Focus("hidden-input"); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("dial"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyEnd, false)
	if dial != 100 {
		t.Fatalf("dial=%v", dial)
	}
	if err := view.Focus("tabs::tab:a"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyDown, false)
	tab, _ := view.Lookup("tabs::tab:b")
	if !tab.Checked {
		t.Fatal("vertical tab key did not select")
	}
}

func TestSkinStylesPlainWidgetsAndDocking(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	panels := []fluidui.DockPanel{{ID: "a", Title: "A", Content: fluidui.NewText("A", fluidui.TextProps{}).ID("a-text")}}
	w, err := fluidui.NewDockWorkspace(panels, fluidui.DockLayout{Version: 1, Root: fluidui.TabGroup("g", "a", "a")})
	if err != nil {
		t.Fatal(err)
	}
	// A plain mount, with no chrome given, picks up the skin's.
	if err := w.Mount(view, fluidui.DockMountOptions{ID: "ws"}); err != nil {
		t.Fatal(err)
	}
	if skin := Skin().DockChrome(); skin == nil || skin.Frame == nil {
		t.Fatal("skin has no FluidUI dock chrome")
	}
	if err := view.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
}

func TestSkinSetsControlSizes(t *testing.T) {
	r, err := testrender.New(400, 700, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	view.MeasureWidget = r.MeasureWidget
	if err := view.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, AlignItems: fluidui.AlignStart},
		fluidui.Button("Save").ID("button"), fluidui.Input().ID("input"), fluidui.Textarea().ID("textarea"),
		fluidui.Checkbox().ID("checkbox"), fluidui.Switch().ID("switch"), fluidui.NewProgress(.5).ID("progress")).ID("root")); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 400, H: 700}); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]float64{
		"button": Metrics.ButtonHeight, "input": Metrics.ControlHeight, "textarea": Metrics.TextareaHeight,
		"checkbox": Metrics.CheckboxSize, "switch": Metrics.SwitchHeight, "progress": Metrics.ProgressHeight,
	} {
		if bounds, _ := view.Bounds(id); bounds.H != want {
			t.Errorf("%s height = %v, want %v", id, bounds.H, want)
		}
	}
}
