package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestInputGroupAccessibilityNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			for _, width := range []int{174, 360} {
				t.Run(fmt.Sprintf("dark-%t-%gx-width-%d", dark, scale, width), func(t *testing.T) {
					checkInputGroupAccessibilityNative(t, dark, scale, width)
				})
			}
		}
	}
}

func checkInputGroupAccessibilityNative(t *testing.T, dark bool, scale float64, width int) {
	t.Helper()
	theme := fluidui.NeutralLight()
	if dark {
		theme = fluidui.NeutralDark()
	}
	b, err := gpudraw.New(int(float64(width)*scale), int(160*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(float64(width)*scale), int(160*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.ReducedMotion = true
	app.MeasureWidget = r.MeasureWidget
	status := fluidui.Text("Ready").ID("status").Height(fluidui.Px(24))
	calls := 0
	button := fluidui.NewInputGroupButton("Send", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{OnClick: func() {
		calls++
		status.Widget.Text = fmt.Sprintf("Sent %d", calls)
	}}}).ID("send")
	group := fluidui.NewInputGroup(fluidui.Input().ID("editor").Value("Retained draft"),
		fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd}, button).ID("tools")).ID("compose").Width(fluidui.Percent(100)).Height(fluidui.Px(36))
	root := fluidui.FlexColumn(group, status).ID("stage").Gap(12).Padding(12).Width(fluidui.Px(float64(width)))
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	find := func() fluidui.AccessibilityNode {
		for _, n := range app.AccessibilityTree() {
			if n.WidgetID == "send" {
				return n
			}
		}
		t.Fatal("missing input-group button semantics")
		return fluidui.AccessibilityNode{}
	}
	frame := 0
	draw := func(name string) {
		t.Helper()
		if err := app.Layout(fluidui.Rect{W: float64(width), H: 160}); err != nil {
			t.Fatal(err)
		}
		b.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		b.EndFrame()
		if recording, _ := b.Retained(); recording == nil || len(recording.Entries) == 0 {
			t.Fatal("input group produced no retained drawing")
		}
		if x, y, count, _ := b.VerifyFrame(); count != 0 {
			t.Fatalf("%s: %d retained/full differences at %d,%d", name, count, x, y)
		}
		saveEffectFrame(t, b, fmt.Sprintf("input-group-a11y-dark-%t-%gx-width-%d-%02d-%s.png", dark, scale, width, frame, name))
		frame++
	}
	draw("rest")
	n := find()
	if n.Role != fluidui.AccessibilityButton || n.Name != "Send" || n.Actions != fluidui.AccessibilityFocus|fluidui.AccessibilityActivate || n.Pressed != "" || n.Checked != "" || n.Bounds.W <= 0 || n.Bounds.H <= 0 || n.VisibleBounds != n.Bounds || n.Bounds.X+n.Bounds.W > float64(width)-12 {
		t.Fatalf("input-group button role/actions/geometry: %+v", n)
	}
	checkCalls := func(want int) {
		t.Helper()
		journal := app.AccessibilityInvocations(0)
		if calls != want || len(journal) != want {
			t.Fatalf("callback/journal count: %d/%d want %d", calls, len(journal), want)
		}
		for i, event := range journal {
			if event.ID != n.ID || event.Sequence != uint64(i+1) {
				t.Fatalf("wrong invocation source/order: %+v", journal)
			}
		}
		editor, ok := app.Lookup("editor")
		if !ok || editor.Text != "Retained draft" {
			t.Fatal("button action changed editor contents")
		}
	}
	if !app.FocusWidget("editor") || !app.PerformAccessibilityAction(n.ID, fluidui.AccessibilityActivate) || app.Focused() != "editor" {
		t.Fatal("native activation rejected or stole editing focus")
	}
	checkCalls(1)
	draw("native-activated")
	if !app.PerformAccessibilityAction(n.ID, fluidui.AccessibilityFocus) || app.Focused() != "send" {
		t.Fatal("explicit native focus rejected")
	}
	checkCalls(1)
	app.KeyDown(fluidui.KeySpace, false)
	checkCalls(2)
	draw("keyboard-activated")
	box := find().Bounds
	x, y := box.X+box.W/2, box.Y+box.H/2
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	checkCalls(2)
	draw("pointer-pressed")
	app.PointerUp(x, y)
	checkCalls(3)
	draw("pointer-activated")
	group.Widget.Disabled = true
	if disabled := find(); !disabled.Disabled || disabled.Actions != 0 || app.PerformAccessibilityAction(n.ID, fluidui.AccessibilityActivate) || app.PerformAccessibilityAction(n.ID, fluidui.AccessibilityFocus) {
		t.Fatal("disabled ancestor accepted a queued button action")
	}
	checkCalls(3)
	draw("disabled")
	t.Logf("verified %d input-group accessibility retained/full frames", frame)
}
