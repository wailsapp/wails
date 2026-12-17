package constructor

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// Lights are changed in a panel that pops out of a row of buttons, one for each light
// and one to add a light. The same panel changes the project's lights, from the
// Inspector, and Constructor's own, from Settings. In it a round pad places the
// light: around the pad is where it stands, and in towards the middle is higher up,
// out towards the rim lower down. Beside the pad are the light's strength and colour.
//
// Moving the light, or its strength, or its colour, shows it at once and keeps
// nothing; letting go keeps it, one step to undo.

// lightSource is where a set of lights is kept.
type lightSource struct {
	key     string // "project" or "chrome"
	what    string // what they light, for the panel's heading
	host    string // the overlay the panel opens in, if it opens in one
	lights  func() []viewdoc.LightSettings
	preview func([]viewdoc.LightSettings) // shows lights without keeping them
	stop    func()                        // takes a preview away
	keep    func(undo string, lights []viewdoc.LightSettings)
}

// projectLights are the lights in the project's theme, which the canvas and the
// running application draw.
func (e *Editor) projectLights() lightSource {
	return lightSource{key: "project", what: "This app",
		lights: func() []viewdoc.LightSettings {
			settings, err := e.Document.Project.Settings()
			if err != nil {
				return nil
			}
			return settings.Theme.Lights
		},
		preview: func(next []viewdoc.LightSettings) {
			if preview, err := viewdoc.ToolkitLights(next, e.canvasTheme()); err == nil {
				e.lightPreview = &preview
				e.sceneDirty = true
			}
		},
		stop: func() {
			if e.lightPreview != nil {
				e.lightPreview = nil
				e.sceneDirty = true
			}
		},
		keep: func(undo string, next []viewdoc.LightSettings) {
			e.lightPreview = nil
			if len(next) == 0 {
				next = nil
			}
			err := e.Document.UpdateSettings(undo, func(s *viewdoc.ProjectSettings) { s.Theme.Lights = next })
			e.report(err)
			if err != nil {
				return
			}
			if _, err := e.reloadStyle(); err != nil {
				e.Status = err.Error()
			}
			e.sceneDirty, e.inspectorDirty = true, true
		}}
}

// chromeLights are Constructor's own, in its settings. A preview only shows them: a
// light being dragged rebuilds nothing, and is not kept until it is let go.
func (e *Editor) chromeLights() lightSource {
	return lightSource{key: "chrome", what: "Constructor", host: settingsDialog,
		lights: func() []viewdoc.LightSettings { return e.settings.Lights },
		preview: func(next []viewdoc.LightSettings) {
			lights, err := viewdoc.ToolkitLights(next, fluidui.Theme{})
			if err != nil {
				return
			}
			theme := e.themeTarget
			theme.Lights = lights
			if e.ShowThemeNow != nil {
				e.ShowThemeNow(theme) // it follows the pointer, where a morph would trail it
				return
			}
			e.showChrome(theme)
		},
		stop: func() { e.showChrome(e.themeTarget) },
		keep: func(_ string, next []viewdoc.LightSettings) {
			e.changeSettings(func(s *Settings) { s.Lights = slices.Clone(next) })
			e.syncSettingsDialog()
		}}
}

// showChrome shows the chrome in theme without making it the chrome's theme: the
// host moves the window to it as it does a theme change, and the panels repaint
// from each step without rebuilding.
func (e *Editor) showChrome(theme fluidui.Theme) {
	if e.MorphTheme == nil {
		e.ShowTheme(theme)
		return
	}
	if err := e.MorphTheme(theme); err != nil {
		e.report(err)
	}
}

// newLight is a light added to the ones there: the first a normal one from above,
// the rest softer and from the side opposite the last, to fill what it leaves in shadow.
func newLight(lights []viewdoc.LightSettings) viewdoc.LightSettings {
	if len(lights) == 0 {
		return viewdoc.LightSettings{Intensity: 1}
	}
	return viewdoc.LightSettings{Intensity: .5, Angle: normalAngle(lights[len(lights)-1].Angle + 180)}
}

