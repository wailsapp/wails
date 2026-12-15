package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

type recordedSwitchBorder struct {
	bounds fluidui.Rect
	radius float64
	width  float64
	ink    color.NRGBA
}

// switchRecordingGPU observes the switch painter without a native graphics
// device, including the focus ring and disabled opacity layer.
type switchRecordingGPU struct {
	recordingGPU
	borders   []recordedSwitchBorder
	opacities []float64
}

func (g *switchRecordingGPU) Border(b fluidui.Rect, radius, width float64, ink color.Color) {
	g.borders = append(g.borders, recordedSwitchBorder{
		bounds: b, radius: radius, width: width,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *switchRecordingGPU) Opacity(value float64, draw func()) {
	g.opacities = append(g.opacities, value)
	draw()
}

func TestNewSwitchMatchesNanoUIProportions(t *testing.T) {
	sw := NewSwitch("switch", SwitchProps{})
	w := sw.Widget
	if w == nil || w.Kind != fluidui.SwitchKind {
		t.Fatalf("switch kind = %#v, want native switch", w)
	}
	if w.PaintControl == nil {
		t.Fatal("switch has no NanoUI painter")
	}
	if w.Flex == nil || w.Flex.Width != fluidui.Px(SwitchWidth) || w.Flex.Height != fluidui.Px(SwitchHeight) || !w.Flex.NoShrink {
		t.Fatalf("switch flex = %#v, want a non-shrinking 40 × 24 pill", w.Flex)
	}
	if SwitchWidth != 40 || SwitchHeight != 24 || SwitchKnobSize != 20 || SwitchKnobInset != 2 || SwitchLabelGap != 10 {
		t.Fatalf("reference metrics changed: %d × %d, knob %d, inset %d, gap %d",
			SwitchWidth, SwitchHeight, SwitchKnobSize, SwitchKnobInset, SwitchLabelGap)
	}
}

func TestSwitchPaintsReferenceTrackAndKnobColors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		for _, checked := range []bool{false, true} {
			name := tc.name + "/off"
			if checked {
				name = tc.name + "/on"
			}
			t.Run(name, func(t *testing.T) {
				gpu, _ := paintSwitchForTest(t, tc.theme, checked, false, false, nil)
				if len(gpu.fills) != 2 {
					t.Fatalf("fills = %#v, want a track and a knob", gpu.fills)
				}
				track := gpu.fills[0]
				knob := gpu.fills[1]
				wantTrack := tc.theme.Muted
				if checked {
					wantTrack = switchOnInk(tc.theme)
				}
				if track.ink != wantTrack {
					t.Fatalf("track = %v, want %v", track.ink, wantTrack)
				}
				if track.bounds != (fluidui.Rect{W: SwitchWidth, H: SwitchHeight}) || track.radius != SwitchHeight/2 {
					t.Fatalf("track = %+v, want a 40 × 24 pill", track.bounds)
				}
				if knob.ink != switchKnobInk(tc.theme) {
					t.Fatalf("knob = %v, want %v", knob.ink, switchKnobInk(tc.theme))
				}
				if knob.bounds.W != SwitchKnobSize || knob.bounds.H != SwitchKnobSize || knob.radius != SwitchKnobSize/2 {
					t.Fatalf("knob = %+v, want a 20 px circle", knob.bounds)
				}
				wantX := float64(SwitchKnobInset)
				if checked {
					wantX = SwitchWidth - SwitchKnobInset - SwitchKnobSize
				}
				if knob.bounds.X != wantX || knob.bounds.Y != SwitchKnobInset {
					t.Fatalf("knob origin = (%v,%v), want (%v,%v)", knob.bounds.X, knob.bounds.Y, wantX, float64(SwitchKnobInset))
				}
			})
		}
	}
}

func TestSwitchAnimatesKnobTravelWithEasedProgress(t *testing.T) {
	for _, amount := range []float64{0, .25, .5, .75, 1} {
		progress := &fluidui.InteractionProgress{Checked: amount}
		gpu, _ := paintSwitchForTest(t, Light(), amount > 0, false, false, progress)
		if len(gpu.fills) != 2 {
			t.Fatalf("progress %v: fills = %#v", amount, gpu.fills)
		}
		wantX := float64(SwitchKnobInset) + (SwitchWidth-2*SwitchKnobInset-SwitchKnobSize)*amount
		if got := gpu.fills[1].bounds.X; got != wantX {
			t.Fatalf("progress %v: knob x = %v, want %v", amount, got, wantX)
		}
		wantTrack := mixInk(Light().Muted, switchOnInk(Light()), amount)
		if got := gpu.fills[0].ink; got != wantTrack {
			t.Fatalf("progress %v: track = %v, want %v", amount, got, wantTrack)
		}
	}
}

