package stage

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBorealisBreadcrumbsNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) { checkBreadcrumbsNative(t, dark, scale) })
		}
	}
}

func checkBreadcrumbsNative(t *testing.T, dark bool, scale float64) {
	t.Helper()
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	b, err := gpudraw.New(int(640*scale), int(240*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(640*scale), int(240*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.SetSkin(borealis.Skin())
	app.ReducedMotion = true
	app.MeasureWidget = r.MeasureWidget
	var picked []string
	trail := &fluidui.PathBar{Items: []fluidui.PathStep{{ID: "root", Text: "Application"}, {ID: "workspace", Text: "Workspace"}, {ID: "panel", Text: "Selected panel"}, {ID: "leaf", Text: "Properties"}}, Active: "leaf"}
	trail.OnSelect = func(id string) { picked = append(picked, id); trail.Active = id }
	crumbs := fluidui.NewPathBar(trail).ID("crumbs").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(220), Height: fluidui.Px(28), NoShrink: true})
	wrapped := 0
	paint := crumbs.Widget.Paint
	crumbs.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { wrapped++; paint(r, b) }
	host := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(600), Height: fluidui.Px(160), Padding: fluidui.AllEdges(24)}, crumbs).ID("host")
	if err := app.AddTree(host); err != nil {
		t.Fatal(err)
	}
	frame := 0
	draw := func(name string) {
		if err := app.Layout(fluidui.Rect{W: 640, H: 240}); err != nil {
			t.Fatal(err)
		}
		b.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		b.EndFrame()
		if record, _ := b.Retained(); record == nil || len(record.Entries) == 0 {
			t.Fatal("trail produced no retained frame")
		}
		if x, y, n, steps := b.VerifyFrame(); n != 0 {
			t.Fatalf("%s differs in%d bytes at%d,%d", name, n, x, y)
		} else if steps != 0 {
			t.Logf("%s: %d one-step channels within existing tolerance", name, steps)
		}
		saveEffectFrame(t, b, fmt.Sprintf("breadcrumbs-dark-%t-%gx-%02d-%s.png", dark, scale, frame, name))
		frame++
	}
	find := func(id string) fluidui.AccessibilityNode {
		for _, n := range app.AccessibilityTree() {
			if n.WidgetID == "crumbs::a11y:step:"+id {
				return n
			}
		}
		t.Fatalf("missing semantic step%s", id)
		return fluidui.AccessibilityNode{}
	}
	draw("end-visible")
	if wrapped != 1 {
		t.Fatal("legacy Paint wrapper bypassed")
	}
	box, _ := app.Bounds("crumbs")
	pixels := make([]byte, 640*int(scale)*240*int(scale)*4)
	b.Image().ReadPixels(pixels)
	// The trail must not paint into the otherwise empty left gutter.
	for y := int(box.Y * scale); y < int((box.Y+box.H)*scale); y++ {
		for x := 0; x < int(box.X*scale); x++ {
			i := (y*int(640*scale) + x) * 4
			if pixels[i] != theme.Background.R || pixels[i+1] != theme.Background.G || pixels[i+2] != theme.Background.B {
				t.Fatalf("trail escaped left clip at%d,%d", x, y)
			}
		}
	}
	app.FocusWidget("crumbs")
	app.KeyDown(fluidui.KeyHome, false)
	draw("keyboard-home")
	first := find("root")
	if !first.Focused || first.Offscreen || first.VisibleBounds.W <= 0 {
		t.Fatalf("Home did not reveal first step: %+v", first)
	}
	app.KeyDown(fluidui.KeyEnter, false)
	if !slices.Equal(picked, []string{"root"}) {
		t.Fatalf("keyboard activation: %v", picked)
	}
	draw("keyboard-selected")
	leaf := find("leaf")
	if !app.PerformAccessibilityAction(leaf.ID, fluidui.AccessibilityFocus) {
		t.Fatal("native part focus rejected")
	}
	draw("reader-end")
	leaf = find("leaf")
	if !leaf.Focused || leaf.Offscreen {
		t.Fatal("native part focus did not reveal last step")
	}
	if !app.PerformAccessibilityAction(leaf.ID, fluidui.AccessibilityActivate) {
		t.Fatal("native part activation rejected")
	}
	draw("reader-selected")
	app.AccessibilityTree()
	before := len(app.AccessibilityInvocations(0))
	x, y := leaf.VisibleBounds.X+leaf.VisibleBounds.W/2, leaf.VisibleBounds.Y+leaf.VisibleBounds.H/2
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if len(picked) != 3 || len(app.AccessibilityInvocations(0)) != before+1 {
		t.Fatal("full click did not invoke exactly one child")
	}
	draw("pointer")
	appKeyCount := len(picked)
	host.Widget.Disabled = true
	app.KeyDown(fluidui.KeyEnter, false)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	draw("disabled-ancestor")
	if len(picked) != appKeyCount || find("leaf").Actions != 0 {
		t.Fatal("disabled ancestor retained input")
	}
	host.Widget.Disabled = false
	crumbs.Widget.Transform = &fluidui.Transform{RotationY: .25, Perspective: 700, X: 8, Y: 4}
	draw("projected")
	if find("leaf").Bounds.W <= 0 {
		t.Fatal("projected semantic part has no geometry")
	}
	crumbs.Widget.Transform = nil
	slices.Reverse(trail.Items)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if len(picked) != appKeyCount {
		t.Fatal("stale paint activated a reordered item")
	}
	draw("reordered")
	trail.Items = nil
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	app.KeyDown(fluidui.KeyEnter, false)
	draw("empty")
	if len(picked) != appKeyCount {
		t.Fatal("empty trail invoked a command")
	}
	for _, n := range app.AccessibilityTree() {
		if strings.Contains(n.WidgetID, "::a11y:") {
			t.Fatal("removed semantic steps remained")
		}
	}
	t.Logf("verified %d native retained/full frames", frame)
}
