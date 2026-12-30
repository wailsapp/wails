package nanoui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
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
	root := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, switchElement).ID("root")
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