// normalAngle is an angle in degrees as more than -180 and at most 180.
func normalAngle(a float64) float64 {
	a = math.Mod(a, 360)
	if a <= -180 {
		a += 360
	}
	if a > 180 {
		a -= 360
	}
	return a
}

// The pad: a light is a point on it. Its height runs from the inner ring, as high as
// a light goes, out to the rim, as low; the middle is where what it lights stands.
const (
	padInner  = .35 // the inner ring, as a part of the pad's radius
	padLowest = .25 // how high a light at the rim is
)

// padPoint is where a light is on a pad of radius 1, from its middle, y down.
func padPoint(angle, height float64) (x, y float64) {
	if !(height > 0 && height <= 1) {
		height = 1
	}
	d := padInner + (1-padInner)*(1-max(padLowest, height))/(1-padLowest)
	sin, cos := math.Sincos(angle * math.Pi / 180)
	return sin * d, -cos * d
}

// padLight is the light at a point on a pad of radius 1. In the middle, where no way
// is any nearer than another, the light keeps the angle it had. A light as high as a
// light goes has height 0, as a view file writes it.
func padLight(x, y, angle float64) (float64, float64) {
	d := math.Hypot(x, y)
	if d > .05 {
		angle = math.Round(math.Atan2(x, -y) * 180 / math.Pi)
	}
	t := max(0, min(1, (d-padInner)/(1-padInner)))
	height := math.Round((1-(1-padLowest)*t)*20) / 20
	if height >= 1 {
		height = 0
	}
	return normalAngle(angle), height
}

// heightText names how high a light is.
func heightText(height float64) string {
	switch {
	case !(height > 0) || height >= .85:
		return "High"
	case height >= .5:
		return fmt.Sprintf("Middling · %g", height)
	}
	return fmt.Sprintf("Low · %g", height)
}

// intensityText names a light's strength, with its number.
func intensityText(v float64) string {
	switch {
	case v <= 0:
		return "Off"
	case v < .75:
		return fmt.Sprintf("Soft · %.2g", v)
	case v <= 1.25:
		return fmt.Sprintf("Normal · %.2g", v)
	}
	return fmt.Sprintf("Strong · %.2g", v)
}

// angleText names where a light stands, with its angle.
func angleText(v float64) string {
	names := []struct {
		at   float64
		name string
	}{{-180, "Below"}, {-135, "Below left"}, {-90, "Left"}, {-45, "Above left"}, {0, "Above"}, {45, "Above right"}, {90, "Right"}, {135, "Below right"}, {180, "Below"}}
	near := names[0]
	for _, n := range names {
		if math.Abs(n.at-v) < math.Abs(near.at-v) {
			near = n
		}
	}
	return fmt.Sprintf("%s · %g°", near.name, v)
}

// lightInk is a light's colour, white when it has none.
func lightInk(l viewdoc.LightSettings) color.NRGBA {
	if c, ok := viewdoc.ParseColor(l.Color, fluidui.Theme{}); ok && l.Color != "" {
		c.A = 255
		return c
	}
	return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
}

// seeThrough is c with an alpha from 0 to 1.
func seeThrough(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Round(255 * max(0, min(1, a))))
	return c
}

