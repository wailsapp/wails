package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

type recordedShadow struct {
	bounds fluidui.Rect
	radius float64
	blur   float64
	ink    color.NRGBA
}

type segmentedRecordingGPU struct {
	recordingGPU
	borders   []recordedSwitchBorder
	shadows   []recordedShadow
	opacities []float64
}

func (g *segmentedRecordingGPU) Border(b fluidui.Rect, radius, width float64, ink color.Color) {
	g.borders = append(g.borders, recordedSwitchBorder{
		bounds: b, radius: radius, width: width,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *segmentedRecordingGPU) Shadow(b fluidui.Rect, radius, blur float64, ink color.Color) {
	g.shadows = append(g.shadows, recordedShadow{
		bounds: b, radius: radius, blur: blur,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *segmentedRecordingGPU) Opacity(value float64, draw func()) {
	g.opacities = append(g.opacities, value)
	draw()
}

func TestSegmentedControlMatchesReferenceProportions(t *testing.T) {
	control := NewSegmentedControl("range", SegmentedControlProps{
		Label: "Report range",
		Options: []SegmentedOption{
			{Value: "day", Text: "Day"},
			{Value: "week", Text: "Week"},
			{Value: "month", Text: "Month"},
		},
		Value: "week",
	})
	w := control.Widget
	if w.Kind != fluidui.FlexKind || w.Paint == nil {
		t.Fatalf("control = kind %q paint %v, want a painted flex track", w.Kind, w.Paint != nil)
	}
	style := w.Flex
	if style == nil || style.Direction != fluidui.Row || style.Gap != SegmentedGap ||
		style.Padding != fluidui.AllEdges(SegmentedTrackPadding) ||
		style.Height != fluidui.Px(SegmentedHeight) || style.Width != fluidui.Percent(100) || !style.NoShrink {
		t.Fatalf("track layout = %#v", style)
	}
	if w.Accessibility == nil || w.Accessibility.Label == nil || *w.Accessibility.Label != "Report range" ||
		w.Accessibility.Role != fluidui.AccessibilityGroup {
		t.Fatalf("group accessibility = %#v", w.Accessibility)
	}
	if len(control.Children) != 3 {
		t.Fatalf("segments = %d, want 3", len(control.Children))
	}
	for i, want := range []string{"day", "week", "month"} {
		segment := control.Children[i].Widget
		if segment.Kind != fluidui.RadioKind || segment.Group != "range" || segment.Choice != want {
			t.Fatalf("segment %d = kind %q group %q choice %q", i, segment.Kind, segment.Group, segment.Choice)
		}
		if segment.PaintControl == nil {
			t.Fatalf("segment %q has no NanoUI painter", want)
		}
		if segment.Checked != (want == "week") {
			t.Fatalf("segment %q checked = %t", want, segment.Checked)
		}
		if segment.Transition == nil || segment.Transition.Duration != SegmentedAnimationDuration ||
			segment.Transition.Easing != fluidui.EaseOut {
			t.Fatalf("segment %q transition = %#v", want, segment.Transition)
		}
		if segment.Flex == nil || segment.Flex.Grow != 1 || segment.Flex.Basis != fluidui.Px(0) || !segment.Flex.NoShrink {
			t.Fatalf("segment %q flex = %#v", want, segment.Flex)
		}
	}
	for _, tc := range []struct {
		name string
		got  float64
		want float64
	}{
		{"height", SegmentedHeight, 28},
		{"track radius", SegmentedRadius, 9},
		{"segment radius", SegmentedSegmentRadius, 7},
		{"track padding", SegmentedTrackPadding, 2},
		{"gap", SegmentedGap, 2},
		{"horizontal padding", SegmentedHorizontalPadding, 14},
		{"font size", SegmentedFontSize, 13},
		{"weight", SegmentedWeight, 400},
		{"selected weight", SegmentedSelectedWeight, 600},
	} {
		if tc.got != tc.want {
			t.Fatalf("%s = %g, want %g", tc.name, tc.got, tc.want)
		}
	}
}

func TestSegmentedControlDefaultsToFirstEnabledOption(t *testing.T) {
	control := NewSegmentedControl("range", SegmentedControlProps{
		Options: []SegmentedOption{
			{Value: "locked", Text: "Locked", Disabled: true},
			{Value: "ready", Text: "Ready"},
		},
	})
	if control.Children[0].Widget.Checked {
		t.Fatal("disabled first option was selected")
	}
	if !control.Children[1].Widget.Checked {
		t.Fatal("first enabled option was not selected")
	}
	if control.Children[1].Widget.Choice != "ready" {
		t.Fatalf("default choice = %q, want ready", control.Children[1].Widget.Choice)
	}

	empty := NewSegmentedControl("empty", SegmentedControlProps{})
	if len(empty.Children) != 0 || empty.Widget.Kind != fluidui.FlexKind {
		t.Fatalf("empty control = %#v", empty)
	}
}

func TestSegmentedControlSelectsWithPointerAndKeyboard(t *testing.T) {
	var changes []string
	control := NewSegmentedControl("range", SegmentedControlProps{
		Label: "Report range",
		Options: []SegmentedOption{
			{Value: "day", Text: "Day"},
			{Value: "week", Text: "Week"},
			{Value: "month", Text: "Month"},
		},
		Value:    "day",
		OnChange: func(value string) { changes = append(changes, value) },
	})
	renderer, err := fluidui.NewRenderer(360, 80, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)
	view := fluidui.NewUI()
	view.MeasureWidget = renderer.MeasureWidget
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(SegmentedHeight + 20)},
		control)
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 360, H: 80}); err != nil {
		t.Fatal(err)
	}

	month, ok := view.Bounds("range::month")
	if !ok || month.W <= 0 || month.H != SegmentedHeight-SegmentedTrackPadding*2 {
		t.Fatalf("month bounds = %+v, present=%t", month, ok)
	}
	view.PointerDown(month.X+month.W/2, month.Y+month.H/2)
	view.PointerUp(month.X+month.W/2, month.Y+month.H/2)
	if value, _ := view.GroupValue("range"); value != "month" {
		t.Fatalf("pointer selection = %q, want month", value)
	}

	if err := view.Focus("range::month"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyLeft, false)
	if value, _ := view.GroupValue("range"); value != "week" {
		t.Fatalf("Left selection = %q, want week", value)
	}
	view.KeyDown(fluidui.KeyHome, false)
	if value, _ := view.GroupValue("range"); value != "day" {
		t.Fatalf("Home selection = %q, want day", value)
	}
	view.KeyDown(fluidui.KeyEnd, false)
	if value, _ := view.GroupValue("range"); value != "month" {
		t.Fatalf("End selection = %q, want month", value)
	}
	want := []string{"month", "week", "day", "month"}
	if len(changes) != len(want) {
		t.Fatalf("changes = %v, want %v", changes, want)
	}
	for i := range want {
		if changes[i] != want[i] {
			t.Fatalf("changes = %v, want %v", changes, want)
		}
	}
}

