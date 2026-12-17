package constructor

import (
	"fmt"
	"image/color"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The logo plays once as Constructor opens, and is then a still picture that asks for no
// frames. Its shapes come from assets.WailsLogoAnimatedSVG, and the timeline here is that
// file's stylesheet: the same delays, durations and curves. Fills and glows are rasterised
// once and only composited after that, so the animation costs a few bitmaps and strokes
// a frame.
const (
	logoWidth, logoHeight = 1291., 314. // the SVG's viewBox
	logoMargin            = 60.         // room around it for the glow
	logoScanStart         = 1.55
	logoScanTime          = 1.1
	logoScanTravel        = 1450.
	logoScanSoft          = 90. // the last 3% of the reveal's 3000 wide gradient
	logoBeamWide          = 150.
	logoBeamX             = -140.
	logoSettleTime        = 1.4
	logoBloomDelay        = 1.8
	logoBloomTime         = 1.5
	logoLetterBloomTime   = 1.3
	logoTraceTime         = 1.05
	logoDone              = 3.52 // when the last letter's glow has gone
	logoLongestStep       = .1   // seconds, the most it moves on in one go
)

var (
	logoTrace   = cubicBezier(.45, 0, .2, 1)
	logoScan    = cubicBezier(.6, 0, .25, 1)
	logoSettle  = cubicBezier(.16, 1, .3, 1)
	logoEaseOut = cubicBezier(0, 0, .58, 1)
)

var logoDelays = []float64{.05, .13, .21, .29, .37, .45, .53, .45, .55, .65, .75, .85}
var logoLetterGlows = []float64{2.03, 2.08, 2.12, 2.17, 2.22}

const logoRed = 7 // the first shapes are the mark, and the rest are letters

var logoPathPattern = regexp.MustCompile(`class="trail t(\d+)" d="([^"]*)"(?: transform="matrix\(([^)]*)\)")? pathLength="1" stroke="[^"]*" stroke-width="([\d.]+)"`)

type logoShape struct {
	path     fluidui.VectorPath
	matrix   fluidui.VectorMatrix
	stroke   float64 // the trail's width, in the viewBox's units
	headWide float64 // the comet's
}

// logoGradient and logoGradientWide are the mark's two fills.
func logoFill(index int) *fluidui.VectorGradient {
	stops := []fluidui.VectorStop{{Offset: 0, Color: color.NRGBA{0xe3, 0x32, 0x32, 255}}, {Offset: 1, Color: color.NRGBA{0x6b, 0x00, 0x0d, 255}}}
	if index == 3 {
		return &fluidui.VectorGradient{X1: 1.35, Y1: .447, X2: .548, Y2: -.15, Stops: stops}
	}
	return &fluidui.VectorGradient{X1: 0, X2: 1, Stops: stops}
}

func parseLogo() ([]logoShape, error) {
	return parseLogoShapes(assets.WailsLogoAnimatedSVG, len(logoDelays))
}

// parseLogoShapes reads a logo's shapes, which there have to be count of.
func parseLogoShapes(svg string, count int) ([]logoShape, error) {
	found := logoPathPattern.FindAllStringSubmatch(svg, -1)
	if len(found) != count {
		return nil, fmt.Errorf("logo: %d shapes, not %d", len(found), count)
	}
	shapes := make([]logoShape, len(found))
	for _, match := range found {
		index, err := strconv.Atoi(match[1])
		if err != nil || index >= len(shapes) {
			return nil, fmt.Errorf("logo: shape %q", match[1])
		}
		path, err := fluidui.ParseVectorPath(match[2])
		if err != nil {
			return nil, err
		}
		matrix := fluidui.VectorMatrix{1, 0, 0, 1, 0, 0}
		scale := 1.
		if match[3] != "" {
			for i, field := range strings.Fields(match[3]) {
				if matrix[i], err = strconv.ParseFloat(field, 64); err != nil {
					return nil, err
				}
			}
			scale = math.Hypot(matrix[0], matrix[1])
		}
		wide, err := strconv.ParseFloat(match[4], 64)
		if err != nil {
			return nil, err
		}
		// The comets are the trails' width in proportion: 5 to 1.6 at the viewBox's scale.
		shapes[index] = logoShape{path: path.Transform(matrix), matrix: matrix, stroke: wide * scale, headWide: wide * scale * 5 / 1.6}
	}
	return shapes, nil
}

// logoArt is what is rasterised once, for one size and appearance.
type logoArt struct {
	width, height int
	dark          bool
	ink           color.NRGBA
	shapes        []logoShape
	logo          *fluidui.Bitmap   // the finished logo
	beam          *fluidui.Bitmap   // its shape in the beam's bright colour
	edge          *fluidui.Bitmap   // its shape in the beam's warm colour
	markGlow      *fluidui.Bitmap   // the mark, blurred
	letterGlow    []*fluidui.Bitmap // each letter, blurred
}

func logoView() fluidui.Rect {
	return fluidui.Rect{X: -logoMargin, Y: -logoMargin, W: logoWidth + 2*logoMargin, H: logoHeight + 2*logoMargin}
}

func buildLogo(width, height int, dark bool, ink color.NRGBA) (*logoArt, error) {
	shapes, err := parseLogo()
	if err != nil {
		return nil, err
	}
	art := &logoArt{width: width, height: height, dark: dark, ink: ink, shapes: shapes}
	view := logoView()
	layers := make([]fluidui.VectorLayer, len(shapes))
	for i, shape := range shapes {
		layers[i] = fluidui.VectorLayer{Path: shape.path, Color: ink}
		if i < logoRed && i != 5 { // the fifth is the mark's highlight, which is the ink
			gradient := logoFill(i).Transform(shape.matrix)
			layers[i].Gradient = &gradient
		}
	}
	if art.logo, err = fluidui.RasterizeVector(width, height, view, 0, layers...); err != nil {
		return nil, err
	}
	solid := func(ink color.NRGBA, blur float64, from, to int) (*fluidui.Bitmap, error) {
		flat := make([]fluidui.VectorLayer, 0, to-from)
		for _, shape := range shapes[from:to] {
			flat = append(flat, fluidui.VectorLayer{Path: shape.path, Color: ink})
		}
		return fluidui.RasterizeVector(width, height, view, blur, flat...)
	}
	bright := color.NRGBA{255, 255, 255, 255}
	warm := color.NRGBA{0xff, 0x8f, 0x80, 255}
	glow := bright
	if !dark {
		// White vanishes on a light bar, so what is white there burns red here.
		bright, warm, glow = color.NRGBA{0xe3, 0x32, 0x32, 255}, color.NRGBA{0xff, 0x6b, 0x5b, 255}, color.NRGBA{0xff, 0x4b, 0x4b, 255}
	}
	if art.beam, err = solid(bright, 0, 0, len(shapes)); err != nil {
		return nil, err
	}
	if art.edge, err = solid(warm, 0, 0, len(shapes)); err != nil {
		return nil, err
	}
	blurred := make([]fluidui.VectorLayer, 0, logoRed)
	for i, shape := range shapes[:logoRed] {
		layer := fluidui.VectorLayer{Path: shape.path, Color: glow}
		if i != 5 {
			gradient := logoFill(i).Transform(shape.matrix)
			layer.Gradient = &gradient
		}
		blurred = append(blurred, layer)
	}
	if art.markGlow, err = fluidui.RasterizeVector(width, height, view, 18, blurred...); err != nil {
		return nil, err
	}
	for i := logoRed; i < len(shapes); i++ {
		letter, err := solid(glow, 18, i, i+1)
		if err != nil {
			return nil, err
		}
		art.letterGlow = append(art.letterGlow, letter)
	}
	return art, nil
}

// logoStage is the logo's state at a moment. It is worked out from the time alone, so
// that a slow frame or a busy moment skips ahead and nothing stalls.
func logoEased(curve func(float64) float64, t, delay, duration float64) float64 {
	return curve(clampUnit((t - delay) / duration))
}

func clampUnit(v float64) float64 { return min(1, max(0, v)) }

// logoComet is a comet's opacity: in over the first 8%, out over the last 15%, on its
// curve between those keyframes as CSS does.
func logoComet(local float64) float64 {
	switch {
	case local <= 0 || local >= 1:
		return 0
	case local < .08:
		return logoTrace(local / .08)
	case local < .85:
		return 1
	}
	return 1 - logoTrace((local-.85)/.15)
}

// logoBloom is a glow's opacity, up to .8 at 30% and back to nothing.
func logoBloom(t, delay, duration float64) float64 {
	local := (t - delay) / duration
	switch {
	case local <= 0 || local >= 1:
		return 0
	case local < .3:
		return .8 * logoEaseOut(local/.3)
	}
	return .8 * (1 - logoEaseOut((local-.3)/.7))
}

// logoPlaying reports whether the logo is still moving.
func (e *Editor) logoPlaying() bool {
	if e.logoHeld >= 0 || e.logoFinished || e.widgets[navLogo].Hidden || e.UI.ReducedMotion {
		return false
	}
	if e.logoLast.IsZero() {
		return true // it has not had its first frame yet
	}
	if e.stepLogo(); e.logoClock >= logoDone {
		e.logoFinished = true
		return false
	}
	return true
}

// PlayLogo plays the logo from its next frame. It is still until a host asks.
func (e *Editor) PlayLogo() { e.logoFinished, e.logoClock, e.logoLast = false, 0, time.Time{} }

// HoldLogo stops the logo at a moment of its animation, to compare it with the file.
func (e *Editor) HoldLogo(seconds float64) { e.logoHeld = seconds }

func (e *Editor) logoTime() float64 {
	if e.logoHeld >= 0 {
		return e.logoHeld
	}
	if e.logoFinished || e.UI.ReducedMotion {
		return logoDone
	}
	e.stepLogo()
	return e.logoClock
}

// stepLogo moves the logo on by the time since it last moved, but never by more than
// logoLongestStep. The window is not on the screen for some way after its first frame,
// and a clock that kept running through that would start the logo part way through.
func (e *Editor) stepLogo() {
	now := time.Now()
	if !e.logoLast.IsZero() {
		e.logoClock += min(now.Sub(e.logoLast).Seconds(), logoLongestStep)
	}
	e.logoLast = now
}

func (e *Editor) paintLogo(r *fluidui.Renderer, b fluidui.Rect) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	view := logoView()
	k := b.W / logoWidth
	density := r.Scale() * k
	width, height := int(math.Ceil(view.W*density)), int(math.Ceil(view.H*density))
	theme := e.Theme
	if art := e.logoArt; art == nil || art.width != width || art.height != height || art.dark != theme.Dark || art.ink != theme.Foreground {
		built, err := buildLogo(width, height, theme.Dark, theme.Foreground)
		if err != nil {
			e.Status = err.Error()
			return
		}
		e.logoArt = built
	}
	t := e.logoTime()
	e.logoArt.paint(r, b, t)
}

