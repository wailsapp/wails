package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNavigationAccessibilityNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) { checkNavigationAccessibilityNative(t, dark, scale) })
		}
	}
}

func checkNavigationAccessibilityNative(t *testing.T, dark bool, scale float64) {
	t.Helper()
	theme := fluidui.NeutralLight()
	if dark {
		theme = fluidui.NeutralDark()
	}
	b, err := gpudraw.New(int(480*scale), int(260*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(480*scale), int(260*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.ReducedMotion = true
	app.MeasureWidget = r.MeasureWidget
	navigated, page, changed := "", 0, 0
	crumbs := fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{Items: []fluidui.BreadcrumbItem{{Value: "a", Text: "Home"}, {Value: "b", Text: "Workspace"}, {Value: "c", Text: "Current", Current: true}}, OnNavigate: func(value string) { navigated = value }}).ID("trail")
	pages := fluidui.NewPagination(fluidui.PaginationProps{Pages: 3, OnChange: func(value int) { page = value }}).ID("pages")
	toggles := fluidui.NewToggleGroup(fluidui.ToggleGroupProps{Options: []fluidui.Choice{{Value: "a", Text: "Bold"}, {Value: "b", Text: "Italic"}, {Value: "c", Text: "Underline", Disabled: true}}, Values: []string{"a"}, OnChange: func([]string) { changed++ }}).ID("style")
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 20, Padding: fluidui.AllEdges(24), Width: fluidui.Px(440)}, crumbs, pages, toggles).ID("host")
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	find := func(id string) fluidui.AccessibilityNode {
		for _, node := range app.AccessibilityTree() {
			if node.WidgetID == id {
				return node
			}
		}
		t.Fatalf("missing semantic control %s", id)
		return fluidui.AccessibilityNode{}
	}
	frame := 0
	draw := func(name string) {
		t.Helper()
		if err := app.Layout(fluidui.Rect{W: 480, H: 260}); err != nil {
			t.Fatal(err)
		}
		b.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		b.EndFrame()
		if recording, _ := b.Retained(); recording == nil || len(recording.Entries) == 0 {
			t.Fatal("navigation produced no retained drawing")
		}
		if x, y, count, _ := b.VerifyFrame(); count != 0 {
			t.Fatalf("%s: %d retained/full differences at %d,%d", name, count, x, y)
		}
		saveEffectFrame(t, b, fmt.Sprintf("navigation-dark-%t-%gx-%02d-%s.png", dark, scale, frame, name))
		frame++
	}
	draw("rest")
	current := find("trail::c")
	if current.Role != fluidui.AccessibilityLink || current.Selected != fluidui.AccessibilityTrue || current.Actions != 0 || app.PerformAccessibilityAction(current.ID, fluidui.AccessibilityActivate) {
		t.Fatal("current breadcrumb is not an inert current link")
	}
	first := find("trail::a")
	if !app.PerformAccessibilityAction(first.ID, fluidui.AccessibilityFocus) {
		t.Fatal("breadcrumb focus rejected")
	}
	app.KeyDown(fluidui.KeyEnter, false)
	if navigated != "a" || !find("trail::a").Focused {
		t.Fatal("native semantic focus and ordinary keyboard activation disagree")
	}
	draw("breadcrumb-keyboard")
	second := find("pages::2")
	if !app.PerformAccessibilityAction(second.ID, fluidui.AccessibilitySelect) || page != 2 || find("pages::2").Selected != fluidui.AccessibilityTrue || find("pages::1").Selected != fluidui.AccessibilityFalse {
		t.Fatal("page selection did not update current link state")
	}
	draw("page-selected")
	italic := find("style::b")
	previousFocus := app.Focused()
	if !app.PerformAccessibilityAction(italic.ID, fluidui.AccessibilityActivate) || app.Focused() != previousFocus || !app.PerformAccessibilityAction(italic.ID, fluidui.AccessibilityFocus) || changed != 1 || find("style::b").Pressed != fluidui.AccessibilityTrue || find("style::a").Pressed != fluidui.AccessibilityFalse {
		t.Fatal("toggle native action did not update pressed states")
	}
	draw("toggle-selected")
	app.KeyDown(fluidui.KeyLeft, false)
	app.KeyDown(fluidui.KeySpace, false)
	if changed != 2 || find("style::a").Pressed != fluidui.AccessibilityTrue {
		t.Fatal("toggle roving keyboard behavior changed")
	}
	if disabled := find("style::c"); disabled.Actions != 0 || app.PerformAccessibilityAction(disabled.ID, fluidui.AccessibilityActivate) {
		t.Fatal("disabled toggle accepted an action")
	}
	draw("toggle-keyboard")
	root.Widget.Disabled = true
	if find("pages::2").Actions != 0 || app.PerformAccessibilityAction(second.ID, fluidui.AccessibilitySelect) || app.PerformAccessibilityAction(italic.ID, fluidui.AccessibilityActivate) {
		t.Fatal("disabled ancestor accepted a queued navigation action")
	}
	draw("disabled")
	t.Logf("verified %d native navigation retained/full frames", frame)
}