// paintPad paints the pad, with what it lights in the middle lit by the light.
func paintPad(r *fluidui.Renderer, b fluidui.Rect, l viewdoc.LightSettings, focused bool) {
	t := r.Theme
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	radius := min(b.W, b.H)/2 - 12
	circle := func(d float64) fluidui.Rect {
		return fluidui.Rect{X: cx - radius*d, Y: cy - radius*d, W: 2 * radius * d, H: 2 * radius * d}
	}
	r.Fill(circle(1), radius, t.Muted)
	r.Border(circle(1), radius, 1, t.Border)
	guide := seeThrough(t.MutedForeground, .18)
	r.Border(circle(padInner), radius*padInner, 1, guide)
	r.Border(circle((1+padInner)/2), radius*(1+padInner)/2, 1, guide)
	r.Stroke([][2]float64{{cx - radius, cy}, {cx + radius, cy}}, 1, guide)
	r.Stroke([][2]float64{{cx, cy - radius}, {cx, cy + radius}}, 1, guide)

	ink := lightInk(l)
	strength := max(0, min(2, l.Intensity))
	height := l.Height
	if !(height > 0 && height <= 1) {
		height = 1
	}
	sin, cos := math.Sincos(l.Angle * math.Pi / 180)
	// What it lights: a tile casting a shadow away from the light, longer as the light
	// is lower, and brighter on the side facing it.
	tile := fluidui.Rect{X: cx - 18, Y: cy - 18, W: 36, H: 36}
	reach := 1 / max(padLowest, height)
	fall := fluidui.Rect{X: tile.X - sin*2.5*reach, Y: tile.Y + cos*2.5*reach, W: tile.W, H: tile.H}
	r.Shadow(fall, 8, 3+3*reach, color.NRGBA{A: uint8(70 + 50*min(1, strength))})
	lit := mixInk(t.Card, ink, .45*min(1, strength))
	shaded := mixInk(t.Card, color.NRGBA{A: 255}, .25*min(1, strength))
	if err := r.FillGradient(tile, 8, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: l.Angle + 180, Stops: []fluidui.ColorStop{{Offset: 0, Color: lit}, {Offset: 1, Color: shaded}}}); err != nil {
		r.Fill(tile, 8, t.Card)
	}
	r.Border(tile, 8, 1, t.Border)

	px, py := padPoint(l.Angle, l.Height)
	hx, hy := cx+px*radius, cy+py*radius
	r.Stroke([][2]float64{{cx + sin*20, cy - cos*20}, {hx, hy}}, 1.5, seeThrough(ink, .5))
	const knob = 10.
	handle := fluidui.Rect{X: hx - knob, Y: hy - knob, W: 2 * knob, H: 2 * knob}
	r.Shadow(handle, knob, 6+6*strength, seeThrough(ink, .35+.2*min(1, strength)))
	r.Fill(handle, knob, ink)
	r.Border(handle, knob, 2, t.Foreground)
	if focused {
		r.Border(handle.Inset(-4), knob+4, 2, t.Ring)
	}
}

// paintLightChip paints a light's button: a small pad with the light on it.
func paintLightChip(r *fluidui.Renderer, b fluidui.Rect, l viewdoc.LightSettings, focused bool) {
	t := r.Theme
	r.Fill(b, 8, t.Secondary)
	r.Border(b, 8, 1, t.Border)
	if focused {
		r.Border(b.Inset(-3), 11, 2, t.Ring)
	}
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	radius := min(b.W, b.H)/2 - 6
	r.Border(fluidui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, radius, 1, seeThrough(t.MutedForeground, .35))
	px, py := padPoint(l.Angle, l.Height)
	hx, hy := cx+px*radius, cy+py*radius
	ink := lightInk(l)
	r.Stroke([][2]float64{{cx, cy}, {hx, hy}}, 1.5, seeThrough(ink, .6))
	dot := 3 + 1.5*min(1, l.Intensity)
	r.Fill(fluidui.Rect{X: hx - dot, Y: hy - dot, W: 2 * dot, H: 2 * dot}, dot, ink)
}

