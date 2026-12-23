package gallery

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// byID returns a retained widget, or nil when the ID is unknown.
func byID(app *UI, id string) *Widget {
	w, _ := app.Lookup(id)
	return w
}

// paintChildren lists a container's children in flex order.
func paintChildren(app *UI, parent string) []*Widget {
	inspection, err := app.InspectElement(parent)
	if err != nil {
		return nil
	}
	children := make([]*Widget, 0, len(inspection.Children))
	for _, id := range inspection.Children {
		children = append(children, byID(app, id))
	}
	slices.SortStableFunc(children, func(a, b *Widget) int { return cmp.Compare(flexOrder(a), flexOrder(b)) })
	return children
}

func flexOrder(w *Widget) int {
	if w.Flex == nil {
		return 0
	}
	return w.Flex.Order
}

func eventText(e Event) string {
	if e.Value == nil {
		return fmt.Sprintf("%s: %s", e.ID, e.Type)
	}
	return fmt.Sprintf("%s: %s → %v", e.ID, e.Type, e.Value)
}

func rgb(value uint32) color.NRGBA { return RGB(value) }

func alpha(c color.Color, a float64) color.Color { return paintcolor.WithOpacity(c, a) }

func clamp(v, low, high float64) float64 { return math.Max(low, math.Min(v, high)) }

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// mixColor blends by premultiplied alpha, as the toolkit's transitions do.
func mixColor(first, second color.Color, t float64) color.NRGBA {
	a := color.NRGBAModel.Convert(first).(color.NRGBA)
	b := color.NRGBAModel.Convert(second).(color.NRGBA)
	t = clamp(t, 0, 1)
	aa, ba := float64(a.A)*(1-t), float64(b.A)*t
	al := aa + ba
	if al == 0 {
		return color.NRGBA{}
	}
	channel := func(x, y uint8) uint8 { return uint8(math.Round((float64(x)*aa + float64(y)*ba) / al)) }
	return color.NRGBA{channel(a.R, b.R), channel(a.G, b.G), channel(a.B, b.B), uint8(math.Round(al))}
}

func bodyText(r *Renderer, b Rect, label string, c color.Color) {
	b.Y += .5
	r.Text(b, label, 14, 400, c, false)
}

func drawBox(r *Renderer, b Rect, radius float64, bg, border color.Color) {
	r.Fill(b.Inset(.5), max(0, radius-.5), bg)
	r.Border(b, radius, 1, border)
}

func drawIcon(r *Renderer, b Rect, name string, c color.Color) {
	if glyph, ok := lucide.Lookup(name); ok {
		_ = r.DrawIcon(b, glyph, IconOptions{Color: c})
	}
}

func paintColorChecker(r *Renderer, b Rect) {
	r.Fill(b, 0, color.NRGBA{224, 224, 224, 255})
	const cell = 6.0
	for y := b.Y; y < b.Y+b.H; y += cell {
		for x := b.X; x < b.X+b.W; x += cell {
			if (int((x-b.X)/cell)+int((y-b.Y)/cell))%2 == 0 {
				r.Fill(Rect{X: x, Y: y, W: min(cell, b.X+b.W-x), H: min(cell, b.Y+b.H-y)}, 0, color.NRGBA{156, 156, 156, 255})
			}
		}
	}
}

// otpSize is the width of a code's cells, with a separator between groups.
func otpSize(options *InputOTPOptions) (float64, float64) {
	return float64(options.MaxLength)*36 + float64(max(1, len(options.Groups))-1)*40, 36
}

func chartCircular(c *ChartOptions) bool {
	return c.Type == ChartPie || c.Type == ChartDonut || c.Type == ChartRadial
}

// focusWidget gives w keyboard focus, or clears focus for nil.
func focusWidget(app *UI, w *Widget, _ bool) {
	if w == nil {
		app.Blur()
		return
	}
	_ = app.Focus(w.ID)
}

// worldBounds returns where w is on screen.
func worldBounds(app *UI, w *Widget) Rect {
	b, _ := app.Bounds(w.ID)
	return b
}
