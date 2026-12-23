package fluidui

import "image/color"

// FramePlatform is the operating system a WindowFrame shows.
type FramePlatform string

const (
	FrameNone    FramePlatform = ""
	FrameMacOS   FramePlatform = "macos"
	FrameWindows FramePlatform = "windows"
	FrameLinux   FramePlatform = "linux"
	FrameIOS     FramePlatform = "ios"
	FrameAndroid FramePlatform = "android"
)

// WindowFrame is the outside of a window or a device, for showing a design as it will be
// seen: a design tool's picture of the chrome, drawn with plain shapes. It belongs around
// a page rather than in one, and it is the same in every skin, because what it shows is
// the operating system's look and not the application's.
type WindowFrame struct {
	Platform FramePlatform
	Title    string
	// Frameless leaves a desktop window with only its edge. A device has no such state.
	Frameless bool
	// NoMinimise and NoMaximise grey those controls out.
	NoMinimise, NoMaximise bool
	Dark                   bool
	// Screen fills a device's screen around the page, so that the status bar and the page
	// read as one. Zero takes it from Dark.
	Screen color.Color
}

// The design's pixels each frame adds.
const (
	frameMacBar      = 28.
	frameMacRadius   = 10.
	frameWinBar      = 32.
	frameWinRadius   = 8.
	frameWinButton   = 46.
	frameLinuxBar    = 46.
	frameLinuxRadius = 12.
	frameIOSBezel    = 10.
	frameIOSStatus   = 47. // an iPhone 14's safe area, which a GPU window is kept inside
	frameIOSHome     = 34.
	frameIOSRadius   = 54.
	frameDroidBezel  = 8.
	frameDroidStatus = 32.
	frameDroidNav    = 24.
	frameDroidRadius = 34.
)

func (f WindowFrame) device() bool { return f.Platform == FrameIOS || f.Platform == FrameAndroid }

// edges is what the frame adds on each side of the page.
func (f WindowFrame) edges() (top, side, bottom float64) {
	switch f.Platform {
	case FrameIOS:
		return frameIOSBezel + frameIOSStatus, frameIOSBezel, frameIOSBezel + frameIOSHome
	case FrameAndroid:
		return frameDroidBezel + frameDroidStatus, frameDroidBezel, frameDroidBezel + frameDroidNav
	}
	if f.Frameless {
		return 0, 0, 0
	}
	switch f.Platform {
	case FrameMacOS:
		return frameMacBar, 0, 0
	case FrameWindows:
		return frameWinBar, 0, 0
	case FrameLinux:
		return frameLinuxBar, 0, 0
	}
	return 0, 0, 0
}

// Around is the whole frame for a page at the given scale.
func (f WindowFrame) Around(page Rect, scale float64) Rect {
	top, side, bottom := f.edges()
	return Rect{X: page.X - side*scale, Y: page.Y - top*scale, W: page.W + 2*side*scale, H: page.H + (top+bottom)*scale}
}

// Outline is a desktop window's edge as a surface, in the design's pixels, for a page
// shown at scale: its corners and a line one screen pixel wide. Give it to an element
// around the frame's whole box with ClipContent, and what is in the window has the
// window's corners. A device's page stops short of its corners, so it has none.
func (f WindowFrame) Outline(scale float64) SurfaceStyle {
	radius := 0.
	switch f.Platform {
	case FrameMacOS:
		radius = frameMacRadius
	case FrameWindows:
		radius = frameWinRadius
	case FrameLinux:
		radius = frameLinuxRadius
	default:
		return SurfaceStyle{}
	}
	return SurfaceStyle{Radius: radius, Border: Solid(frameEdge(f)), BorderWidth: 1 / scale}
}

// ScreenInsets is how much of a device's screen its status and home areas take, which the
// page does not get. A desktop window has none.
func (f WindowFrame) ScreenInsets() (top, bottom float64) {
	switch f.Platform {
	case FrameIOS:
		return frameIOSStatus, frameIOSHome
	case FrameAndroid:
		return frameDroidStatus, frameDroidNav
	}
	return 0, 0
}

// WindowFrame draws f around page at the scale the page is shown at, so paint it under the
// page. It takes no input.
func (r *Renderer) WindowFrame(page Rect, scale float64, f WindowFrame) {
	if f.Platform == FrameNone || !validRenderBounds(page) || !finite(scale) || scale <= 0 {
		return
	}
	switch f.Platform {
	case FrameMacOS:
		r.frameMac(page, scale, f)
	case FrameWindows:
		r.frameWindows(page, scale, f)
	case FrameLinux:
		r.frameLinux(page, scale, f)
	case FrameIOS:
		r.frameIOS(page, scale, f)
	case FrameAndroid:
		r.frameAndroid(page, scale, f)
	}
}

func frameInk(f WindowFrame) color.NRGBA {
	if f.Dark {
		return color.NRGBA{235, 235, 238, 255}
	}
	return color.NRGBA{32, 32, 36, 255}
}

