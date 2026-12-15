package fluidui

import (
	"image"
	"math"
	"testing"
)

// These dimensions are independently checked by reference/flex-check.mjs
// against Chromium, including the differences between stretch and flex-start.
func TestFlexAspectRatioSizing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		parent FlexStyle
		item   FlexStyle
		want   Rect
	}{
		{"width supplies height", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(160), AspectRatio: 2}, Rect{0, 0, 160, 80}},
		{"height supplies width", FlexStyle{AlignItems: AlignStart}, FlexStyle{Height: Px(60), AspectRatio: 2}, Rect{0, 0, 120, 60}},
		{"definite dimensions override ratio", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(160), Height: Px(60), AspectRatio: 2}, Rect{0, 0, 160, 60}},
		{"width constrained before transfer", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(160), MaxWidth: Px(100), AspectRatio: 2}, Rect{0, 0, 100, 50}},
		{"height limit overrides ratio", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(160), MaxHeight: Px(30), AspectRatio: 2}, Rect{0, 0, 160, 30}},
		{"automatic limits transfer", FlexStyle{AlignItems: AlignStart}, FlexStyle{MaxHeight: Px(30), AspectRatio: 2}, Rect{0, 0, 60, 30}},
		{"automatic minimum transfers", FlexStyle{AlignItems: AlignStart}, FlexStyle{MinHeight: Px(80), AspectRatio: 2}, Rect{0, 0, 160, 80}},
		{"row stretch overrides ratio", FlexStyle{}, FlexStyle{Width: Px(100), AspectRatio: 2}, Rect{0, 0, 100, 200}},
		{"column stretch supplies width", FlexStyle{Direction: Column}, FlexStyle{AspectRatio: 2}, Rect{0, 0, 400, 200}},
		{"column stretch uses limited width", FlexStyle{Direction: Column}, FlexStyle{AspectRatio: 2, MaxWidth: Px(100)}, Rect{0, 0, 100, 50}},
		{"column height supplies width", FlexStyle{Direction: Column, AlignItems: AlignStart}, FlexStyle{AspectRatio: 2, Height: Px(60)}, Rect{0, 0, 120, 60}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := testFlex(t, tc.parent, flexLeaf("image", 100, 20, &tc.item))
			layoutAt(t, ui, 400, 200)
			checkRect(t, ui, "image", tc.want)
		})
	}
}

func TestFlexImageUsesIntrinsicRatioWithoutRenderer(t *testing.T) {
	bitmap, err := NewBitmap(image.NewRGBA(image.Rect(0, 0, 100, 50)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		parent, item FlexStyle
		want         Rect
	}{
		{"natural", FlexStyle{AlignItems: AlignStart}, FlexStyle{}, Rect{0, 0, 100, 50}},
		{"width only", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(120)}, Rect{0, 0, 120, 60}},
		{"height only", FlexStyle{AlignItems: AlignStart}, FlexStyle{Height: Px(60)}, Rect{0, 0, 120, 60}},
		{"both definite", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(120), Height: Px(40)}, Rect{0, 0, 120, 40}},
		{"explicit ratio", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(120), AspectRatio: 1}, Rect{0, 0, 120, 120}},
		{"natural max height", FlexStyle{AlignItems: AlignStart}, FlexStyle{MaxHeight: Px(30)}, Rect{0, 0, 60, 30}},
		{"row grows", FlexStyle{AlignItems: AlignStart}, FlexStyle{Grow: 1}, Rect{0, 0, 400, 200}},
		{"row shrinks", FlexStyle{AlignItems: AlignStart}, FlexStyle{Width: Px(600)}, Rect{0, 0, 400, 200}},
		{"row stretch", FlexStyle{}, FlexStyle{Width: Px(100)}, Rect{0, 0, 100, 200}},
		{"column stretch", FlexStyle{Direction: Column}, FlexStyle{MaxWidth: Px(100)}, Rect{0, 0, 100, 50}},
		{"absolute intrinsic", FlexStyle{}, FlexStyle{Position: Absolute, Left: Px(20), Right: Px(20), Top: Px(20), Bottom: Px(20)}, Rect{20, 20, 100, 50}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, fit := range []ImageFit{ImageFill, ImageContain, ImageCover, ImageNone, ImageScaleDown} {
				ui := testFlex(t, tc.parent, &Widget{ID: "image", Kind: ImageKind, Image: bitmap, ImageFit: fit, Flex: &tc.item})
				layoutAt(t, ui, 400, 200)
				checkRect(t, ui, "image", tc.want)
			}
		})
	}
}