// lightChip is light i's button, which opens the panel. light is the light it shows.
func (e *Editor) lightChip(src lightSource, id, parent string, i int, light func() viewdoc.LightSettings) *fluidui.Widget {
	cursor := fluidui.CursorPointer
	open := func() {
		from, _ := e.UI.Bounds(id)
		e.openLightPop(src, i, from)
	}
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CustomKind, CursorOverride: &cursor}
	w.Tooltip = fmt.Sprintf("Light %d", i+1)
	w.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { paintLightChip(r, b, light(), e.UI.Focused() == id) }
	w.OnPointer = func(ev fluidui.PointerEvent) bool {
		if ev.Phase == fluidui.PointerRelease && ev.Bounds.Contains(ev.X, ev.Y) {
			open()
		}
		return true
	}
	w.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key == fluidui.KeyEnter || key == fluidui.KeySpace {
			open()
			return true
		}
		return false
	}
	return w
}

// lightAdd is the button that adds a light and opens the panel on it.
func (e *Editor) lightAdd(src lightSource, id, parent string) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Text: "+", Variant: fluidui.Outline, Tooltip: "Add a light", OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Click {
			return
		}
		lights := slices.Clone(src.lights())
		if len(lights) >= fluidui.MaxLights {
			return
		}
		from, _ := e.UI.Bounds(id)
		lights = append(lights, newLight(lights))
		src.keep("Add light", lights)
		e.openLightPop(src, len(lights)-1, from)
	}}
}

// drawsLight reports whether the family's skin draws a theme's lights.
func (e *Editor) drawsLight(name string) bool {
	family, err := skins.Resolve(os.DirFS(filepath.Dir(e.Path)), ".", name)
	if err != nil {
		return false
	}
	skin, ok := family.Skin.(fluidui.LightingSkin)
	return ok && skin.DrawsLight()
}

// lightWidgets are the project's lights in the Inspector: their buttons in a row.
func (e *Editor) lightWidgets(parent string, theme viewdoc.ThemeSettings, width float64, y *float64) []*fluidui.Widget {
	var defs []*fluidui.Widget
	text := func(id, value string, height, size float64, weight int, tone fluidui.Tone) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: value, Size: size, Weight: weight, Tone: tone, Flex: absolute(0, *y, width, height)})
		*y += height + 3
	}
	text("settings:lights", "Lights", 18, 12, 600, fluidui.ToneNone)
	switch {
	case !e.drawsLight(theme.Family):
		text("settings:lights:note", "This look draws no light. Borealis does.", 16, 10, 400, fluidui.ToneMuted)
	case len(theme.Lights) == 0:
		text("settings:lights:note", "None: the look is flat. Add one to light it.", 16, 10, 400, fluidui.ToneMuted)
	}
	src := e.projectLights()
	lights := slices.Clone(theme.Lights)
	for i := range lights {
		chip := e.lightChip(src, fmt.Sprintf("settings:lights:chip:%d", i), parent, i, func() viewdoc.LightSettings { return lights[i] })
		chip.Flex = absolute(float64(i)*40, *y, 32, 32)
		defs = append(defs, chip)
	}
	if len(lights) < fluidui.MaxLights {
		add := e.lightAdd(src, "settings:lights:add", parent)
		add.Flex = absolute(float64(len(lights))*40, *y, 32, 32)
		defs = append(defs, add)
	}
	*y += 44
	e.syncLightPop("project")
	return defs
}

// The panel.
const (
	lightPopID = "editor:light"
	lightPopW  = 568.
	lightPopH  = 334.
	padSize    = 196.
)

// lightPop is the panel, open on one light.
type lightPop struct {
	src      lightSource
	index    int
	count    int       // how many lights there were when it opened
	document *Document // the project it opened on
	light    viewdoc.LightSettings
	before   viewdoc.LightSettings // as it was when a drag began
	dragging bool                  // the pad is being dragged
	sliding  bool                  // the strength is being dragged
	showing  bool                  // a preview is showing
	picker   *fluidui.ColorPicker
	ui       *fluidui.UI // the editor's own, or the light window's
	window   ToolWindow  // the light window it is in, if it is in one
}

// lightWindow is the window lights are changed in, where the host opens windows. It
// stays open from one light to the next.
type lightWindow struct {
	ui  *fluidui.UI
	win ToolWindow
}

