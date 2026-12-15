package nanoui

import (
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestButtonDefaultsFollowReference(t *testing.T) {
	button := NewButton("button", "Continue", ButtonProps{})
	if button.Widget.Kind != fluidui.ButtonKind {
		t.Fatalf("kind = %q", button.Widget.Kind)
	}
	if button.Widget.Size != ButtonSize || button.Widget.Weight != ButtonFontWeight {
		t.Fatalf("typography = %g/%d", button.Widget.Size, button.Widget.Weight)
	}
	if button.Widget.Flex == nil || button.Widget.Flex.Height != fluidui.Px(ButtonHeight(ButtonSize)) {
		t.Fatalf("flex = %#v", button.Widget.Flex)
	}
	if ButtonHeight(ButtonSize) != 34 {
		t.Fatalf("height = %g, want 34", ButtonHeight(ButtonSize))
	}
	if button.Widget.PaintControl == nil {
		t.Fatal("button has no NanoUI painter")
	}
	if button.Widget.Transition == nil || button.Widget.Transition.Duration != ButtonAnimationDuration ||
		button.Widget.Transition.Easing != fluidui.EaseOut {
		t.Fatalf("transition = %#v", button.Widget.Transition)
	}
	if button.Widget.Accessibility != nil {
		t.Fatalf("unexpected accessibility override: %#v", button.Widget.Accessibility)
	}
	if button.Widget.Icons.Leading.Valid() {
		t.Fatal("zero props introduced an icon")
	}
}

func TestButtonZeroSizeFallsBack(t *testing.T) {
	button := NewButton("button", "Continue", ButtonProps{Size: -1})
	if button.Widget.Size != ButtonSize {
		t.Fatalf("size = %g", button.Widget.Size)
	}
	if button.Widget.Flex.Height != fluidui.Px(ButtonHeight(ButtonSize)) {
		t.Fatalf("height = %#v", button.Widget.Flex.Height)
	}
}

func TestButtonAppearanceMatchesReferenceVariants(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		secondary := buttonAppearanceFor(theme, ButtonSecondary, 0, 0)
		if secondary.fill != theme.Card || secondary.border != theme.Border || secondary.ink != theme.Foreground || !secondary.shadow {
			t.Fatalf("secondary = %#v", secondary)
		}
		if secondary.fill == buttonAppearanceFor(theme, ButtonSecondary, 1, 0).fill {
			t.Fatal("secondary hover did not change the surface")
		}

		primary := buttonAppearanceFor(theme, ButtonPrimary, 0, 0)
		if primary.fill != theme.Primary || primary.ink != theme.PrimaryForeground || primary.shadow {
			t.Fatalf("primary = %#v", primary)
		}
		hovered := buttonAppearanceFor(theme, ButtonPrimary, 1, 0)
		wantHover := buttonMix(theme.Primary, buttonAccentHover(theme), .6)
		if hovered.fill != wantHover {
			t.Fatalf("primary hover = %v, want %v", hovered.fill, wantHover)
		}
		pressed := buttonAppearanceFor(theme, ButtonPrimary, 1, 1)
		wantPress := buttonMix(wantHover, color.NRGBA{A: 255}, .15)
		if pressed.fill != wantPress {
			t.Fatalf("primary press = %v, want %v", pressed.fill, wantPress)
		}

		danger := buttonAppearanceFor(theme, ButtonDanger, 0, 0)
		if danger.fill != theme.Destructive || danger.ink != theme.DestructiveForeground {
			t.Fatalf("danger = %#v", danger)
		}

		ghost := buttonAppearanceFor(theme, ButtonGhost, 0, 0)
		if ghost.fill.A != 0 || ghost.border.A != 0 || ghost.shadow {
			t.Fatalf("resting ghost = %#v", ghost)
		}
		if got := buttonAppearanceFor(theme, ButtonGhost, 1, 0).fill; got != theme.Secondary {
			t.Fatalf("ghost hover = %v, want %v", got, theme.Secondary)
		}
		half := buttonAppearanceFor(theme, ButtonGhost, .5, 0).fill
		if half.R != theme.Secondary.R || half.G != theme.Secondary.G || half.B != theme.Secondary.B || half.A != 128 {
			t.Fatalf("ghost half hover = %v, want %v at half alpha", half, theme.Secondary)
		}
	}
}