func TestSwitchFocusRingUsesThemeAccent(t *testing.T) {
	gpu, _ := paintSwitchForTest(t, Dark(), false, false, true, nil)
	if len(gpu.borders) != 1 {
		t.Fatalf("focus borders = %#v, want one ring", gpu.borders)
	}
	ring := gpu.borders[0]
	if ring.ink != Dark().Ring {
		t.Fatalf("ring ink = %v, want theme ring %v", ring.ink, Dark().Ring)
	}
	if ring.width != 3 || ring.radius != SwitchHeight/2+3 {
		t.Fatalf("ring = %+v, want a 3 px ring outside the pill", ring)
	}
	if want := (fluidui.Rect{X: -3, Y: -3, W: SwitchWidth + 6, H: SwitchHeight + 6}); ring.bounds != want {
		t.Fatalf("ring bounds = %+v, want %+v", ring.bounds, want)
	}
}

func TestSwitchDisabledKeepsGeometryAtHalfOpacity(t *testing.T) {
	gpu, _ := paintSwitchForTest(t, Light(), true, true, true, nil)
	if len(gpu.opacities) != 1 || gpu.opacities[0] != .5 {
		t.Fatalf("opacities = %#v, want one 0.5 layer", gpu.opacities)
	}
	if len(gpu.borders) != 0 {
		t.Fatalf("disabled switch painted a focus ring: %#v", gpu.borders)
	}
	if len(gpu.fills) != 2 || gpu.fills[1].bounds.X != SwitchWidth-SwitchKnobInset-SwitchKnobSize {
		t.Fatalf("disabled switch lost its checked geometry: %#v", gpu.fills)
	}
}

func TestToggleMatchesReferenceLabelSpacing(t *testing.T) {
	toggle := NewToggle("notify", "Notifications", ToggleProps{Checked: true})
	w := toggle.Widget
	if w.Kind != fluidui.FlexKind {
		t.Fatalf("toggle root kind = %q, want flex row", w.Kind)
	}
	style := w.Flex
	if style == nil || style.Direction != fluidui.Row || style.Gap != SwitchLabelGap ||
		style.AlignItems != fluidui.AlignCenter || !style.NoShrink {
		t.Fatalf("toggle layout = %#v, want a non-shrinking row with a 10 px gap", style)
	}
	if len(toggle.Children) != 2 {
		t.Fatalf("toggle children = %d, want switch and label", len(toggle.Children))
	}
	sw := toggle.Children[0].Widget
	if sw.ID != "notify::switch" || sw.Kind != fluidui.SwitchKind {
		t.Fatalf("toggle switch = %q kind %q", sw.ID, sw.Kind)
	}
	label := toggle.Children[1].Widget
	if label.ID != "notify::label" || label.Text != "Notifications" {
		t.Fatalf("toggle label = %q %q", label.ID, label.Text)
	}
	if label.Accessibility == nil || label.Accessibility.Role != fluidui.AccessibilityPresentation {
		t.Fatalf("visual label accessibility = %#v, want presentation", label.Accessibility)
	}
	if sw.Accessibility == nil || sw.Accessibility.Label == nil || *sw.Accessibility.Label != "Notifications" {
		t.Fatalf("switch accessibility = %#v, want the label as its name", sw.Accessibility)
	}
}