func TestSegmentedControlSkipsDisabledOptionsAndStopsWhenDisabled(t *testing.T) {
	var changes int
	control := NewSegmentedControl("range", SegmentedControlProps{
		Options: []SegmentedOption{
			{Value: "day", Text: "Day"},
			{Value: "week", Text: "Week", Disabled: true},
			{Value: "month", Text: "Month"},
		},
		Value:    "day",
		OnChange: func(string) { changes++ },
	})
	view := fluidui.NewUI()
	if err := view.AddTree(control); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 300, H: 60}); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("range::day"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyRight, false)
	if value, _ := view.GroupValue("range"); value != "month" {
		t.Fatalf("Right skipped selection = %q, want month", value)
	}
	if changes != 1 {
		t.Fatalf("changes = %d, want 1", changes)
	}

	disabled := NewSegmentedControl("locked", SegmentedControlProps{
		Options:  []SegmentedOption{{Value: "on", Text: "On"}, {Value: "off", Text: "Off"}},
		Value:    "on",
		Disabled: true,
		OnChange: func(string) { changes++ },
	})
	locked := fluidui.NewUI()
	if err := locked.AddTree(disabled); err != nil {
		t.Fatal(err)
	}
	if err := locked.Layout(fluidui.Rect{W: 240, H: 60}); err != nil {
		t.Fatal(err)
	}
	if err := locked.Focus("locked::off"); err == nil {
		t.Fatal("disabled control accepted focus")
	}
	if changes != 1 {
		t.Fatalf("disabled control changed the selection (%d)", changes)
	}
}