func frameFaded(ink color.NRGBA) color.NRGBA {
	ink.A = 80
	return ink
}

func frameEdge(f WindowFrame) color.NRGBA {
	if f.Dark {
		return color.NRGBA{255, 255, 255, 34}
	}
	return color.NRGBA{0, 0, 0, 44}
}

// frameWindow is what the desktop frames have in common: a shadow, a body with its bar's
// colour, and an edge.
func (r *Renderer) frameWindow(page Rect, scale, radius float64, f WindowFrame, bar color.Color) Rect {
	outer := f.Around(page, scale)
	r.Shadow(outer, radius*scale, 18*scale, color.NRGBA{0, 0, 0, 70})
	r.Fill(outer, radius*scale, bar)
	r.Border(outer, radius*scale, 1, frameEdge(f))
	return outer
}

// frameTitle writes the title in a bar, cut off where the bar's controls start.
func (r *Renderer) frameTitle(bar Rect, text string, size float64, weight int, ink color.Color, center bool) {
	if text == "" || size < 4 || bar.W <= 0 {
		return
	}
	r.Clip(bar, 0, func() { r.Text(bar, text, size, weight, ink, center) })
}

func (r *Renderer) frameMac(page Rect, scale float64, f WindowFrame) {
	bar := color.NRGBA{236, 236, 238, 255}
	if f.Dark {
		bar = color.NRGBA{54, 54, 58, 255}
	}
	outer := r.frameWindow(page, scale, frameMacRadius, f, bar)
	if f.Frameless {
		return
	}
	height := frameMacBar * scale
	lights := []color.NRGBA{{244, 96, 88, 255}, {248, 190, 62, 255}, {60, 198, 84, 255}}
	if f.NoMinimise {
		lights[1] = frameFaded(frameInk(f))
	}
	if f.NoMaximise {
		lights[2] = frameFaded(frameInk(f))
	}
	size := 12 * scale
	for i, light := range lights {
		x := outer.X + (8+20*float64(i))*scale
		r.Fill(Rect{X: x, Y: outer.Y + (height-size)/2, W: size, H: size}, size/2, light)
	}
	inset := 76 * scale
	r.frameTitle(Rect{X: outer.X + inset, Y: outer.Y, W: outer.W - 2*inset, H: height}, f.Title, 13*scale, 600, frameInk(f), true)
}

func (r *Renderer) frameWindows(page Rect, scale float64, f WindowFrame) {
	bar := color.NRGBA{243, 243, 243, 255}
	if f.Dark {
		bar = color.NRGBA{32, 32, 34, 255}
	}
	outer := r.frameWindow(page, scale, frameWinRadius, f, bar)
	if f.Frameless {
		return
	}
	height, button, ink := frameWinBar*scale, frameWinButton*scale, frameInk(f)
	r.frameTitle(Rect{X: outer.X + 14*scale, Y: outer.Y, W: outer.W - 3*button - 22*scale, H: height}, f.Title, 12*scale, 400, ink, false)
	stroke := max(1, scale)
	glyph := 5 * scale
	center := func(i int) (float64, float64) {
		return outer.X + outer.W - button*(float64(i)+.5), outer.Y + height/2
	}
	minimise, maximise := ink, ink
	if f.NoMinimise {
		minimise = frameFaded(ink)
	}
	if f.NoMaximise {
		maximise = frameFaded(ink)
	}
	x, y := center(2)
	r.Stroke([][2]float64{{x - glyph, y}, {x + glyph, y}}, stroke, minimise)
	x, y = center(1)
	r.Border(Rect{X: x - glyph, Y: y - glyph, W: 2 * glyph, H: 2 * glyph}, scale, stroke, maximise)
	x, y = center(0)
	r.Stroke([][2]float64{{x - glyph, y - glyph}, {x + glyph, y + glyph}}, stroke, ink)
	r.Stroke([][2]float64{{x - glyph, y + glyph}, {x + glyph, y - glyph}}, stroke, ink)
}

func (r *Renderer) frameLinux(page Rect, scale float64, f WindowFrame) {
	bar := color.NRGBA{235, 235, 237, 255}
	button := color.NRGBA{0, 0, 0, 22}
	if f.Dark {
		bar, button = color.NRGBA{46, 46, 50, 255}, color.NRGBA{255, 255, 255, 26}
	}
	outer := r.frameWindow(page, scale, frameLinuxRadius, f, bar)
	if f.Frameless {
		return
	}
	height, ink := frameLinuxBar*scale, frameInk(f)
	size := 24 * scale
	x, y := outer.X+outer.W-size-11*scale, outer.Y+(height-size)/2
	inset := 2 * (size + 22*scale)
	r.frameTitle(Rect{X: outer.X + inset, Y: outer.Y, W: outer.W - 2*inset, H: height}, f.Title, 14*scale, 700, ink, true)
	r.Fill(Rect{X: x, Y: y, W: size, H: size}, size/2, button)
	glyph, stroke := 4*scale, max(1, 1.4*scale)
	cx, cy := x+size/2, y+size/2
	r.Stroke([][2]float64{{cx - glyph, cy - glyph}, {cx + glyph, cy + glyph}}, stroke, ink)
	r.Stroke([][2]float64{{cx - glyph, cy + glyph}, {cx + glyph, cy - glyph}}, stroke, ink)
}

