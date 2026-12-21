package fluidui

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func comparisonTestImages(t *testing.T) (*Bitmap, *Bitmap) {
	t.Helper()
	makeImage := func(ink color.NRGBA) *Bitmap {
		source := image.NewNRGBA(image.Rect(0, 0, 48, 32))
		for y := 0; y < 32; y++ {
			for x := 0; x < 48; x++ {
				source.SetNRGBA(x, y, ink)
			}
		}
		bitmap, err := NewBitmap(source)
		if err != nil {
			t.Fatal(err)
		}
		return bitmap
	}
	return makeImage(color.NRGBA{R: 210, G: 80, B: 60, A: 255}), makeImage(color.NRGBA{R: 50, G: 130, B: 200, A: 255})
}

func comparisonAccessibilityNode(t *testing.T, view *UI, widgetID string) AccessibilityNode {
	t.Helper()
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == widgetID {
			return node
		}
	}
	t.Fatalf("accessibility node %q not found", widgetID)
	return AccessibilityNode{}
}

func TestImageComparisonPointerKeyboardAndAccessibility(t *testing.T) {
	before, after := comparisonTestImages(t)
	var changes []float64
	var comparison *ImageComparison
	comparisonElement := idNewImageComparison("comparison", ImageComparisonProps{
		Label: "Landscape comparison",
		Before: ImageComparisonImage{
			Bitmap: before, Label: "Original",
		},
		After: ImageComparisonImage{
			Bitmap: after, Label: "Graded",
		},
		Position: 25,
		OnChange: func(position float64) { changes = append(changes, position) },
	}).Into(&comparison)
	view := testUI(t, comparisonElement)

	if comparison.Position() != 25 {
		t.Fatalf("initial position = %v", comparison.Position())
	}
	node := comparisonAccessibilityNode(t, view, "comparison::divider")
	if node.Role != AccessibilitySlider || node.Name != "Landscape comparison divider" || node.Description == "" {
		t.Fatalf("divider semantics: %+v", node)
	}
	if node.Range == nil || node.Range.Min != 0 || node.Range.Max != 100 || node.Range.Value != 25 || node.ValueText != "25% Original / 75% Graded" {
		t.Fatalf("divider range: %+v", node)
	}
	if node.Actions&(AccessibilityIncrement|AccessibilityDecrement|AccessibilityFocus) == 0 {
		t.Fatalf("divider actions: %+v", node)
	}
	if group := comparisonAccessibilityNode(t, view, "comparison"); group.Role != AccessibilityGroup || group.Name != "Landscape comparison" || group.Description == "" {
		t.Fatalf("group semantics: %+v", group)
	}

	if err := view.Focus("comparison::divider"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(KeyRight, false)
	if comparison.Position() != 26 {
		t.Fatalf("right arrow position = %v", comparison.Position())
	}
	view.KeyDown(KeyHome, false)
	if comparison.Position() != 0 {
		t.Fatalf("Home position = %v", comparison.Position())
	}
	view.KeyDown(KeyEnd, false)
	if comparison.Position() != 100 {
		t.Fatalf("End position = %v", comparison.Position())
	}
	if len(changes) != 3 || changes[0] != 26 || changes[1] != 0 || changes[2] != 100 {
		t.Fatalf("keyboard changes = %v", changes)
	}

	bounds, _ := view.Bounds("comparison::divider")
	view.PointerDown(bounds.X+bounds.W*.75, bounds.Y+bounds.H/2)
	if comparison.Position() != 75 {
		t.Fatalf("pointer press position = %v", comparison.Position())
	}
	view.PointerMove(bounds.X+bounds.W*1.4, bounds.Y+bounds.H/2)
	if comparison.Position() != 100 {
		t.Fatalf("captured pointer did not clamp: %v", comparison.Position())
	}
	view.PointerUp(bounds.X+bounds.W*1.4, bounds.Y+bounds.H/2)
	if len(changes) != 5 || changes[3] != 75 || changes[4] != 100 {
		t.Fatalf("pointer changes = %v", changes)
	}

	if !view.PerformAccessibilityAction(comparisonAccessibilityNode(t, view, "comparison::divider").ID, AccessibilityDecrement) {
		t.Fatal("accessibility decrement refused")
	}
	if comparison.Position() != 99 {
		t.Fatalf("accessibility position = %v", comparison.Position())
	}
}

func TestImageComparisonResizeStepAndUnavailableStates(t *testing.T) {
	before, after := comparisonTestImages(t)
	var comparison *ImageComparison
	comparisonElement := idNewImageComparison("resize", ImageComparisonProps{
		Before: ImageComparisonImage{Bitmap: before},
		After:  ImageComparisonImage{Bitmap: after},
		Step:   5,
	}).Into(&comparison)
	view := testUI(t, comparisonElement)
	if comparison.step != 5 || comparison.fit != ImageCover {
		t.Fatalf("defaults: step=%v fit=%q", comparison.step, comparison.fit)
	}
	if !comparison.SetPosition(53) || comparison.Position() != 55 {
		t.Fatalf("step snap = %v", comparison.Position())
	}
	if comparison.SetPosition(200); comparison.Position() != 100 {
		t.Fatalf("upper clamp = %v", comparison.Position())
	}
	var stepped *ImageComparison
	steppedElement := idNewImageComparison("endpoints", ImageComparisonProps{
		Before: ImageComparisonImage{Bitmap: before},
		After:  ImageComparisonImage{Bitmap: after},
		Step:   30,
	}).Into(&stepped)
	endpointView := testUI(t, steppedElement)
	if err := endpointView.Focus("endpoints::divider"); err != nil {
		t.Fatal(err)
	}
	endpointView.KeyDown(KeyEnd, false)
	if stepped.Position() != 100 {
		t.Fatalf("End on stepped divider = %v", stepped.Position())
	}
	endpointView.KeyDown(KeyHome, false)
	if stepped.Position() != 0 {
		t.Fatalf("Home on stepped divider = %v", stepped.Position())
	}

	for _, size := range []Rect{{W: 320, H: 700}, {W: 640, H: 700}, {W: 180, H: 500}} {
		if err := view.Layout(size); err != nil {
			t.Fatal(err)
		}
		bounds, _ := view.Bounds("resize::divider")
		if bounds.W != size.W {
			t.Fatalf("divider width at %v = %v", size, bounds)
		}
		view.PointerDown(bounds.X+bounds.W*.25, bounds.Y+bounds.H/2)
		if comparison.Position() != 25 {
			t.Fatalf("resized pointer position = %v at %v", comparison.Position(), size)
		}
		view.PointerUp(bounds.X+bounds.W*.25, bounds.Y+bounds.H/2)
	}

	comparison.SetImages(ImageComparisonImage{Bitmap: before, Label: "Original"}, ImageComparisonImage{Label: "Graded", Loading: true})
	divider, _ := view.Lookup("resize::divider")
	if !divider.Disabled {
		t.Fatal("divider stayed enabled while an image was loading")
	}
	if err := view.Focus("resize::divider"); err == nil {
		t.Fatal("loading comparison accepted divider focus")
	}
	group := comparisonAccessibilityNode(t, view, "resize")
	if group.Description == "" || comparison.Position() != 25 {
		t.Fatalf("loading semantics: %+v position=%v", group, comparison.Position())
	}

	comparison.SetImages(ImageComparisonImage{Bitmap: before, Label: "Original"}, ImageComparisonImage{Bitmap: after, Label: "Graded", Error: "decode failed"})
	if !divider.Disabled {
		t.Fatal("divider stayed enabled after an image failed")
	}
	if group = comparisonAccessibilityNode(t, view, "resize"); group.Description == "" {
		t.Fatal("failed image has no accessible status")
	}

	comparison.SetImages(ImageComparisonImage{Bitmap: before, Label: "Original"}, ImageComparisonImage{Bitmap: after, Label: "Graded"})
	if divider.Disabled {
		t.Fatal("divider did not recover when both images became ready")
	}
	if err := view.Focus("resize::divider"); err != nil {
		t.Fatal(err)
	}
}

func TestImageComparisonDefaultsAndInvalidInput(t *testing.T) {
	before, after := comparisonTestImages(t)
	var comparison *ImageComparison
	idNewImageComparison("defaults", ImageComparisonProps{
		Before:   ImageComparisonImage{Bitmap: before},
		After:    ImageComparisonImage{Bitmap: after},
		Position: math.NaN(),
		Step:     math.Inf(1),
		Fit:      ImageFit("unknown"),
		Height:   -10,
	}).Into(&comparison)
	if comparison.Position() != 0 || comparison.step != 1 || comparison.fit != ImageCover {
		t.Fatalf("normalized defaults: position=%v step=%v fit=%q", comparison.Position(), comparison.step, comparison.fit)
	}
	if comparison.root.Flex == nil || comparison.root.Flex.Height != Px(220) {
		t.Fatalf("height default: %+v", comparison.root.Flex)
	}
	if comparison.before.Label != "Before" || comparison.after.Label != "After" {
		t.Fatalf("side labels: %q / %q", comparison.before.Label, comparison.after.Label)
	}
}
