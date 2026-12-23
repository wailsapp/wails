//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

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

func drawButton(t *testing.T, theme fluidui.Theme, props ButtonProps) (*fluidui.UI, *image.RGBA) {
	t.Helper()
	button := NewButton("button", "Continue", props).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(140), Height: fluidui.Px(ButtonHeight(ButtonSize)), NoShrink: true})
	return draw(t, theme, button)
}