func (p *lightPop) id(part string) string { return lightPopID + ":" + part }

func (p *lightPop) title() string { return fmt.Sprintf("Light %d", p.index+1) }

// openLightPop opens the panel on light index: in the light window where the host
// opens windows, and otherwise popped out beside from, in the main window.
func (e *Editor) openLightPop(src lightSource, index int, from fluidui.Rect) {
	lights := src.lights()
	if index < 0 || index >= len(lights) {
		return
	}
	p := &lightPop{src: src, index: index, count: len(lights), document: e.Document, light: lights[index]}
	if e.OpenWindow != nil && e.openLightWindow(p) {
		return
	}
	e.closeLightPop()
	if e.widgets[lightPopID] != nil {
		e.reportBuild(e.UI.Remove(lightPopID))
		delete(e.widgets, lightPopID)
	}
	p.ui = e.UI
	e.lightPop = p
	// In an overlay, such as Settings, the panel is one of its own: a modal one would
	// take a press on anything else as outside it.
	bounds := e.lightPopBounds(from)
	if host, ok := e.UI.Bounds(src.host); ok && src.host != "" {
		bounds.X, bounds.Y = bounds.X-host.X, bounds.Y-host.Y
	}
	popover := &fluidui.Widget{ID: lightPopID, Parent: src.host, Kind: fluidui.PopoverKind, Bounds: bounds, OnEvent: func(ev fluidui.Event) {
		if open, ok := ev.Value.(bool); ok && ev.Type == fluidui.OpenChange && !open && e.lightPop == p {
			e.closeLightPop()
		}
	}}
	for _, w := range append([]*fluidui.Widget{popover}, e.lightPopWidgets(p)...) {
		if err := e.add(w); err != nil {
			e.report(err)
			return
		}
	}
	e.syncLightPopText(p)
	e.reportBuild(e.UI.OpenOverlay(lightPopID))
	e.UI.FocusWidget(p.id("pad"))
}

// openLightWindow shows the panel in the light window, opening it if it is not open.
// It reports false when the window could not be opened.
func (e *Editor) openLightWindow(p *lightPop) bool {
	title := p.title() + " · " + p.src.what
	w := e.lightWindow
	if w == nil {
		ui := fluidui.NewUI()
		ui.SetSkin(e.UI.Skin())
		w = &lightWindow{ui: ui}
		win, err := e.OpenWindow(ToolWindowOptions{Name: "constructor-light", Title: title, Width: int(lightPopW), Height: int(lightPopH), UI: ui, Closed: func() {
			if e.lightWindow == w {
				e.lightWindow = nil
				e.dropLightPop()
			}
		}})
		if err != nil {
			e.report(err)
			return false
		}
		w.win = win
	} else {
		w.win.SetTitle(title)
		w.win.Focus()
	}
	if e.lightPop != nil && e.lightPop.window == nil {
		e.closeLightPop() // one popped out before the window opened
	}
	e.dropLightPop()
	e.lightWindow = w
	p.ui, p.window = w.ui, w.win
	e.lightPop = p
	// The window is the panel: what the popover places by bounds, the window's root
	// places by flex.
	root := &fluidui.Widget{ID: lightPopID, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: lightPopW, H: lightPopH}, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	widgets := e.lightPopWidgets(p)
	for _, child := range widgets {
		if child.Parent != lightPopID {
			continue
		}
		b := child.Bounds
		if child.Flex == nil {
			child.Flex = absolute(b.X, b.Y, b.W, b.H)
		} else {
			child.Flex.Position, child.Flex.Left, child.Flex.Top = fluidui.Absolute, fluidui.Px(b.X), fluidui.Px(b.Y)
		}
	}
	for _, child := range append([]*fluidui.Widget{root}, widgets...) {
		if err := w.ui.Add(child); err != nil {
			e.report(err)
			return true
		}
	}
	e.syncLightPopText(p)
	w.ui.FocusWidget(p.id("pad"))
	return true
}

