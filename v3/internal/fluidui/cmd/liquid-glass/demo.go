package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type glassDemo struct {
	saturation                              float64
	ui                                      *fluidui.UI
	theme                                   fluidui.Theme
	backend                                 *gpudraw.Backend
	backdrop                                *gpu.Shader
	photos                                  []*fluidui.Bitmap
	widgets                                 map[string]*fluidui.Widget
	scene                                   string
	width, height                           float64
	stage                                   fluidui.Rect
	material                                fluidui.GlassOptions
	separation, currentSeparation, lastTime float64
	animate, playing                        bool
	selected                                int
}

func newGlassDemo(scene string, reduced bool) (*glassDemo, error) {
	if scene != "controls" && scene != "music" && scene != "optics" {
		return nil, fmt.Errorf("scene must be controls, music, or optics")
	}
	photos, err := musicPhotos()
	if err != nil {
		return nil, err
	}
	shader, err := gpu.NewShader([]byte(demoBackdropShader))
	if err != nil {
		return nil, err
	}
	d := &glassDemo{ui: fluidui.NewUI(), theme: fluidui.NeutralLight(), backdrop: shader, photos: photos, widgets: map[string]*fluidui.Widget{}, scene: scene, width: 1180, height: 820, separation: 1, currentSeparation: 1, playing: true, material: fluidui.GlassOptions{Radius: 32, Thickness: 11, BevelRadius: 9, ReducedTransparency: reduced}}
	if scene == "optics" {
		d.material.Variant = fluidui.GlassClear
	}
	d.theme.Background = ink(0xf5f5f7)
	d.theme.Accent = color.NRGBA{R: 100, G: 110, B: 130, A: 28}
	d.theme.Primary = ink(0xfa365b)
	root := &fluidui.Widget{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err = d.add(root); err != nil {
		d.close()
		return nil, err
	}
	for i, s := range []string{"controls", "music", "optics"} {
		label := []string{"Joined controls", "Music navigation", "Optical test"}[i]
		w := d.button("scene-"+s, "root", label, func() {
			d.scene = s
			if s == "optics" {
				d.material.Variant = fluidui.GlassClear
			}
			d.layout()
		})
		w.Tooltip = label
	}
	d.button("variant", "root", "Material: Regular", func() {
		if d.material.Variant == fluidui.GlassRegular {
			d.material.Variant = fluidui.GlassClear
		} else {
			d.material.Variant = fluidui.GlassRegular
		}
		d.sync()
	})
	d.button("contrast", "root", "More contrast", func() { d.material.ReducedTransparency = !d.material.ReducedTransparency; d.sync() })
	d.button("animate", "root", "Animate backdrop", func() { d.animate = !d.animate; d.sync() })
	d.button("join", "root", "Separate controls", func() {
		if d.separation < 1.1 {
			d.separation = 1.7
		} else {
			d.separation = 1
		}
		d.sync()
	})
	d.mustAdd(&fluidui.Widget{ID: "saturation", Parent: "root", Kind: fluidui.SliderKind, Min: 0, Max: 3, Step: .05, Value: 1.5, Flex: absolute(fluidui.Rect{}), OnEvent: func(e fluidui.Event) {
		if e.Type == fluidui.Change {
			d.saturation = e.Value.(float64)
			d.material.Saturation = &d.saturation
			d.sync()
		}
	}})
	d.custom("saturation-label", "root", func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Text(b, fmt.Sprintf("Saturation  %.0f%%", d.widgets["saturation"].Value*100), 12, 500, ink(0x626269), false)
	})
	for _, spec := range []struct {
		id, label string
		value     *float64
	}{{"thickness", "Thickness", &d.material.Thickness}, {"bevel-radius", "Bevel radius", &d.material.BevelRadius}} {
		d.mustAdd(&fluidui.Widget{ID: spec.id, Parent: "root", Kind: fluidui.SliderKind, Min: .5, Max: 64, Step: .5, Value: *spec.value, Flex: absolute(fluidui.Rect{}), OnEvent: func(e fluidui.Event) {
			if e.Type == fluidui.Change {
				*spec.value = e.Value.(float64)
				d.sync()
			}
		}})
		d.custom(spec.id+"-label", "root", func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Text(b, fmt.Sprintf("%s  %.1f px", spec.label, d.widgets[spec.id].Value), 12, 500, ink(0x626269), false)
		})
	}
	d.custom("reference", "root", d.paintReference)
	d.custom("material-study", "root", d.paintStudy)
	for _, spec := range []struct {
		id     string
		radius float64
	}{{"player", 30}, {"navigation", 36}, {"search", 36}} {
		options := d.material
		options.Radius = spec.radius
		d.mustAdd(&fluidui.Widget{ID: spec.id, Parent: "root", Kind: fluidui.FlexKind, Glass: &options, Flex: absolute(fluidui.Rect{})})
	}
	d.custom("player-art", "player", d.paintAlbum)
	d.custom("player-title", "player", func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Text(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H * .55}, "Golden Hour", 17, 500, ink(0x171717), false)
		r.Text(fluidui.Rect{X: b.X, Y: b.Y + b.H*.5, W: b.W, H: b.H * .5}, "Sunday Club", 13, 400, ink(0x5d5652), false)
	})
	d.iconButton("play", "player", "Pause", func() { d.playing = !d.playing }, func() string {
		if d.playing {
			return "pause"
		}
		return "play"
	})
	d.iconButton("next", "player", "Next track", func() { d.selected = (d.selected + 1) % 4 }, func() string { return "next" })
	for i, name := range []string{"Home", "New", "Radio", "Library"} {
		i := i
		id := fmt.Sprintf("tab-%d", i)
		d.button(id, "navigation", "", func() { d.selected = i })
		d.widgets[id].Tooltip = name
		d.custom(id+"-art", "navigation", func(r *fluidui.Renderer, b fluidui.Rect) { d.paintTab(r, b, i, name) })
	}
	d.iconButton("search-action", "search", "Search", func() { d.selected = 4 }, func() string { return "search" })
	d.layout()
	return d, nil
}

