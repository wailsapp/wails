package fluidui

import "testing"

func TestRootScrollAreaFlexSizeTracksViewport(t *testing.T) {
	ui := NewUI()
	scroll := idNewScrollArea("scroll", ScrollAreaProps{},
		idNewFlex("content", FlexStyle{Width: Percent(100), Height: Px(1200)}),
	).WithFlex(FlexStyle{Width: Percent(100), Height: Percent(100)})
	if err := ui.AddTree(scroll); err != nil {
		t.Fatal(err)
	}
	for _, viewport := range []Rect{{W: 840, H: 780}, {W: 1100, H: 900}, {W: 500, H: 400}} {
		if err := ui.Layout(viewport); err != nil {
			t.Fatal(err)
		}
		checkRect(t, ui, "scroll", viewport)
		checkRect(t, ui, "content", Rect{W: viewport.W, H: 1200})
	}
}

// A docked workspace is an absolute root below the application toolbar, so
// losing its offset slides it under whatever was drawn above it.
func TestRootAbsoluteFlexInsets(t *testing.T) {
	viewport := Rect{W: 800, H: 600}
	for _, tc := range []struct {
		name  string
		style FlexStyle
		want  Rect
	}{
		{"left and top", FlexStyle{Position: Absolute, Left: Px(40), Top: Px(60), Width: Px(300), Height: Px(200)}, Rect{40, 60, 300, 200}},
		{"right and bottom", FlexStyle{Position: Absolute, Right: Px(40), Bottom: Px(60), Width: Px(300), Height: Px(200)}, Rect{460, 340, 300, 200}},
		{"opposing insets", FlexStyle{Position: Absolute, Left: Px(10), Right: Px(30), Top: Px(20), Height: Px(100)}, Rect{10, 20, 760, 100}},
		{"preferred offset when inset is automatic", FlexStyle{Position: Absolute, Width: Px(300), Height: Px(200)}, Rect{7, 9, 300, 200}},
		{"static ignores insets", FlexStyle{Left: Px(40), Top: Px(60), Width: Px(300), Height: Px(200)}, Rect{7, 9, 300, 200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{7, 9, 4, 4}, Flex: &tc.style})
			if err := ui.Layout(viewport); err != nil {
				t.Fatal(err)
			}
			checkRect(t, ui, "scroll", tc.want)
		})
	}
}

func TestRootControlFlexDimensions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style FlexStyle
		want  Rect
	}{
		{"percentage", FlexStyle{Width: Percent(50), Height: Percent(25)}, Rect{17, 29, 400, 150}},
		{"text scale", FlexStyle{Width: Px(150), Height: TextPx(24)}, Rect{17, 29, 150, 48}},
		{"limits", FlexStyle{Width: Percent(100), Height: Px(10), MaxWidth: Px(300), MinHeight: Px(30)}, Rect{17, 29, 300, 30}},
		{"aspect ratio", FlexStyle{Width: Px(160), AspectRatio: 2}, Rect{17, 29, 160, 80}},
		{"automatic", FlexStyle{}, Rect{7, 9, 90, 36}},
		{"constraints only", FlexStyle{MinWidth: Px(100), MaxHeight: Px(10)}, Rect{17, 29, 100, 10}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.SetTextScale(2); err != nil {
				t.Fatal(err)
			}
			addWidget(t, ui, &Widget{ID: "input", Kind: InputKind, Bounds: Rect{7, 9, 90, 36}, Flex: &tc.style})
			if err := ui.Layout(Rect{10, 20, 800, 600}); err != nil {
				t.Fatal(err)
			}
			checkRect(t, ui, "input", tc.want)
		})
	}
}

func TestRootFlexDimensionsPreserveManualAndParentAllocations(t *testing.T) {
	ui := NewUI()
	manual := &Widget{ID: "manual", Kind: InputKind, Bounds: Rect{7, 9, 90, 36}}
	addWidget(t, ui, manual)
	growOnly := &Widget{ID: "grow-only", Kind: InputKind, Bounds: Rect{W: 90, H: 36}, Flex: &FlexStyle{Grow: 1}}
	addWidget(t, ui, growOnly)
	if err := ui.AddTree(idNewFlex("row", FlexStyle{Width: Px(200), Height: Px(60)},
		idInput("a").WithFlex(FlexStyle{Width: Px(200), Height: Percent(100)}),
		idInput("b").WithFlex(FlexStyle{Width: Px(200), Height: Percent(100)}),
	)); err != nil {
		t.Fatal(err)
	}
	manual.Bounds = Rect{11, 13, 110, 38}
	growOnly.Bounds = Rect{17, 19, 150, 40}
	layoutAt(t, ui, 800, 600)
	checkRect(t, ui, "manual", Rect{11, 13, 110, 38})
	checkRect(t, ui, "grow-only", Rect{17, 19, 150, 40})
	checkRect(t, ui, "a", Rect{W: 100, H: 60})
	checkRect(t, ui, "b", Rect{X: 100, W: 100, H: 60})
}

func TestRootResizableFlexDimensionsReachPanels(t *testing.T) {
	ui, w := resizableFixture(t, nil, 2)
	w.Flex = &FlexStyle{Width: Percent(100), Height: Percent(50)}
	layoutAt(t, ui, 801, 600)
	checkRect(t, ui, "split", Rect{20, 30, 801, 300})
	checkRect(t, ui, "a", Rect{20, 30, 400, 300})
	checkRect(t, ui, "b", Rect{421, 30, 400, 300})
	checkPanelShares(t, ui, w, 50, 50)
}