// lightPopWidgets are the panel's contents, placed inside it by their bounds.
func (e *Editor) lightPopWidgets(p *lightPop) []*fluidui.Widget {
	widgets := []*fluidui.Widget{
		{ID: p.id("title"), Parent: lightPopID, Kind: fluidui.TextKind, Text: p.title(), Size: 13, Weight: 600, Bounds: fluidui.Rect{X: 16, Y: 12, W: 300, H: 20}},
		{ID: p.id("what"), Parent: lightPopID, Kind: fluidui.TextKind, Text: p.src.what, Size: 11, Tone: fluidui.ToneMuted, Bounds: fluidui.Rect{X: 16, Y: 32, W: 300, H: 16}},
		{ID: p.id("remove"), Parent: lightPopID, Kind: fluidui.ButtonKind, Text: "Remove", Variant: fluidui.Ghost, Bounds: fluidui.Rect{X: lightPopW - 16 - 90, Y: 10, W: 90, H: 28}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.removeLight(p)
			}
		}},
	}
	// The pad.
	cursor := fluidui.CursorCrosshair
	padID := p.id("pad")
	pad := &fluidui.Widget{ID: padID, Parent: lightPopID, Kind: fluidui.CustomKind, CursorOverride: &cursor,
		Bounds: fluidui.Rect{X: 16 + (256-padSize)/2, Y: 54, W: padSize, H: padSize},
		Paint:  func(r *fluidui.Renderer, b fluidui.Rect) { paintPad(r, b, p.light, p.ui.Focused() == padID) },
		OnPointer: func(ev fluidui.PointerEvent) bool {
			switch ev.Phase {
			case fluidui.PointerPress:
				p.before, p.dragging = p.light, true
			case fluidui.PointerCancel:
				if p.dragging {
					p.dragging, p.light = false, p.before
					e.stopLightPreview(p)
					e.syncLightPopText(p)
				}
				return true
			case fluidui.PointerMove, fluidui.PointerRelease:
				if !p.dragging {
					return true
				}
			}
			radius := min(ev.Bounds.W, ev.Bounds.H)/2 - 12
			x := (ev.X - (ev.Bounds.X + ev.Bounds.W/2)) / radius
			y := (ev.Y - (ev.Bounds.Y + ev.Bounds.H/2)) / radius
			p.light.Angle, p.light.Height = padLight(x, y, p.light.Angle)
			if ev.Modifiers.Shift {
				p.light.Angle = normalAngle(math.Round(p.light.Angle/15) * 15)
			}
			if ev.Phase == fluidui.PointerRelease {
				p.dragging = false
				if p.light != p.before {
					e.keepLight(p, fmt.Sprintf("Move light %d", p.index+1))
				}
			} else {
				e.previewLight(p)
			}
			e.syncLightPopText(p)
			return true
		},
		OnKey: func(key fluidui.Key, mods fluidui.Modifiers) bool {
			step := 5.
			if mods.Shift {
				step = 15
			}
			height := p.light.Height
			if !(height > 0) {
				height = 1
			}
			switch key {
			case fluidui.KeyLeft:
				p.light.Angle = normalAngle(p.light.Angle - step)
			case fluidui.KeyRight:
				p.light.Angle = normalAngle(p.light.Angle + step)
			case fluidui.KeyUp, fluidui.KeyDown:
				if key == fluidui.KeyUp {
					height += .05
				} else {
					height -= .05
				}
				height = math.Round(max(padLowest, min(1, height))*20) / 20
				if height >= 1 {
					height = 0
				}
				p.light.Height = height
			default:
				return false
			}
			e.keepLight(p, fmt.Sprintf("Move light %d", p.index+1))
			e.syncLightPopText(p)
			return true
		}}
	widgets = append(widgets, pad,
		&fluidui.Widget{ID: p.id("where"), Parent: lightPopID, Kind: fluidui.TextKind, Size: 11, Tone: fluidui.ToneMuted, TextAlign: fluidui.TextAlignCenter, Bounds: fluidui.Rect{X: 16, Y: 254, W: 256, H: 18}},
		&fluidui.Widget{ID: p.id("strength:label"), Parent: lightPopID, Kind: fluidui.TextKind, Text: "Strength", Size: 11, Weight: 500, Bounds: fluidui.Rect{X: 16, Y: 280, W: 120, H: 18}},
		&fluidui.Widget{ID: p.id("strength:value"), Parent: lightPopID, Kind: fluidui.TextKind, Size: 11, Weight: 500, Tone: fluidui.ToneMuted, TextAlign: fluidui.TextAlignEnd, Bounds: fluidui.Rect{X: 136, Y: 280, W: 136, H: 18}},
		&fluidui.Widget{ID: p.id("strength"), Parent: lightPopID, Kind: fluidui.SliderKind, Value: p.light.Intensity, Min: .05, Max: 2, Step: .05, Tooltip: "Strength", Bounds: fluidui.Rect{X: 16, Y: 300, W: 256, H: 24}, OnEvent: func(ev fluidui.Event) {
			switch ev.Type {
			case fluidui.Change:
				v, ok := ev.Value.(float64)
				if !ok {
					return
				}
				if !p.sliding {
					p.before, p.sliding = p.light, true
				}
				p.light.Intensity = math.Round(v*20) / 20
				e.previewLight(p)
				e.syncLightPopText(p)
			case fluidui.Commit, fluidui.Blur:
				if p.sliding {
					p.sliding = false
					if p.light != p.before {
						e.keepLight(p, fmt.Sprintf("Set light %d", p.index+1))
					}
				}
			}
		}},
	)
	// The colour: a few to start from, and any.
	for n, preset := range []struct{ label, color string }{{"White", ""}, {"Warm", "#ffdcb4"}, {"Cool", "#bed7ff"}} {
		widgets = append(widgets, &fluidui.Widget{ID: p.id("color:" + preset.label), Parent: lightPopID, Kind: fluidui.ButtonKind, Text: preset.label, Variant: fluidui.Outline, Bounds: fluidui.Rect{X: 300 + float64(n)*82, Y: 54, W: 76, H: 28}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				p.light.Color = preset.color
				p.picker.SetColor(lightInk(p.light))
				e.keepLight(p, fmt.Sprintf("Colour light %d", p.index+1))
			}
		}})
	}
	toHex := func(c color.NRGBA) string {
		if c.R == 255 && c.G == 255 && c.B == 255 {
			return "" // white is a light's own colour
		}
		return fluidui.FormatHexColor(c, false)
	}
	p.picker = fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: lightInk(p.light),
		OnChange: func(c color.NRGBA) {
			p.light.Color = toHex(c)
			e.previewLight(p)
			e.syncLightPopText(p)
		},
		OnCommit: func(c color.NRGBA) {
			p.light.Color = toHex(c)
			e.keepLight(p, fmt.Sprintf("Colour light %d", p.index+1))
		}})
	picker := p.picker.Widgets(p.ui, p.id("color"), lightPopID)
	picker[0].Bounds = fluidui.Rect{X: 288, Y: 84, W: 260, H: 242}
	return append(widgets, picker...)
}

