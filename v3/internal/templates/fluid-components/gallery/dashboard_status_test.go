package gallery

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type taskStatusPaintBackend struct {
	studyTextBackend
	fills []color.NRGBA
	ink   color.NRGBA
}

func (b *taskStatusPaintBackend) Fill(_ fluidui.Rect, _ float64, ink color.Color) {
	b.fills = append(b.fills, color.NRGBAModel.Convert(ink).(color.NRGBA))
}
func (*taskStatusPaintBackend) Border(fluidui.Rect, float64, float64, color.Color) {}
func (b *taskStatusPaintBackend) Text(_ fluidui.Rect, _ string, _ float64, _ int, ink color.Color, _ bool, _ float64) {
	b.ink = color.NRGBAModel.Convert(ink).(color.NRGBA)
}

func TestDashboardStatusContrastOnPaintedCard(t *testing.T) {
	for _, theme := range []fluidui.Theme{look.Light, look.Dark} {
		for _, status := range []string{"Planned", "In Progress", "Review", "Blocked", "Completed"} {
			backend := &taskStatusPaintBackend{}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 200, 60, 1, theme, backend)
			if err != nil {
				t.Fatal(err)
			}
			paintGlassCard(r, fluidui.Rect{W: 200, H: 60}, 10, theme.Primary)
			paintTaskStatus(r, fluidui.Rect{W: 160, H: 40}, status)
			r.Close()
			if len(backend.fills) != 3 {
				t.Fatalf("expected card, pill and dot paints, got %d", len(backend.fills))
			}
			pill := backend.fills[1]
			backing := mixTone(backend.fills[0], pill, float64(pill.A)/255)
			backing.A = 255
			for name, ink := range map[string]color.NRGBA{"text": backend.ink, "dot": backend.fills[2]} {
				ink = mixTone(backing, ink, float64(ink.A)/255)
				ratio := taskStatusContrast(ink, backing)
				t.Logf("dark=%t status=%s %s contrast=%.3f ink=%v backing=%v", theme.Dark, status, name, ratio, ink, backing)
				if ratio < 4.5 {
					t.Errorf("dark=%t %s %s contrast %.3f < 4.5", theme.Dark, status, name, ratio)
				}
			}
		}
	}
}

// Relative luminance uses the same sRGB definition as Borealis palette tests.
func taskStatusContrast(a, b color.NRGBA) float64 {
	luminance := func(c color.NRGBA) float64 {
		channel := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= .04045 {
				return s / 12.92
			}
			return math.Pow((s+.055)/1.055, 2.4)
		}
		return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}