// paint draws the logo as it is t seconds in.
func (a *logoArt) paint(r *fluidui.Renderer, b fluidui.Rect, t float64) {
	view := logoView()
	settle := .97 + .03*logoEased(logoSettle, t, logoScanStart, logoSettleTime)
	k := b.W / logoWidth * settle
	center := [2]float64{b.X + b.W/2, b.Y + b.H/2}
	place := func(x, y float64) (float64, float64) {
		return center[0] + (x-logoWidth/2)*k, center[1] + (y-logoHeight/2)*k
	}
	x, y := place(view.X, view.Y)
	whole := fluidui.Rect{X: x, Y: y, W: view.W * k, H: view.H * k}
	pixel := 1 / r.Scale()
	if settle > .9999 {
		// At rest it sits on the pixel grid at the size it was rasterised, or every
		// frame from here on would be a resampled, softer copy.
		whole = fluidui.Rect{X: math.Round(x/pixel) * pixel, Y: math.Round(y/pixel) * pixel, W: float64(a.width) * pixel, H: float64(a.height) * pixel}
	}
	draw := func(bitmap *fluidui.Bitmap) { _ = r.DrawBitmap(whole, bitmap, fluidui.ImageFill, 0) }

	// Everything from the far left of the glow to a point on the scan line.
	upTo := func(from, to float64) fluidui.Rect {
		left, _ := place(from, 0)
		right, _ := place(to, 0)
		return fluidui.Rect{X: left, Y: whole.Y, W: max(0, right-left), H: whole.H}
	}
	progress := logoEased(logoScan, t, logoScanStart, logoScanTime)
	scan := progress * logoScanTravel
	revealed := progress >= 1 && t >= logoScanStart+logoScanTime

	// The trails, and their comets, until the scan has passed them.
	if !revealed {
		r.Clip(upTo(scan-logoScanSoft/2, view.X+view.W), 0, func() {
			for i, shape := range a.shapes {
				delay := logoDelays[i]
				trace := logoEased(logoTrace, t, delay, logoTraceTime)
				ink := color.Color(a.ink)
				if i < logoRed {
					ink = color.NRGBA{0xff, 0x4b, 0x4b, 255}
				}
				if trace > 0 {
					stroke := func(points [][2]float64) { a.line(r, points, shape.stroke*k, ink) }
					for _, part := range shape.path.Portion(0, trace) {
						stroke(onePerPixel(part, place, pixel))
					}
				}
				if alpha := logoComet((t - delay) / logoTraceTime); alpha > 0 {
					head := color.NRGBA{255, 255, 255, 255}
					if !a.dark {
						head = color.NRGBA{0xe3, 0x32, 0x32, 255}
					}
					r.WithOpacity(alpha, func() {
						for _, part := range shape.path.Portion(trace-.07, trace) {
							points := onePerPixel(part, place, pixel)
							r.WithOpacity(.3, func() { a.line(r, points, shape.headWide*k*2.4, head) })
							a.line(r, points, shape.headWide*k, head)
						}
					})
				}
			}
		})
	}

	// The filled logo behind the scan, whose edge fades over its last stretch.
	if progress > 0 || t >= logoDone {
		if revealed {
			draw(a.logo)
		} else {
			r.Clip(upTo(view.X, scan-logoScanSoft), 0, func() { draw(a.logo) })
			const slices = 6
			for i := range slices {
				from := scan - logoScanSoft + logoScanSoft*float64(i)/slices
				r.Clip(upTo(from, from+logoScanSoft/slices), 0, func() {
					r.WithOpacity(1-(float64(i)+.5)/slices, func() { draw(a.logo) })
				})
			}
		}
	}

	// The beam runs along the scan's edge, in the logo's shape.
	if t >= logoScanStart && t < logoScanStart+logoScanTime {
		fade := 1.
		if local := (t - logoScanStart) / logoScanTime; local > .88 {
			fade = 1 - logoScan((local-.88)/.12)
		}
		const slices = 10
		for i := range slices {
			u := (float64(i) + .5) / slices
			from := scan + logoBeamX + logoBeamWide*float64(i)/slices
			r.Clip(upTo(from, from+logoBeamWide/slices), 0, func() {
				warm, bright := .9*u/.7, 0.
				switch {
				case u > .85:
					warm, bright = 0, (1-u)/.15
				case u > .7:
					f := (u - .7) / .15
					warm, bright = .9*(1-f), f
				}
				if warm > 0 {
					r.WithOpacity(warm*fade, func() { draw(a.edge) })
				}
				if bright > 0 {
					r.WithOpacity(bright*fade, func() { draw(a.beam) })
				}
			})
		}
	}

	// The glows come up behind nothing: a bloom over the finished logo, and gone.
	if alpha := logoBloom(t, logoBloomDelay, logoBloomTime); alpha > 0 {
		r.WithOpacity(alpha, func() { draw(a.markGlow) })
	}
	for i, delay := range logoLetterGlows {
		if alpha := logoBloom(t, delay, logoLetterBloomTime); alpha > 0 {
			r.WithOpacity(alpha, func() { draw(a.letterGlow[i]) })
		}
	}
}