// frameScreen draws a device's body and its screen, and returns the screen.
func (r *Renderer) frameScreen(page Rect, scale, radius, bezel float64, f WindowFrame) Rect {
	outer := f.Around(page, scale)
	r.Shadow(outer, radius*scale, 24*scale, color.NRGBA{0, 0, 0, 90})
	r.Fill(outer, radius*scale, color.NRGBA{20, 20, 22, 255})
	r.Border(outer, radius*scale, 1, color.NRGBA{255, 255, 255, 40})
	screen := Rect{X: outer.X + bezel*scale, Y: outer.Y + bezel*scale, W: outer.W - 2*bezel*scale, H: outer.H - 2*bezel*scale}
	var fill color.Color = f.Screen
	if fill == nil {
		fill = color.NRGBA{250, 250, 252, 255}
		if f.Dark {
			fill = color.NRGBA{12, 12, 14, 255}
		}
	}
	r.Fill(screen, (radius-bezel)*scale, fill)
	return screen
}

// frameStatus is the small print at the top of a device's screen: a clock on one side and
// signal and battery on the other.
func (r *Renderer) frameStatus(screen Rect, scale, height float64, inset float64, f WindowFrame) {
	ink := frameInk(f)
	y := screen.Y + height/2
	r.frameTitle(Rect{X: screen.X + inset, Y: screen.Y, W: 70 * scale, H: height}, "12:00", 13*scale, 600, ink, false)
	right := screen.X + screen.W - inset
	battery := Rect{X: right - 24*scale, Y: y - 5.5*scale, W: 24 * scale, H: 11 * scale}
	r.Border(battery, 3*scale, max(1, scale), frameFaded(ink))
	r.Fill(Rect{X: battery.X + 2*scale, Y: battery.Y + 2*scale, W: 16 * scale, H: 7 * scale}, 1.5*scale, ink)
	for i := range 4 {
		bar := (4 + 2.3*float64(i)) * scale
		x := battery.X - (24-4.5*float64(i))*scale
		r.Fill(Rect{X: x, Y: y + 5.5*scale - bar, W: 3 * scale, H: bar}, scale, ink)
	}
}

func (r *Renderer) frameIOS(page Rect, scale float64, f WindowFrame) {
	outer := f.Around(page, scale)
	for _, side := range []Rect{
		{X: outer.X - 3*scale, Y: outer.Y + 150*scale, W: 4 * scale, H: 56 * scale},
		{X: outer.X - 3*scale, Y: outer.Y + 218*scale, W: 4 * scale, H: 56 * scale},
		{X: outer.X + outer.W - scale, Y: outer.Y + 180*scale, W: 4 * scale, H: 86 * scale},
	} {
		r.Fill(side, 2*scale, color.NRGBA{44, 44, 48, 255})
	}
	screen := r.frameScreen(page, scale, frameIOSRadius, frameIOSBezel, f)
	r.frameStatus(screen, scale, frameIOSStatus, 28*scale, f)
	cutout := Rect{X: screen.X + screen.W/2 - 54*scale, Y: screen.Y + 10*scale, W: 108 * scale, H: 30 * scale}
	r.Fill(cutout, 15*scale, color.NRGBA{0, 0, 0, 255})
	r.Fill(Rect{X: screen.X + screen.W/2 - 66*scale, Y: screen.Y + screen.H - 16*scale, W: 132 * scale, H: 5 * scale}, 2.5*scale, frameInk(f))
}

func (r *Renderer) frameAndroid(page Rect, scale float64, f WindowFrame) {
	outer := f.Around(page, scale)
	r.Fill(Rect{X: outer.X + outer.W - scale, Y: outer.Y + 170*scale, W: 4 * scale, H: 110 * scale}, 2*scale, color.NRGBA{44, 44, 48, 255})
	screen := r.frameScreen(page, scale, frameDroidRadius, frameDroidBezel, f)
	r.frameStatus(screen, scale, frameDroidStatus, 22*scale, f)
	lens := 12 * scale
	r.Fill(Rect{X: screen.X + screen.W/2 - lens/2, Y: screen.Y + (frameDroidStatus*scale-lens)/2, W: lens, H: lens}, lens/2, color.NRGBA{0, 0, 0, 255})
	r.Fill(Rect{X: screen.X + screen.W/2 - 54*scale, Y: screen.Y + screen.H - 14*scale, W: 108 * scale, H: 4 * scale}, 2*scale, frameInk(f))
}