func TestSegmentedControlReportsRadioAccessibility(t *testing.T) {
	var changes []string
	control := NewSegmentedControl("range", SegmentedControlProps{
		Label:       "Report range",
		Description: "Choose a reporting window",
		Options: []SegmentedOption{
			{Value: "day", Text: "Day"},
			{Value: "week", Text: "Week"},
		},
		Value:    "week",
		OnChange: func(value string) { changes = append(changes, value) },
	})
	view := fluidui.NewUI()
	if err := view.AddTree(control); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 300, H: 60}); err != nil {
		t.Fatal(err)
	}
	nodes := view.AccessibilityTree()
	var group, week, day *fluidui.AccessibilityNode
	for i := range nodes {
		switch nodes[i].WidgetID {
		case "range":
			group = &nodes[i]
		case "range::week":
			week = &nodes[i]
		case "range::day":
			day = &nodes[i]
		}
	}
	if group == nil || group.Role != fluidui.AccessibilityGroup || group.Name != "Report range" ||
		group.Description != "Choose a reporting window" {
		t.Fatalf("group node = %#v", group)
	}
	if week == nil || week.Role != fluidui.AccessibilityRadio || week.Name != "Week" || week.Checked != fluidui.AccessibilityTrue {
		t.Fatalf("week node = %#v", week)
	}
	if day == nil || day.Role != fluidui.AccessibilityRadio || day.Checked != fluidui.AccessibilityFalse {
		t.Fatalf("day node = %#v", day)
	}
	if week.Actions&fluidui.AccessibilityActivate == 0 || week.Actions&fluidui.AccessibilityFocus == 0 {
		t.Fatalf("week actions = %v, want focus and activate", week.Actions)
	}
	if !view.PerformAccessibilityAction(day.ID, fluidui.AccessibilityActivate) {
		t.Fatal("accessibility activation was rejected")
	}
	if len(changes) != 1 || changes[0] != "day" {
		t.Fatalf("changes = %v, want [day]", changes)
	}
	if value, _ := view.GroupValue("range"); value != "day" {
		t.Fatalf("group value = %q, want day", value)
	}
}

func TestSegmentedPaintsReferenceTrackSelectionAndHover(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		gpu := paintSegmentedTrackForTest(t, theme)
		if len(gpu.fills) != 1 {
			t.Fatalf("track fills = %#v, want one", gpu.fills)
		}
		track := gpu.fills[0]
		if track.ink != theme.Muted || track.radius != SegmentedRadius ||
			track.bounds != (fluidui.Rect{W: 300, H: SegmentedHeight}) {
			t.Fatalf("track = %#v, want muted rounded inset", track)
		}

		gpu, _ = paintSegmentForTest(t, theme, true, false, false, false, nil)
		if len(gpu.fills) != 1 {
			t.Fatalf("selected fills = %#v, want the surface", gpu.fills)
		}
		selected := gpu.fills[0]
		if selected.ink != theme.Card || selected.radius != SegmentedSegmentRadius {
			t.Fatalf("selected fill = %#v, want the card surface at the segment radius", selected)
		}
		if len(gpu.shadows) != 1 || gpu.shadows[0].blur != 3 || gpu.shadows[0].bounds.Y != 1 {
			t.Fatalf("selected shadows = %#v, want one 3 px lowered shadow", gpu.shadows)
		}
		wantShadow := uint8(31)
		if theme.Dark {
			wantShadow = 102
		}
		if gpu.shadows[0].ink.A != wantShadow {
			t.Fatalf("shadow alpha = %d, want %d", gpu.shadows[0].ink.A, wantShadow)
		}

		progress := &fluidui.InteractionProgress{Hover: 1}
		gpu, _ = paintSegmentForTest(t, theme, false, true, false, false, progress)
		if len(gpu.fills) != 1 {
			t.Fatalf("hover fills = %#v, want one surface wash", gpu.fills)
		}
		wantAlpha := uint8(89) // 0.35 * 255, rounded.
		if gpu.fills[0].ink.A != wantAlpha || gpu.fills[0].ink.R != theme.Card.R {
			t.Fatalf("hover fill = %#v, want %v at alpha %d", gpu.fills[0].ink, theme.Card, wantAlpha)
		}
		if len(gpu.shadows) != 0 {
			t.Fatalf("unselected hover painted a shadow: %#v", gpu.shadows)
		}
	}
}

func TestSegmentedSelectionEasesAndFocusUsesThemeRing(t *testing.T) {
	for _, amount := range []float64{0, .25, .5, .75, 1} {
		gpu, _ := paintSegmentForTest(t, Light(), amount > 0, false, false, false,
			&fluidui.InteractionProgress{Checked: amount})
		if amount == 0 {
			if len(gpu.fills) != 0 {
				t.Fatalf("progress 0 painted a surface: %#v", gpu.fills)
			}
			continue
		}
		if len(gpu.fills) != 1 {
			t.Fatalf("progress %v fills = %#v", amount, gpu.fills)
		}
		want := uint8(amount*255 + .5)
		if gpu.fills[0].ink.A != want {
			t.Fatalf("progress %v surface alpha = %d, want %d", amount, gpu.fills[0].ink.A, want)
		}
	}

	gpu, _ := paintSegmentForTest(t, Dark(), true, false, true, false,
		&fluidui.InteractionProgress{Checked: 1, Focus: 1})
	if len(gpu.borders) != 1 {
		t.Fatalf("focus borders = %#v, want one ring", gpu.borders)
	}
	ring := gpu.borders[0]
	if ring.ink != Dark().Ring || ring.width != SegmentedFocusWidth ||
		ring.radius != SegmentedSegmentRadius+SegmentedFocusOffset {
		t.Fatalf("focus ring = %#v", ring)
	}
	wantBounds := (fluidui.Rect{W: 100, H: 24}).Inset(-SegmentedFocusOffset)
	if ring.bounds != wantBounds {
		t.Fatalf("focus bounds = %+v, want %+v", ring.bounds, wantBounds)
	}
}

