package fluidui

import (
	"fmt"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

func TestAvatarGroupStackOverflowFocusAndAccessibility(t *testing.T) {
	calls := 0
	members := []AvatarMember{
		{Name: "Ada Lovelace", Fallback: "AL"},
		{Name: "Grace Hopper", Fallback: "GH"},
		{Name: "Alan Turing", Fallback: "AT"},
		{Name: "Katherine Johnson", Fallback: "KJ"},
		{Name: "Margaret Hamilton", Fallback: "MH"},
		{Name: "Barbara Liskov", Fallback: "BL"},
	}
	group := idNewAvatarGroup("team", AvatarGroupProps{Label: "Project contributors", Size: 40, Max: 4, Overlap: .25,
		OnOverflow: func() { calls++ }}, members...)
	view := testUI(t, group)

	root, _ := view.Lookup("team")
	if root.Bounds.H != 40 {
		t.Fatalf("group height: %+v", root.Bounds)
	}
	for i := 0; i < 3; i++ {
		avatar, ok := view.Lookup(fmt.Sprintf("team::avatar:%d", i))
		if !ok {
			t.Fatalf("missing avatar %d", i)
		}
		if avatar.Bounds.W != 40 || avatar.Bounds.H != 40 || avatar.Bounds.X != float64(i)*30 {
			t.Fatalf("avatar %d bounds: %+v", i, avatar.Bounds)
		}
	}
	if _, ok := view.Lookup("team::avatar:3"); ok {
		t.Fatal("Max did not limit rendered avatars")
	}
	overflow, ok := view.Lookup("team::overflow")
	if !ok || overflow.Text != "+3" || overflow.Bounds.X != 90 {
		t.Fatalf("overflow: %+v", overflow)
	}
	if want := "3 more members: Katherine Johnson, Margaret Hamilton, Barbara Liskov"; overflow.Tooltip != want {
		t.Fatalf("overflow tooltip: %q", overflow.Tooltip)
	}

	var groupNode, overflowNode AccessibilityNode
	found := map[string]bool{}
	for _, node := range view.AccessibilityTree() {
		switch node.WidgetID {
		case "team":
			groupNode = node
		case "team::avatar:0":
			found[node.Name] = true
		case "team::overflow":
			overflowNode = node
		}
	}
	if groupNode.Role != AccessibilityGroup || groupNode.Name != "Project contributors, 6 members" {
		t.Fatalf("group semantics: %+v", groupNode)
	}
	if !found["Ada Lovelace"] || len(found) != 1 {
		t.Fatalf("avatar names: %v", found)
	}
	if overflowNode.Role != AccessibilityButton || overflowNode.Name != overflow.Tooltip || overflowNode.Actions&AccessibilityFocus == 0 {
		t.Fatalf("overflow semantics: %+v", overflowNode)
	}

	if err := view.Focus("team::overflow"); err != nil {
		t.Fatal(err)
	}
	if view.Focused() != "team::overflow" {
		t.Fatal("overflow indicator did not take focus")
	}
	view.KeyDown(KeyEnter, false)
	if calls != 1 {
		t.Fatalf("keyboard activation calls=%d", calls)
	}
	if !view.PerformAccessibilityAction(overflowNode.ID, AccessibilityActivate) || calls != 2 {
		t.Fatalf("accessibility activation calls=%d", calls)
	}
}

func TestAvatarGroupRowSpacingSizingAndAlignment(t *testing.T) {
	row := idNewAvatarGroup("row", AvatarGroupProps{Layout: AvatarGroupRow, Size: 20, Gap: 6, Max: 9},
		AvatarMember{Name: "One", Fallback: "1"}, AvatarMember{Name: "Two", Fallback: "2"}, AvatarMember{Name: "Three", Fallback: "3"})
	stack := idNewAvatarGroup("default", AvatarGroupProps{}, AvatarMember{Name: "Default", Fallback: "D"})
	end := idNewAvatarGroup("end", AvatarGroupProps{Align: AlignEnd, Size: 24},
		AvatarMember{Name: "Top", Fallback: "T"}, AvatarMember{Name: "Upper", Fallback: "U"})
	end.Widget.Flex.Height = Px(64)
	clamped := idNewAvatarGroup("clamped", AvatarGroupProps{Size: 200}, AvatarMember{Fallback: "C"})
	view := testUI(t, row, stack, end, clamped)

	for i := 0; i < 3; i++ {
		avatar, _ := view.Lookup(fmt.Sprintf("row::avatar:%d", i))
		if avatar.Bounds.W != 20 || avatar.Bounds.H != 20 || avatar.Bounds.X != float64(i)*26 {
			t.Fatalf("row avatar %d: %+v", i, avatar.Bounds)
		}
	}
	if _, ok := view.Lookup("row::overflow"); ok {
		t.Fatal("Max above the member count produced an overflow indicator")
	}
	for id, size := range map[string]float64{"default::avatar:0": 32, "clamped::avatar:0": 96} {
		avatar, _ := view.Lookup(id)
		if avatar.Bounds.W != size || avatar.Bounds.H != size {
			t.Fatalf("%s bounds: %+v", id, avatar.Bounds)
		}
	}
	for i := 0; i < 2; i++ {
		avatar, _ := view.Lookup(fmt.Sprintf("end::avatar:%d", i))
		if avatar.Bounds.Y != 40 {
			t.Fatalf("end-aligned avatar %d: %+v", i, avatar.Bounds)
		}
	}
}

func TestAvatarGroupOverlapMeansHiddenDiameter(t *testing.T) {
	for _, tc := range []struct {
		name                                 string
		size, overlap, wantSize, wantOverlap float64
	}{
		{"default", 0, 0, 32, .25}, {"minimum", 1, .25, 16, .25}, {"maximum", 200, .25, 96, .25},
		{"small overlap", 40, .1, 40, .1}, {"large overlap", 40, 1, 40, .9},
		{"negative default", -2, -1, 32, .25}, {"NaN default", math.NaN(), math.NaN(), 32, .25},
		{"infinite cap", math.Inf(1), math.Inf(1), 96, .9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testUI(t, idNewAvatarGroup("group", AvatarGroupProps{Size: tc.size, Overlap: tc.overlap}, AvatarMember{Fallback: "A"}, AvatarMember{Fallback: "B"}))
			a, _ := app.Lookup("group::avatar:0")
			b, _ := app.Lookup("group::avatar:1")
			intersection := a.Bounds.X + a.Bounds.W - b.Bounds.X
			if math.Abs(intersection-tc.wantSize*tc.wantOverlap) > 1e-8 || a.Bounds.W != tc.wantSize || b.Bounds.W != tc.wantSize {
				t.Fatalf("hidden width=%g, want=%g; bounds=%+v %+v", intersection, tc.wantSize*tc.wantOverlap, a.Bounds, b.Bounds)
			}
		})
	}
}