// lightPopBounds hangs the panel under what opened it, inside the window: to the left
// of it when it is in the window's right half, and above it when below would not fit.
func (e *Editor) lightPopBounds(from fluidui.Rect) fluidui.Rect {
	viewport := e.UI.Viewport
	x := from.X
	if from.X+from.W/2 > viewport.X+viewport.W/2 {
		x = from.X + from.W - lightPopW
	}
	y := from.Y + from.H + 6
	if y+lightPopH > viewport.Y+viewport.H-8 {
		y = from.Y - lightPopH - 6
	}
	x = max(viewport.X+8, min(x, viewport.X+viewport.W-lightPopW-8))
	y = max(viewport.Y+8, min(y, viewport.Y+viewport.H-lightPopH-8))
	return fluidui.Rect{X: x, Y: y, W: lightPopW, H: lightPopH}
}

// lightsWith are the lights as they are with the panel's light as it shows it.
func (p *lightPop) lightsWith() []viewdoc.LightSettings {
	lights := slices.Clone(p.src.lights())
	if p.index < len(lights) {
		lights[p.index] = p.light
	}
	return lights
}

func (e *Editor) previewLight(p *lightPop) {
	p.src.preview(p.lightsWith())
	p.showing = true
	e.wakeFor(p)
}

func (e *Editor) stopLightPreview(p *lightPop) {
	if p.showing {
		p.showing = false
		p.src.stop()
		e.wakeFor(p)
	}
}