func TestSegmentedDisabledPaintsHalfOpacityAndKeepsSelection(t *testing.T) {
	gpu, widget := paintSegmentForTest(t, Light(), true, true, true, true, nil)
	if len(gpu.opacities) != 1 || gpu.opacities[0] != SegmentedDisabledOpacity {
		t.Fatalf("opacities = %#v, want one %g layer", gpu.opacities, SegmentedDisabledOpacity)
	}
	if len(gpu.borders) != 0 {
		t.Fatalf("disabled segment painted a focus ring: %#v", gpu.borders)
	}
	if len(gpu.fills) != 1 || gpu.fills[0].ink != Light().Card {
		t.Fatalf("disabled selection = %#v, want the retained card surface", gpu.fills)
	}
	if len(gpu.texts) != 1 || gpu.texts[0].weight != SegmentedSelectedWeight ||
		gpu.texts[0].size != SegmentedFontSize || !gpu.texts[0].center {
		t.Fatalf("disabled label = %#v, want centered semibold 13 px text", gpu.texts)
	}
	if widget.Text != "Week" {
		t.Fatalf("label = %q", widget.Text)
	}
}

func TestSegmentedControlAppearsInBothDemosWithEarlierSections(t *testing.T) {
	for _, tc := range []struct {
		name string
		tree fluidui.Element
		ids  []string
	}{
		{
			name: "demo",
			tree: NewDemo(),
			ids: []string{
				"segmented-control-normal", "segmented-control-disabled-option-control",
				"segmented-control-disabled-control", "segmented-control-two-control",
				"segmented-control-long-control",
				// Earlier port sections remain in the shared demo.
				"switch-on", "checkbox-checked", "image-contain", "rich-text-basic",
				"text-scale-large", "scroll-view-focus",
			},
		},
		{
			name: "showcase",
			tree: NewShowcase(),
			ids: []string{
				"nanoui-segmented-normal", "nanoui-segmented-disabled-option",
				"nanoui-segmented-disabled", "nanoui-segmented-two", "nanoui-segmented-long",
				// Earlier port sections remain in the native demo window.
				"nanoui-switch-on", "nanoui-checkbox-checked", "nanoui-image-contain",
				"nanoui-card-overview", "nanoui-text-title",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := fluidui.NewUI()
			renderer, err := fluidui.NewRenderer(320, 240, 1, Light())
			if err != nil {
				t.Skip(err)
			}
			t.Cleanup(renderer.Close)
			view.MeasureWidget = renderer.MeasureWidget
			if err := view.AddTree(tc.tree); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
				t.Fatal(err)
			}
			for _, id := range tc.ids {
				if _, ok := view.Lookup(id); !ok {
					t.Fatalf("%s is missing", id)
				}
				if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
					t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
				}
			}
			for _, id := range []string{"segmented-control-normal::week", "nanoui-segmented-normal::week"} {
				widget, ok := view.Lookup(id)
				if !ok {
					continue
				}
				if widget.Kind != fluidui.RadioKind || widget.PaintControl == nil {
					t.Fatalf("%s = kind %q, want a NanoUI radio segment", id, widget.Kind)
				}
			}
		})
	}
}

func paintSegmentedTrackForTest(t *testing.T, theme fluidui.Theme) *segmentedRecordingGPU {
	t.Helper()
	gpu := &segmentedRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 60, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	paintSegmentedTrack(renderer, fluidui.Rect{W: 300, H: SegmentedHeight})
	return gpu
}

func paintSegmentForTest(t *testing.T, theme fluidui.Theme, checked, hovered, focused, disabled bool, progress *fluidui.InteractionProgress) (*segmentedRecordingGPU, *fluidui.Widget) {
	t.Helper()
	widget := &fluidui.Widget{ID: "segment", Text: "Week", Checked: checked, Disabled: disabled}
	widget.Bounds = fluidui.Rect{W: 100, H: 24}
	gpu := &segmentedRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 120, 40, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	state := fluidui.ControlState{State: fluidui.State{
		Hovered: hovered, Focused: focused, Disabled: disabled, Checked: checked, Progress: progress,
	}}
	if !paintSegmentedSegment(renderer, widget, state) {
		t.Fatal("segmented painter deferred to the default paint")
	}
	return gpu, widget
}