// line strokes a line thinner than a pixel as a browser does: a pixel wide, as faint as
// the part of that pixel the line would cover.
func (a *logoArt) line(r *fluidui.Renderer, points [][2]float64, width float64, ink color.Color) {
	pixel := 1 / r.Scale()
	if width >= pixel {
		r.Stroke(points, width, ink)
		return
	}
	r.WithOpacity(width/pixel, func() { r.Stroke(points, pixel, ink) })
}

// onePerPixel places points on the screen, leaving out any within a pixel of the last.
// A curve is many short lines, and where a translucent stroke's lines overlap it
// darkens: at one pixel to the point, the most curved letter stood out from the rest.
func onePerPixel(points [][2]float64, place func(x, y float64) (float64, float64), pixel float64) [][2]float64 {
	moved := make([][2]float64, 0, len(points))
	for i, point := range points {
		x, y := place(point[0], point[1])
		if n := len(moved); n == 0 || i == len(points)-1 || math.Hypot(x-moved[n-1][0], y-moved[n-1][1]) >= pixel {
			moved = append(moved, [2]float64{x, y})
		}
	}
	return moved
}

// cubicBezier is CSS's cubic-bezier(x1, y1, x2, y2), as a function of time from 0 to 1.
func cubicBezier(x1, y1, x2, y2 float64) func(float64) float64 {
	curve := func(a, b, t float64) float64 {
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	return func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		low, high := 0., 1.
		for range 24 {
			t := (low + high) / 2
			if curve(x1, x2, t) < x {
				low = t
			} else {
				high = t
			}
		}
		return curve(y1, y2, (low+high)/2)
	}
}