func (e *Editor) keepLight(p *lightPop, undo string) {
	p.showing = false
	p.src.keep(undo, p.lightsWith())
	e.wakeFor(p)
}

// wakeFor has the main window show what the light window changed.
func (e *Editor) wakeFor(p *lightPop) {
	if p.window != nil && e.Wake != nil {
		e.Wake()
	}
}

func (e *Editor) removeLight(p *lightPop) {
	lights := slices.Clone(p.src.lights())
	if p.index >= len(lights) {
		return
	}
	e.closeLightPop()
	p.src.keep(fmt.Sprintf("Remove light %d", p.index+1), slices.Delete(lights, p.index, p.index+1))
	e.wakeFor(p)
}

// closeLightPop closes the panel, taking away a light it was showing and not keeping,
// and the light window it was in.
func (e *Editor) closeLightPop() {
	p := e.lightPop
	if p == nil {
		return
	}
	e.dropLightPop()
	if p.window != nil {
		if e.lightWindow != nil && e.lightWindow.win == p.window {
			e.lightWindow = nil
		}
		p.window.Close()
		return
	}
	if w := e.widgets[lightPopID]; w != nil && w.Open {
		e.reportBuild(e.UI.CloseOverlay(lightPopID))
	}
}

// dropLightPop lets the panel go, taking away a light it was showing, and leaves the
// light window it was in open, empty, for the next.
func (e *Editor) dropLightPop() {
	p := e.lightPop
	if p == nil {
		return
	}
	e.lightPop = nil
	e.stopLightPreview(p)
	if p.window != nil {
		if _, ok := p.ui.Lookup(lightPopID); ok {
			e.reportBuild(p.ui.Remove(lightPopID))
		}
	}
}

// syncLightPop follows the lights after they changed, from the panel or anywhere
// else, such as an undo. A panel whose light may now be another one closes.
func (e *Editor) syncLightPop(key string) {
	p := e.lightPop
	if p == nil || p.src.key != key {
		return
	}
	lights := p.src.lights()
	if len(lights) != p.count || p.index >= len(lights) || key == "project" && p.document != e.Document {
		e.closeLightPop()
		return
	}
	if p.dragging || p.sliding || p.showing {
		return
	}
	if lights[p.index] != p.light {
		p.light = lights[p.index]
		p.picker.SetColor(lightInk(p.light))
		if slider, ok := p.ui.Lookup(p.id("strength")); ok {
			slider.Value = p.light.Intensity
		}
		e.syncLightPopText(p)
	}
}

func (e *Editor) syncLightPopText(p *lightPop) {
	if w, ok := p.ui.Lookup(p.id("where")); ok {
		w.Text = angleText(p.light.Angle) + " · " + heightText(p.light.Height)
	}
	if w, ok := p.ui.Lookup(p.id("strength:value")); ok {
		w.Text = intensityText(p.light.Intensity)
	}
	if p.window != nil {
		p.window.Invalidate()
	}
}