func TestButtonRendersThemeVariants(t *testing.T) {
	for _, tc := range []struct {
		name       string
		theme      fluidui.Theme
		props      ButtonProps
		expect     color.NRGBA
		background color.NRGBA
	}{
		{"primary-light", Light(), ButtonProps{Variant: ButtonPrimary}, Light().Primary, Light().Background},
		{"secondary-light", Light(), ButtonProps{Variant: ButtonSecondary}, Light().Card, Light().Background},
		{"danger-light", Light(), ButtonProps{Variant: ButtonDanger}, Light().Destructive, Light().Background},
		{"ghost-light", Light(), ButtonProps{Variant: ButtonGhost}, Light().Background, Light().Background},
		{"primary-dark", Dark(), ButtonProps{Variant: ButtonPrimary}, Dark().Primary, Dark().Background},
		{"secondary-dark", Dark(), ButtonProps{Variant: ButtonSecondary}, Dark().Card, Dark().Background},
		{"danger-dark", Dark(), ButtonProps{Variant: ButtonDanger}, Dark().Destructive, Dark().Background},
		{"ghost-dark", Dark(), ButtonProps{Variant: ButtonGhost}, Dark().Background, Dark().Background},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, img := drawButton(t, tc.theme, tc.props)
			bounds, ok := view.Bounds("button")
			if !ok {
				t.Fatal("button has no layout bounds")
			}
			if bounds.H != ButtonHeight(ButtonSize) {
				t.Fatalf("height = %g", bounds.H)
			}
			if got := pixelAt(img, int(bounds.X+4), int(bounds.Y+bounds.H/2)); got != tc.expect {
				t.Fatalf("fill = %v, want %v", got, tc.expect)
			}
			if got := pixelAt(img, 1, 1); got != tc.background {
				t.Fatalf("background = %v, want %v", got, tc.background)
			}
		})
	}
}

func TestButtonHoverEasesWithoutJump(t *testing.T) {
	theme := Light()
	renderer, err := fluidui.NewRenderer(320, 240, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)
	view := fluidui.NewUI()
	view.MeasureWidget = renderer.MeasureWidget
	button := NewButton("button", "Continue", ButtonProps{Variant: ButtonSecondary}).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(140), Height: fluidui.Px(ButtonHeight(ButtonSize)), NoShrink: true})
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100),
		Padding: fluidui.AllEdges(20), AlignItems: fluidui.AlignStart}, button)
	root.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Background) }
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	view.StepEffects()
	view.Draw(renderer)
	bounds, _ := view.Bounds("button")
	sample := func(img *image.RGBA) color.NRGBA {
		return pixelAt(img, int(bounds.X+4), int(bounds.Y+bounds.H/2))
	}
	rest := sample(renderer.Image())

	view.PointerMove(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	view.StepEffects()
	view.AnimationTime = ButtonAnimationDuration / 2
	view.StepEffects()
	view.Draw(renderer)
	mid := sample(renderer.Image())

	view.AnimationTime = ButtonAnimationDuration * 2
	view.StepEffects()
	view.Draw(renderer)
	final := sample(renderer.Image())

	if rest != fluidui.RGB(0xffffff) {
		t.Fatalf("rest = %v", rest)
	}
	if final != theme.Secondary {
		t.Fatalf("settled hover = %v, want %v", final, theme.Secondary)
	}
	if mid == rest || mid == final {
		t.Fatalf("hover did not ease between states: rest=%v mid=%v final=%v", rest, mid, final)
	}
}

func TestButtonPressEasesAndLowers(t *testing.T) {
	theme := Light()
	renderer, err := fluidui.NewRenderer(320, 240, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)
	view := fluidui.NewUI()
	view.MeasureWidget = renderer.MeasureWidget
	button := NewButton("button", "Continue", ButtonProps{Variant: ButtonPrimary}).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(140), Height: fluidui.Px(ButtonHeight(ButtonSize)), NoShrink: true})
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100),
		Padding: fluidui.AllEdges(20), AlignItems: fluidui.AlignStart}, button)
	root.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Background) }
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	view.StepEffects()
	view.Draw(renderer)
	bounds, _ := view.Bounds("button")
	if got := pixelAt(renderer.Image(), int(bounds.X+4), int(bounds.Y+bounds.H/2)); got != theme.Primary {
		t.Fatalf("rest = %v", got)
	}

	view.PointerMove(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	view.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	view.StepEffects()
	view.AnimationTime = ButtonAnimationDuration * 2
	view.StepEffects()
	view.Draw(renderer)
	pressed := pixelAt(renderer.Image(), int(bounds.X+4), int(bounds.Y+bounds.H/2+bounds.H/2-2))
	hovered := buttonMix(theme.Primary, buttonAccentHover(theme), .6)
	want := buttonMix(hovered, color.NRGBA{A: 255}, .15)
	if pressed != want {
		t.Fatalf("pressed fill = %v, want %v", pressed, want)
	}
}