func TestAvatarGroupEmptyAndOverflowOnly(t *testing.T) {
	empty := idNewAvatarGroup("empty", AvatarGroupProps{})
	one := idNewAvatarGroup("only", AvatarGroupProps{Max: 1}, AvatarMember{Name: "Ada"}, AvatarMember{Name: "Grace"})
	app := testUI(t, empty, one)
	if len(empty.Children) != 0 {
		t.Fatal("empty group generated content")
	}
	overflow, ok := app.Lookup("only::overflow")
	if !ok || overflow.Text != "+2" || overflow.Flex.Margin.Left != 0 {
		t.Fatalf("overflow-only group=%+v", overflow)
	}
	if _, ok := app.Lookup("only::avatar:0"); ok {
		t.Fatal("Max1 included a member")
	}
}

func TestAvatarGroupPaintUsesFamilyContrastAndDisabledMotion(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, overflow := range []bool{false, true} {
			for _, amount := range []float64{0, .5, 1} {
				checkAvatarDisabledPaint(t, theme, overflow, amount)
			}
		}
	}
}

func checkAvatarDisabledPaint(t *testing.T, theme Theme, overflow bool, amount float64) {
	t.Helper()
	ring := RGB(0xe1a46d)
	ring.A = 173
	painter := paintAvatar(&ring, true)
	if overflow {
		painter = paintAvatarOverflow(&ring, true)
	}
	w := &Widget{Kind: AvatarKind, Bounds: Rect{W: 32, H: 32}, Text: "AL", PaintControl: painter}
	state := ControlState{State: State{Disabled: amount > 0, DisabledProgress: &amount, Hovered: true, Focused: true, Progress: &InteractionProgress{}}, Pressed: true}
	gpu := paintActionContent(t, theme, Element{Widget: w}, state)
	if len(gpu.fills) != 2 || gpu.fills[0].ink != ring || gpu.fills[1].ink != theme.Secondary {
		t.Fatalf("ring/fallback colors=%+v", gpu.fills)
	}
	if gpu.fills[0].opacity != 1 {
		t.Fatal("separator backing became translucent")
	}
	want := 1 + (.45-1)*amount
	for _, call := range append(gpu.fills[1:], gpu.labels...) {
		if math.Abs(call.opacity-want) > 1e-8 {
			t.Fatalf("opacity=%g want=%g", call.opacity, want)
		}
	}
	if len(gpu.labels) != 1 || gpu.labels[0].ink != theme.SecondaryForeground {
		t.Fatal("fallback foreground changed")
	}
}

