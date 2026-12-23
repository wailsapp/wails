package fluiduidemo

import (
	"fmt"
	"hash/fnv"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func (s *workspaceStudy) layers() fluidui.Element {
	children := []fluidui.Element{fluidui.Text("COMPOSITION / 3 LAYERS").ID("layers-section").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}
	for i, name := range []string{"Orbital forms", "Color bands", "Paper surface"} {
		children = append(children, fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, Height: fluidui.Px(42), NoShrink: true, AlignItems: fluidui.AlignCenter},
			fluidui.Checkbox().ID(fmt.Sprintf("layer-check-%d", i)).Checked().OnChange(func(on bool) { s.visible[i] = on; s.log(name + " visibility changed") }),
			fluidui.NewIcon(lucide.Layers, fluidui.IconOptions{}).ID(fmt.Sprintf("layer-icon-%d", i)), fluidui.NewText(name, fluidui.TextProps{Truncate: true}).ID(fmt.Sprintf("layer-label-%d", i))).ID(fmt.Sprintf("layer-row-%d", i)))
	}
	children = append(children, fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("layer-spacer"), fluidui.Text("Visibility follows the panel.").ID("layers-retained").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	return workspaceBody("layers-body", children...)
}
func (s *workspaceStudy) properties() fluidui.Element {
	rows := []fluidui.Element{fluidui.NewText("Composition", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("properties-title"), fluidui.Text("Adjust the live vector canvas").ID("properties-description").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}
	for _, p := range []struct {
		name     string
		value    *float64
		min, max float64
	}{{"Scale", &s.scale, 20, 100}, {"Offset", &s.offset, -60, 60}, {"Intensity", &s.intensity, 0, 100}} {
		label := fluidui.Text(fmt.Sprintf("%.0f", *p.value)).ID("property-value-" + p.name).FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
		rows = append(rows, fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter}, fluidui.NewText(p.name, fluidui.TextProps{Truncate: true}).ID("property-name-"+p.name).WithFlex(fluidui.FlexStyle{Grow: 1}), label).ID("property-label-"+p.name),
			fluidui.Slider().ID("property-slider-"+p.name).Position(*p.value).OnChange(func(v float64) { *p.value = v; label.Widget.Text = fmt.Sprintf("%.0f", v) }).Range(p.min, p.max).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(26), NoShrink: true}))
	}
	rows = append(rows, disclosure("workspace-guides", "View options", true, fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, Padding: fluidui.AllEdges(8), AlignItems: fluidui.AlignCenter}, fluidui.Checkbox().ID("canvas-grid").Checked().OnChange(func(v bool) { s.grid = v }), fluidui.NewText("Show grid", fluidui.TextProps{Truncate: true}).ID("grid-label")).ID("grid-row")),
		fluidui.Text("Move this panel; values stay intact.").ID("property-move-help").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	return workspaceBody("properties-body", rows...)
}
func (s *workspaceStudy) assets() fluidui.Element {
	swatches := []color.NRGBA{fluidui.RGB(0x658cff), fluidui.RGB(0xeaa05c), fluidui.RGB(0x7bbda6), fluidui.RGB(0xb994e3), fluidui.RGB(0xda7884), fluidui.RGB(0x8aa6be)}
	names := []string{"Cobalt", "Amber", "Sage", "Iris", "Rose", "Slate"}
	cards := []fluidui.Element{}
	for i, c := range swatches {
		e := fluidui.Button(names[i]).ID(fmt.Sprintf("swatch-%d", i)).Variant(fluidui.Ghost).OnClick(func() {
			s.tint = c
			for k, card := range cards {
				card.Widget.Checked = swatches[k] == c // (the card shows what is applied: it paints from itself)
			}
			s.log("Applied " + names[i] + " swatch")
		}).WithFlex(fluidui.FlexStyle{Basis: fluidui.Px(108), Grow: 1, Height: fluidui.Px(110), NoShrink: true})
		e.Widget.Checked = s.tint == c
		e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
			b := w.Bounds
			r.Fill(b, 5, r.Theme.Background)
			r.FillVerticalGradient(fluidui.Rect{X: b.X + 6, Y: b.Y + 6, W: max(0, b.W-12), H: 70}, 3, c, fluidui.RGB(0x172339))
			r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + 79, W: max(0, b.W-16), H: 24}, w.Text, 12, 500, r.Theme.Foreground, false)
			if w.Checked || state.Focused {
				r.Border(b, 5, 2, r.Theme.Primary)
			} else {
				r.Border(b, 5, 1, r.Theme.Border)
			}
			return true
		}
		fluidui.RegisterPurePainter(uihost.Key{}, e.Widget.PaintControl)
		cards = append(cards, e)
	}
	return workspaceBody("assets-body", fluidui.Text("COLOR LIBRARY · Click a swatch to apply it").ID("assets-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 10}, cards...).ID("swatch-grid"))
}
func (s *workspaceStudy) canvas() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
		s.keyed(fluidui.NewCustom(s.paintComposition).ID("composition-canvas").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(140)})),
		fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 16, Right: 16}, Height: fluidui.Px(28), NoShrink: true, AlignItems: fluidui.AlignCenter}, fluidui.Text("Vector composition · Native GPU geometry · Fit to panel").ID("canvas-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})).ID("canvas-caption-row")).ID("composition-body")
}
func (s *workspaceStudy) paintComposition(r *fluidui.Renderer, b fluidui.Rect) {
	r.Fill(b, 0, r.Theme.Background)
	if s.grid {
		for x := b.X + 16; x < b.X+b.W; x += 24 {
			r.Fill(fluidui.Rect{X: x, Y: b.Y, W: 1, H: b.H}, 0, color.NRGBA{R: 120, G: 145, B: 180, A: 13})
		}
		for y := b.Y + 16; y < b.Y+b.H; y += 24 {
			r.Fill(fluidui.Rect{X: b.X, Y: y, W: b.W, H: 1}, 0, color.NRGBA{R: 120, G: 145, B: 180, A: 13})
		}
	}
	w := max(0, min(b.W-40, (b.H-40)*1.35))
	h := w / 1.35
	if w < 10 {
		return
	}
	paper := fluidui.Rect{X: b.X + (b.W-w)/2, Y: b.Y + (b.H-h)/2, W: w, H: h}
	r.Shadow(fluidui.Rect{X: paper.X, Y: paper.Y + 5, W: w, H: h}, 2, 12, color.NRGBA{A: 90})
	if s.visible[2] {
		r.FillVerticalGradient(paper, 2, fluidui.RGB(0xf0eee7), fluidui.RGB(0xd8d8d2))
	} else {
		r.Fill(paper, 2, r.Theme.Card)
	}
	unit := w / 600
	if s.visible[1] {
		for i := 0; i < 7; i++ {
			y := paper.Y + h*.55 + float64(i)*h*.042
			c := s.tint
			c.A = uint8(s.intensity / 100 * 200)
			r.Fill(fluidui.Rect{X: paper.X + w*.09, Y: y, W: w * .82, H: h * .024}, h*.012, c)
		}
	}
	if s.visible[0] {
		cx, cy := paper.X+w*(.53+s.offset/250), paper.Y+h*.43
		radius := w * (.11 + s.scale/650)
		c := s.tint
		c.A = uint8(s.intensity / 100 * 255)
		r.FillVerticalGradient(fluidui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}, radius, c, fluidui.RGB(0x253453))
		for i := 0; i < 3; i++ {
			rr := radius * (1.1 + float64(i)*.1)
			points := make([][2]float64, 65)
			for j := range points {
				a := float64(j) / 64 * math.Pi * 2
				points[j] = [2]float64{cx + math.Cos(a)*rr, cy + math.Sin(a)*rr*.48}
			}
			for j := 1; j < len(points); j++ {
				a, z := points[j-1], points[j]
				dx, dy := z[0]-a[0], z[1]-a[1]
				length := math.Hypot(dx, dy)
				nx, ny := -dy/length*max(.7, unit)/2, dx/length*max(.7, unit)/2
				r.Polygon([][2]float64{{a[0] + nx, a[1] + ny}, {z[0] + nx, z[1] + ny}, {z[0] - nx, z[1] - ny}, {a[0] - nx, a[1] - ny}}, color.NRGBA{R: 48, G: 67, B: 98, A: 110})
			}
		}
	}
	if w > 260 {
		r.Text(fluidui.Rect{X: paper.X + w*.07, Y: paper.Y + h*.035, W: w * .8, H: h * .09}, "FLUIDUI / FORM STUDY", max(10, 14*unit), 600, fluidui.RGB(0x283c54), false)
		r.Text(fluidui.Rect{X: paper.X + w*.07, Y: paper.Y + h*.88, W: w * .86, H: h * .07}, "01    COLOUR, SPACE & BALANCE", max(9, 11*unit), 500, fluidui.RGB(0x34465b), false)
	}
}

// canvas keys a view of the composition by what it is painted from (fluidui.Widget.PaintKey).
func (s *workspaceStudy) keyed(e fluidui.Element) fluidui.Element {
	e.Widget.PaintKey = s.paintKey
	return e
}

func (s *workspaceStudy) paintKey() uint64 {
	h := fnv.New64a()
	fmt.Fprint(h, s.scale, s.offset, s.intensity, s.tint, s.visible, s.grid)
	return h.Sum64()
}
