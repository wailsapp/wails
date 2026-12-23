package fluidui

import "testing"

func controlLayout(t *testing.T, parent FlexStyle, child *Widget) Rect {
	t.Helper()
	ui := NewUI()
	ui.MeasureWidget = func(*Widget) (float64, float64) { return 80, 32 }
	root := &Widget{ID: "root", Kind: FlexKind, Flex: &parent}
	child.Parent = "root"
	addWidget(t, ui, root)
	addWidget(t, ui, child)
	if err := ui.Layout(Rect{W: 500, H: 500}); err != nil {
		t.Fatal(err)
	}
	bounds, _ := ui.Bounds(child.ID)
	return bounds
}

func TestControlsKeepTheirNaturalSizeInFlexParents(t *testing.T) {
	row := FlexStyle{Direction: Row, Width: Px(300), Height: Px(70)}
	tightRow := FlexStyle{Direction: Row, Width: Px(24), Height: Px(70)}
	tightColumn := FlexStyle{Direction: Column, Width: Px(300), Height: Px(10)}
	for _, test := range []struct {
		name   string
		parent FlexStyle
		kind   Kind
		w, h   float64
	}{
		{"button in a tall row", row, ButtonKind, 80, 32},
		{"button in a tight row", tightRow, ButtonKind, 80, 32},
		{"button in a short column stretches its width", tightColumn, ButtonKind, 300, 32},
		{"checkbox in a short column", tightColumn, CheckboxKind, 80, 32},
		{"slider takes a row's free width", row, SliderKind, 300, 32},
		{"slider in a column stays its natural height", tightColumn, SliderKind, 300, 32},
		{"labels are not controls", row, LabelKind, 80, 70},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := controlLayout(t, test.parent, &Widget{ID: "control", Kind: test.kind, Max: 100, Step: 1})
			if got.W != test.w || got.H != test.h {
				t.Fatalf("got %vx%v, want %vx%v", got.W, got.H, test.w, test.h)
			}
		})
	}
}

func TestControlsCanStillOptIntoFlexing(t *testing.T) {
	row := FlexStyle{Direction: Row, Width: Px(24), Height: Px(70)}
	stretched := controlLayout(t, row, &Widget{ID: "control", Kind: ButtonKind, Flex: &FlexStyle{AlignSelf: AlignStretch}})
	if stretched.H != 70 {
		t.Fatalf("explicit AlignSelf ignored: height %v", stretched.H)
	}
	shrunk := controlLayout(t, row, &Widget{ID: "control", Kind: ButtonKind, Flex: &FlexStyle{Shrink: 1}})
	if shrunk.W != 24 {
		t.Fatalf("explicit Shrink ignored: width %v", shrunk.W)
	}
	sized := controlLayout(t, FlexStyle{Direction: Row, Width: Px(300), Height: Px(70)}, &Widget{ID: "control", Kind: SliderKind, Max: 100, Step: 1, Flex: &FlexStyle{Width: Px(120)}})
	if sized.W != 120 {
		t.Fatalf("a sized slider grew: width %v", sized.W)
	}
}