func TestFlexImageRatioUpdatesWhenBitmapChanges(t *testing.T) {
	wide, err := NewBitmap(image.NewRGBA(image.Rect(0, 0, 100, 50)))
	if err != nil {
		t.Fatal(err)
	}
	square, err := NewBitmap(image.NewRGBA(image.Rect(0, 0, 40, 40)))
	if err != nil {
		t.Fatal(err)
	}
	style := &FlexStyle{Width: Percent(50), NoShrink: true}
	w := &Widget{ID: "image", Kind: ImageKind, Image: wide, Flex: style}
	ui := testFlex(t, FlexStyle{AlignItems: AlignStart}, w)
	layoutAt(t, ui, 400, 300)
	checkRect(t, ui, "image", Rect{0, 0, 200, 100})
	w.Image = square
	layoutAt(t, ui, 300, 300)
	checkRect(t, ui, "image", Rect{0, 0, 150, 150})
	if style.AspectRatio != 0 {
		t.Fatal("intrinsic ratio mutated the caller's style")
	}
	w.Image = nil
	layoutAt(t, ui, 300, 300)
	checkRect(t, ui, "image", Rect{0, 0, 150, 0})
}

func TestFlexAspectRatioTracksFlexAllocationAndResize(t *testing.T) {
	ui := testFlex(t, FlexStyle{AlignItems: AlignStart, Gap: 20},
		flexLeaf("image", 0, 0, &FlexStyle{AspectRatio: 2, Width: Px(100), Grow: 1}),
		flexLeaf("aside", 80, 30, &FlexStyle{NoShrink: true}),
	)
	for _, width := range []float64{400, 250, 600, 180, 400} {
		layoutAt(t, ui, width, 320)
		checkRect(t, ui, "image", Rect{0, 0, width - 100, (width - 100) / 2})
	}
	// A column flex-grow changes the allocated height; with an automatic width
	// and start alignment, that final height becomes the ratio's source axis.
	column := testFlex(t, FlexStyle{Direction: Column, AlignItems: AlignStart}, flexLeaf("image", 100, 20, &FlexStyle{AspectRatio: 2, Basis: Px(0), Grow: 1}))
	layoutAt(t, column, 500, 200)
	checkRect(t, column, "image", Rect{0, 0, 400, 200})
}

func TestFlexAspectRatioNestedResponsiveContent(t *testing.T) {
	ui := testFlex(t, FlexStyle{Direction: Column}, &Widget{ID: "article", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Percent(100), Gap: 12, NoShrink: true}})
	addWidget(t, ui, &Widget{ID: "image", Kind: CustomKind, Parent: "article", Bounds: Rect{W: 640, H: 360}, Flex: &FlexStyle{Width: Percent(100), AspectRatio: 16.0 / 9, NoShrink: true}})
	addWidget(t, ui, &Widget{ID: "caption", Kind: CustomKind, Parent: "article", Bounds: Rect{W: 100, H: 24}})
	for _, width := range []float64{320, 480, 240, 320} {
		layoutAt(t, ui, width, 500)
		checkRect(t, ui, "image", Rect{0, 0, width, width * 9 / 16})
		checkRect(t, ui, "caption", Rect{0, width*9/16 + 12, width, 24})
		checkRect(t, ui, "article", Rect{0, 0, width, width*9/16 + 36})
	}
}

func TestFlexAspectRatioAbsoluteInsets(t *testing.T) {
	ui := testFlex(t, FlexStyle{}, flexLeaf("image", 0, 0, &FlexStyle{AspectRatio: 2, Position: Absolute, Left: Px(20), Right: Px(20), Top: Px(8)}))
	layoutAt(t, ui, 400, 300)
	checkRect(t, ui, "image", Rect{20, 8, 360, 180})
	ui.byID["image"].Flex.Bottom = Px(12)
	layoutAt(t, ui, 400, 300)
	// With a ratio, the definite inset-derived width supplies auto height even
	// when top and bottom would otherwise stretch it to a different size.
	checkRect(t, ui, "image", Rect{20, 8, 360, 180})
}

func TestFlexAspectRatioValidation(t *testing.T) {
	for _, ratio := range []float64{-1, math.Inf(1), math.Inf(-1), math.NaN()} {
		ui := NewUI()
		if err := ui.Add(&Widget{ID: "invalid", Kind: FlexKind, Flex: &FlexStyle{AspectRatio: ratio}}); err == nil {
			t.Fatalf("accepted ratio %v", ratio)
		}
	}
	ui := testFlex(t, FlexStyle{}, flexLeaf("image", 100, 20, &FlexStyle{AspectRatio: 2}))
	ui.byID["image"].Flex.AspectRatio = math.NaN()
	if err := ui.Layout(Rect{W: 400, H: 200}); err == nil {
		t.Fatal("accepted invalid runtime ratio")
	}
}