func (d *glassDemo) close() {
	if d.backdrop != nil {
		d.backdrop.Dispose()
		d.backdrop = nil
	}
}
func (d *glassDemo) add(w *fluidui.Widget) error {
	if err := d.ui.Add(w); err != nil {
		return err
	}
	d.widgets[w.ID] = w
	return nil
}
func (d *glassDemo) mustAdd(w *fluidui.Widget) {
	if err := d.add(w); err != nil {
		panic(err)
	}
}
func (d *glassDemo) button(id, parent, label string, action func()) *fluidui.Widget {
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Text: label, Variant: fluidui.Ghost, Flex: absolute(fluidui.Rect{}), OnEvent: func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			action()
		}
	}}
	d.mustAdd(w)
	return w
}
func (d *glassDemo) custom(id, parent string, paint func(*fluidui.Renderer, fluidui.Rect)) {
	d.mustAdd(&fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CustomKind, Flex: absolute(fluidui.Rect{}), Paint: paint})
}
func (d *glassDemo) iconButton(id, parent, label string, action func(), symbol func() string) {
	d.button(id, parent, "", action).Tooltip = label
	d.custom(id+"-art", parent, func(r *fluidui.Renderer, b fluidui.Rect) { d.icon(b, symbol(), ink(0x191919)) })
}
func absolute(b fluidui.Rect) *fluidui.FlexStyle {
	return &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(b.X), Top: fluidui.Px(b.Y), Width: fluidui.Px(b.W), Height: fluidui.Px(b.H)}
}
func (d *glassDemo) place(id string, b fluidui.Rect) { d.widgets[id].Flex = absolute(b) }
func (d *glassDemo) pair(id string, b fluidui.Rect)  { d.place(id, b); d.place(id+"-art", b) }
func (d *glassDemo) sync() {
	saturation := 1.5
	if d.material.Variant == fluidui.GlassClear {
		saturation = 1.3
	}
	if d.material.Saturation != nil {
		saturation = *d.material.Saturation
	}
	d.widgets["saturation"].Value = saturation
	d.widgets["thickness"].Value = d.material.Thickness
	d.widgets["bevel-radius"].Value = d.material.BevelRadius
	d.widgets["variant"].Text = "Material: Regular"
	if d.material.Variant == fluidui.GlassClear {
		d.widgets["variant"].Text = "Material: Clear"
	}
	d.widgets["contrast"].Text = "More contrast"
	if d.material.ReducedTransparency {
		d.widgets["contrast"].Text = "Less contrast"
	}
	d.widgets["animate"].Text = "Animate backdrop"
	if d.animate {
		d.widgets["animate"].Text = "Pause backdrop"
	}
	d.widgets["join"].Text = "Separate controls"
	if d.separation > 1.1 {
		d.widgets["join"].Text = "Join controls"
	}
	for _, id := range []string{"player", "navigation", "search"} {
		w := d.widgets[id]
		radius := w.Glass.Radius
		*w.Glass = d.material
		w.Glass.Radius = radius
	}
}
func (d *glassDemo) layout() {
	const margin = 36.
	for i, s := range []string{"controls", "music", "optics"} {
		d.place("scene-"+s, fluidui.Rect{X: margin + float64(i)*158, Y: 84, W: 154, H: 38})
	}
	d.stage = fluidui.Rect{X: margin, Y: 144, W: d.width - 2*margin, H: d.height - 346}
	d.place("material-study", d.stage)
	d.place("reference", fluidui.Rect{X: margin, Y: d.height - 188, W: d.width - 2*margin, H: 35})
	columnWidth := (d.width - 2*margin - 24) / 2
	for i, id := range []string{"thickness", "bevel-radius"} {
		x := margin + float64(i)*(columnWidth+24)
		d.place(id+"-label", fluidui.Rect{X: x, Y: d.height - 145, W: 136, H: 28})
		d.place(id, fluidui.Rect{X: x + 144, Y: d.height - 145, W: math.Min(400, columnWidth-144), H: 28})
	}
	d.place("saturation-label", fluidui.Rect{X: margin, Y: d.height - 111, W: 158, H: 28})
	d.place("saturation", fluidui.Rect{X: margin + 166, Y: d.height - 111, W: math.Min(400, d.width-2*margin-166), H: 28})
	rowY := d.height - 62
	widths := []float64{156, 182, 156, 154}
	x := margin
	for i, id := range []string{"variant", "contrast", "animate", "join"} {
		w := widths[i]
		if d.width < 860 {
			w = (d.width - 2*margin - 12) / 4
		}
		d.place(id, fluidui.Rect{X: x, Y: rowY, W: w, H: 36})
		x += w + 4
	}
	d.widgets["join"].Hidden = d.scene != "controls"
	music := d.scene == "music"
	for _, id := range []string{"player", "navigation", "search"} {
		d.widgets[id].Hidden = !music
	}
	if music {
		factor := math.Min(math.Min(d.stage.W-56, 730)/871, .56*d.stage.H/297)
		w := 871 * factor
		x := d.stage.X + (d.stage.W-w)/2
		y := d.stage.Y + d.stage.H*.44
		playerH := 122 * factor
		navH := 155 * factor
		gap := 20 * factor
		d.place("player", fluidui.Rect{X: x, Y: y, W: w, H: playerH})
		d.place("player-art", fluidui.Rect{X: 40 * factor, Y: 24 * factor, W: 75 * factor, H: 75 * factor})
		d.place("player-title", fluidui.Rect{X: 135 * factor, Y: 20 * factor, W: w - 335*factor, H: 82 * factor})
		d.pair("play", fluidui.Rect{X: w - 175*factor, Y: 23 * factor, W: 66 * factor, H: 76 * factor})
		d.pair("next", fluidui.Rect{X: w - 94*factor, Y: 23 * factor, W: 66 * factor, H: 76 * factor})
		navW := 694 * factor
		d.place("navigation", fluidui.Rect{X: x, Y: y + playerH + gap, W: navW, H: navH})
		d.place("search", fluidui.Rect{X: x + w - navH, Y: y + playerH + gap, W: navH, H: navH})
		for i := 0; i < 4; i++ {
			d.pair(fmt.Sprintf("tab-%d", i), fluidui.Rect{X: 8*factor + float64(i)*(navW-16*factor)/4, Y: 8 * factor, W: (navW - 16*factor) / 4, H: navH - 16*factor})
		}
		d.pair("search-action", fluidui.Rect{X: 8 * factor, Y: 8 * factor, W: navH - 16*factor, H: navH - 16*factor})
		d.widgets["player"].Glass.Radius = playerH / 2
		d.widgets["navigation"].Glass.Radius = navH / 2
		d.widgets["search"].Glass.Radius = navH / 2
	}
	d.sync()
	_ = d.ui.Layout(fluidui.Rect{W: d.width, H: d.height})
}
func ink(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}
