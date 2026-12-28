package stage

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Observe the actual Text calls while preserving every optional backend
// capability through the embedded native backend. Pixels supply the backing.
type boxModelTextProbe struct {
	*gpudraw.Backend
	inks map[string]color.NRGBA
}

func (p *boxModelTextProbe) Text(bounds fluidui.Rect, text string, size float64, weight int, ink color.Color, center bool, tracking float64) {
	p.inks[text] = color.NRGBAModel.Convert(ink).(color.NRGBA)
	p.Backend.Text(bounds, text, size, weight, ink, center, tracking)
}

func TestBoxModelContrastNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) { checkBoxModelContrastNative(t, dark, scale) })
		}
	}
}

func checkBoxModelContrastNative(t *testing.T, dark bool, scale float64) {
	t.Helper()
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	b, err := gpudraw.New(int(440*scale), int(250*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	probe := &boxModelTextProbe{Backend: b, inks: map[string]color.NRGBA{}}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(440*scale), int(250*scale), scale, theme, probe)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.MeasureWidget = r.MeasureWidget
	values := &fluidui.BoxModelValues{Present: true, Margin: [4]float64{24, 16, 24, 16}, Border: [4]float64{1, 1, 1, 1}, Padding: [4]float64{12, 8, 12, 8}, Width: 128, Height: 64, Position: "absolute"}
	diagram := fluidui.NewBoxModel(values).ID("box").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(360), Height: fluidui.Px(190), NoShrink: true})
	backdrop := theme.Card
	host := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Px(400), Height: fluidui.Px(230), Padding: fluidui.AllEdges(20)}, diagram).ID("inspector")
	host.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, backdrop) }
	if err := app.AddTree(host); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 440, H: 250}); err != nil {
		t.Fatal(err)
	}
	var original []color.NRGBA
	for frame := range 2 {
		if frame == 1 {
			backdrop = fluidui.RGB(0xc020b0)
		}
		b.BeginFrame()
		r.Clear()
		clear(probe.inks)
		app.DrawPrepared(r)
		b.EndFrame()
		if record, _ := b.Retained(); record == nil || len(record.Entries) == 0 {
			t.Fatal("diagram produced no retained frame")
		}
		if x, y, n, steps := b.VerifyFrame(); n != 0 {
			t.Fatalf("frame%d differs in%d bytes at%d,%d", frame, n, x, y)
		} else if steps != 0 {
			t.Logf("frame%d: %d one-step channels within existing tolerance", frame, steps)
		}
		saveEffectFrame(t, b, fmt.Sprintf("boxmodel-dark-%t-%gx-%d.png", dark, scale, frame))
		pixels := make([]byte, int(440*scale)*int(250*scale)*4)
		b.Image().ReadPixels(pixels)
		bounds, _ := app.Bounds("box")
		outer := bounds.Inset(4)
		ring := math.Floor(min(26, (min(bounds.W, bounds.H)-40)/6))
		ring = max(14, ring)
		for i, label := range []string{"margin", "border", "padding", "128 × 64"} {
			x, y := outer.X+outer.W*.75, outer.Y+ring/2
			if i == 3 {
				x, y = outer.X+outer.W*.25, outer.Y+outer.H*.8
			}
			offset := (int(y*scale)*int(440*scale) + int(x*scale)) * 4
			ink, ok := probe.inks[label]
			if !ok {
				t.Fatalf("native painter omitted %q", label)
			}
			background := color.NRGBA{R: pixels[offset], G: pixels[offset+1], B: pixels[offset+2], A: pixels[offset+3]}
			contrast := nativeBoxContrast(ink, background)
			if contrast < 4.5 {
				t.Fatalf("ring%d contrast%.3f backing%v ink%v", i, contrast, background, ink)
			}
			if frame == 0 {
				original = append(original, background)
			} else if background != original[i] {
				t.Fatalf("host surface changed owned ring%d: %v -> %v", i, original[i], background)
			}
			t.Logf("frame%d ring%d backing=%v foreground=%v contrast=%.3f", frame, i, background, ink, contrast)
			outer = outer.Inset(ring)
		}
		for _, label := range []string{"absolute", "24", "16"} {
			if ink, ok := probe.inks[label]; !ok || ink != probe.inks["margin"] {
				t.Fatalf("margin caption/value %q does not share readable ink", label)
			}
		}
	}
}

func nativeBoxContrast(a, b color.NRGBA) float64 {
	luminance := func(c color.NRGBA) float64 {
		channel := func(value uint8) float64 {
			n := float64(value) / 255
			if n <= .04045 {
				return n / 12.92
			}
			return math.Pow((n+.055)/1.055, 2.4)
		}
		return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}