func TestButtonKeyboardAccessibilityAndName(t *testing.T) {
	clicks := 0
	button := NewButton("button", "Save", ButtonProps{
		Variant: ButtonPrimary, Icon: lucide.Save,
		Label: "Save changes", Description: "Writes the document",
		OnClick: func() { clicks++ },
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(140), Height: fluidui.Px(ButtonHeight(ButtonSize)), NoShrink: true})
	view := fluidui.NewUI()
	if err := view.AddTree(button); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 120}); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("button"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	if clicks != 1 {
		t.Fatalf("enter clicks = %d", clicks)
	}
	view.KeyDown(fluidui.KeySpace, false)
	if clicks != 2 {
		t.Fatalf("space clicks = %d", clicks)
	}

	var node *fluidui.AccessibilityNode
	for _, candidate := range view.AccessibilityTree() {
		if candidate.WidgetID == "button" {
			n := candidate
			node = &n
		}
	}
	if node == nil {
		t.Fatal("button is missing from the accessibility tree")
	}
	if node.Role != fluidui.AccessibilityButton || node.Name != "Save changes" || node.Description != "Writes the document" {
		t.Fatalf("node = %#v", node)
	}
	if node.Actions&fluidui.AccessibilityActivate == 0 {
		t.Fatalf("actions = %v", node.Actions)
	}
}

func TestDisabledButtonStopsInteraction(t *testing.T) {
	clicks := 0
	button := NewButton("button", "Save", ButtonProps{
		Disabled: true, Label: "Save changes",
		OnClick: func() { clicks++ },
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(140), Height: fluidui.Px(ButtonHeight(ButtonSize)), NoShrink: true})
	view := fluidui.NewUI()
	if err := view.AddTree(button); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 120}); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("button"); err == nil {
		t.Fatal("disabled button accepted focus")
	}
	view.KeyDown(fluidui.KeyEnter, false)
	if clicks != 0 {
		t.Fatal("disabled button activated from the keyboard")
	}
	var node *fluidui.AccessibilityNode
	for _, candidate := range view.AccessibilityTree() {
		if candidate.WidgetID == "button" {
			n := candidate
			node = &n
		}
	}
	if node == nil || !node.Disabled || node.Actions != 0 {
		t.Fatalf("disabled node = %#v", node)
	}
}

func TestButtonIconOnlyKeepsNamedAction(t *testing.T) {
	button := NewButton("button", "", ButtonProps{
		Variant: ButtonGhost, Icon: lucide.Plus, Label: "Add item",
	})
	view := fluidui.NewUI()
	renderer, err := fluidui.NewRenderer(320, 240, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)
	view.MeasureWidget = renderer.MeasureWidget
	root := fluidui.NewFlex("root", fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, button)
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 120}); err != nil {
		t.Fatal(err)
	}
	bounds, ok := view.Bounds("button")
	if !ok || bounds.W <= 0 {
		t.Fatalf("bounds = %+v", bounds)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID != "button" {
			continue
		}
		if node.Name != "Add item" || node.Role != fluidui.AccessibilityButton {
			t.Fatalf("node = %#v", node)
		}
		return
	}
	t.Fatal("icon-only button is missing from the accessibility tree")
}

func TestButtonSectionsAppearInBothDemos(t *testing.T) {
	demo := fluidui.NewUI()
	if err := demo.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"button-demo-primary", "button-demo-secondary", "button-demo-ghost", "button-demo-danger",
		"button-demo-icon", "button-demo-icon-only", "button-demo-disabled-secondary",
	} {
		widget, ok := demo.Lookup(id)
		if !ok || widget.Kind != fluidui.ButtonKind {
			t.Fatalf("%s missing or not a native button", id)
		}
	}

	showcase := fluidui.NewUI()
	renderer, err := fluidui.NewRenderer(320, 240, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(renderer.Close)
	showcase.MeasureWidget = renderer.MeasureWidget
	if err := showcase.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := showcase.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-button-primary", "nanoui-button-secondary", "nanoui-button-ghost", "nanoui-button-danger",
		"nanoui-button-icon", "nanoui-button-icon-only", "nanoui-button-focus",
		"nanoui-button-disabled-secondary", "nanoui-button-disabled-primary", "nanoui-button-disabled-icon",
	} {
		widget, ok := showcase.Lookup(id)
		if !ok || widget.Kind != fluidui.ButtonKind || widget.PaintControl == nil {
			t.Fatalf("%s missing or not a NanoUI button", id)
		}
		if bounds, ok := showcase.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
}

func drawButton(t *testing.T, theme fluidui.Theme, props ButtonProps) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	button := NewButton("button", "Continue", props).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(140), Height: fluidui.Px(ButtonHeight(ButtonSize)), NoShrink: true})
	return draw(t, theme, button)
}