func TestAvatarOverflowUsesSharedInteractionProgress(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		g := &actionContentGPU{opacity: 1}
		r, err := NewGPURenderer(uihost.Key{}, 100, 100, 1, theme, g)
		if err != nil {
			t.Fatal(err)
		}
		w := &Widget{Bounds: Rect{X: 10, Y: 10, W: 32, H: 32}, Text: "+2"}
		painter := paintAvatarOverflow(nil, false)
		painter(r, w, ControlState{State: State{Progress: &InteractionProgress{Hover: .5, Focus: .5, Pressed: .5}}})
		want := mixInk(mixInk(theme.Secondary, theme.Accent, .5), theme.Foreground, .05)
		if len(g.fills) != 1 || g.fills[0].ink != want {
			t.Fatal("hover/press progress bypassed")
		}
		if len(g.borders) != 2 || g.borders[1].opacity != .5 || g.borders[1].ink != theme.Ring || g.borders[1].bounds != w.Bounds.Inset(1) {
			t.Fatalf("focus progress/geometry=%+v", g.borders)
		}
		g.fills = nil
		g.borders = nil
		painter(r, w, ControlState{State: State{Disabled: true, Hovered: true, Focused: true, Progress: &InteractionProgress{Hover: 1, Focus: 1, Pressed: 1}}, Pressed: true})
		if len(g.fills) != 1 || g.fills[0].ink != theme.Secondary || g.fills[0].opacity != .45 || len(g.borders) != 1 {
			t.Fatal("disabled state retained hover/press/focus or lost opacity")
		}
		r.Close()
	}
}

func TestAvatarGroupInvalidRowGapUsesDefault(t *testing.T) {
	for _, gap := range []float64{-1, math.NaN(), math.Inf(1)} {
		app := testUI(t, idNewAvatarGroup("row", AvatarGroupProps{Layout: AvatarGroupRow, Gap: gap}, AvatarMember{Fallback: "A"}, AvatarMember{Fallback: "B"}))
		first, _ := app.Lookup("row::avatar:0")
		second, _ := app.Lookup("row::avatar:1")
		if second.Bounds.X-first.Bounds.X-first.Bounds.W != 4 {
			t.Fatalf("gap %g failed to use the default: %+v %+v", gap, first.Bounds, second.Bounds)
		}
	}
}