func TestToggleExposesSwitchSemanticsAndKeyboardAccess(t *testing.T) {
	changes := 0
	values := make([]bool, 0, 2)
	toggle := NewToggle("notify", "Notifications", ToggleProps{
		OnChange: func(value bool) {
			changes++
			values = append(values, value)
		},
	})
	view := fluidui.NewUI()
	if err := view.AddTree(toggle); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 80}); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("notify::switch"); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(fluidui.KeySpace, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	sw, ok := view.Lookup("notify::switch")
	if !ok || !sw.Checked {
		t.Fatalf("switch after Space = %#v, want checked", sw)
	}
	if changes != 1 || len(values) != 1 || !values[0] {
		t.Fatalf("OnChange calls = %d values = %v, want one true", changes, values)
	}
	var node *fluidui.AccessibilityNode
	nodes := view.AccessibilityTree()
	for i := range nodes {
		if nodes[i].WidgetID == "notify::switch" {
			node = &nodes[i]
			break
		}
	}
	if node == nil {
		t.Fatal("switch is missing from the accessibility tree")
	}
	if node.Role != fluidui.AccessibilitySwitch || node.Name != "Notifications" || node.Checked != fluidui.AccessibilityTrue {
		t.Fatalf("switch node = %#v", *node)
	}
	if node.Actions&fluidui.AccessibilityActivate == 0 {
		t.Fatalf("switch actions = %v, want activate", node.Actions)
	}
	if !view.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate) {
		t.Fatal("accessibility activate was rejected")
	}
	if sw.Checked {
		t.Fatal("accessibility activate did not toggle the switch")
	}
	if changes != 2 || len(values) != 2 || values[1] {
		t.Fatalf("OnChange calls after activate = %d values = %v, want true then false", changes, values)
	}
}

func TestSwitchActivatesFromPointer(t *testing.T) {
	view := fluidui.NewUI()
	switchElement := NewSwitch("switch", SwitchProps{})
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, switchElement)
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 120, H: 60}); err != nil {
		t.Fatal(err)
	}
	bounds, ok := view.Bounds("switch")
	if !ok {
		t.Fatal("switch has no bounds")
	}
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	view.PointerDown(x, y)
	view.PointerUp(x, y)
	sw, _ := view.Lookup("switch")
	if !sw.Checked {
		t.Fatal("pointer activation did not check the switch")
	}
}

func TestSwitchDemoSectionsIncludeEveryState(t *testing.T) {
	for _, tc := range []struct {
		name string
		tree fluidui.Element
		ids  []string
	}{
		{
			name: "demo",
			tree: NewDemo(),
			ids: []string{
				"switch-off", "switch-on", "switch-focus", "switch-disabled",
				"toggle-wifi::switch", "toggle-bluetooth::switch", "toggle-sync::switch", "toggle-low-power::switch",
				// Earlier port sections remain in the shared demo.
				"text-scale-large", "scroll-view-focus", "rich-text-card-basic", "image-contain",
			},
		},
		{
			name: "showcase",
			tree: NewShowcase(),
			ids: []string{
				"nanoui-switch-off", "nanoui-switch-on", "nanoui-switch-focus", "nanoui-switch-disabled",
				"nanoui-toggle-wifi::switch", "nanoui-toggle-bluetooth::switch", "nanoui-toggle-sync::switch", "nanoui-toggle-low-power::switch",
				// Earlier port sections remain in the native demo window.
				"nanoui-card-overview", "nanoui-image-contain", "nanoui-text-title",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := fluidui.NewUI()
			if err := view.AddTree(tc.tree); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
				t.Fatal(err)
			}
			for _, id := range tc.ids {
				widget, ok := view.Lookup(id)
				if !ok {
					t.Fatalf("%s is missing", id)
				}
				if sw := widget.Kind == fluidui.SwitchKind; sw {
					if widget.PaintControl == nil {
						t.Fatalf("%s has no NanoUI painter", id)
					}
				}
				if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
					t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
				}
			}
		})
	}
}

func paintSwitchForTest(t *testing.T, theme fluidui.Theme, checked, disabled, focused bool, progress *fluidui.InteractionProgress) (*switchRecordingGPU, fluidui.Element) {
	t.Helper()
	sw := NewSwitch("switch", SwitchProps{Checked: checked, Disabled: disabled})
	sw.Widget.Bounds = fluidui.Rect{W: SwitchWidth, H: SwitchHeight}
	gpu := &switchRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 80, 80, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	state := fluidui.ControlState{State: fluidui.State{
		Checked: checked, Disabled: disabled, Focused: focused, Progress: progress,
	}}
	if !sw.Widget.PaintControl(renderer, sw.Widget, state) {
		t.Fatal("switch painter deferred to the default paint")
	}
	return gpu, sw
}
