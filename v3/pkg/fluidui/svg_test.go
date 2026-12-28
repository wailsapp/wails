package fluidui

import (
	"encoding/base64"
	"image/color"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func wailsLogoSVG(t *testing.T) *Bitmap {
	t.Helper()
	data, err := os.ReadFile("testdata/wails-logo.svg")
	if err != nil {
		t.Fatal(err)
	}
	bitmap, err := DecodeSVG(data)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

// shown is how much of a region of a frame is drawn on, from 0 to 1.
func shown(r *Renderer, region Rect) float64 {
	img := r.Image()
	total, count := 0., 0.
	for y := int(region.Y); y < int(region.Y+region.H); y++ {
		for x := int(region.X); x < int(region.X+region.W); x++ {
			total += float64(img.RGBAAt(x, y).A) / 255
			count++
		}
	}
	return total / count
}

func TestTheWailsLogoReadsAsAnAnimatedSVG(t *testing.T) {
	bitmap := wailsLogoSVG(t)
	if w, h := bitmap.Size(); w != 1291 || h != 314 {
		t.Fatalf("size %dx%d, want the viewBox's 1291x314", w, h)
	}
	s, err := bitmap.svg.scene(false)
	if err != nil {
		t.Fatal(err)
	}
	// The last letter's glow starts at 2.22s and lasts 1.3s.
	if math.Abs(s.end-3.52) > 1e-9 {
		t.Fatalf("it ends at %v, want 3.52", s.end)
	}
	kinds := map[svgItemKind]int{}
	for _, item := range s.items {
		kinds[item.kind]++
	}
	if kinds[svgRaster] == 0 || kinds[svgTrace] != 24 || kinds[svgSweep] != 1 {
		t.Fatalf("items by kind %v: want the fills, 12 trails and 12 comets, and the beam", kinds)
	}
	reduced, err := bitmap.svg.scene(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(reduced.items) == 0 {
		t.Fatal("nothing to draw with motion reduced")
	}
}

func TestAnSVGsStillPictureIsItsLastFrame(t *testing.T) {
	still := wailsLogoSVG(t).Pixels()
	// The mark is red, and the letters are in currentColor, black when there is no theme.
	mark := still.RGBAAt(300, 160)
	if mark.A < 200 || mark.R < 150 || mark.G > 100 {
		t.Fatalf("the mark is %v, want red", mark)
	}
	opaque := 0
	for x := 700; x < 1280; x++ {
		if still.RGBAAt(x, 160).A > 200 {
			opaque++
		}
	}
	if opaque < 50 {
		t.Fatalf("%d opaque pixels across the letters", opaque)
	}
}

func TestSVGShapesStrokesAndGradients(t *testing.T) {
	bitmap, err := DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
		<defs><linearGradient id="g"><stop offset="0" stop-color="#f00"/><stop offset="1" stop-color="#00f"/></linearGradient></defs>
		<rect x="0" y="0" width="40" height="20" fill="url(#g)"/>
		<circle cx="70" cy="10" r="8" fill="rgb(0, 128, 0)"/>
		<line x1="0" y1="40" x2="100" y2="40" stroke="black" stroke-width="4"/>
		<path d="M50 25 a5 5 0 1 0 10 0 a5 5 0 1 0 -10 0z" style="fill: #ff0"/>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	p := bitmap.Pixels()
	if c := p.RGBAAt(2, 10); c.R < 200 || c.B > 60 {
		t.Fatalf("the gradient's start is %v, want red", c)
	}
	if c := p.RGBAAt(37, 10); c.B < 200 || c.R > 60 {
		t.Fatalf("the gradient's end is %v, want blue", c)
	}
	if c := p.RGBAAt(70, 10); c.G < 100 || c.A < 250 {
		t.Fatalf("the circle is %v", c)
	}
	if c := p.RGBAAt(50, 40); c.A < 250 {
		t.Fatalf("the line is %v", c)
	}
	if c := p.RGBAAt(50, 44); c.A > 10 {
		t.Fatalf("below the line is %v", c)
	}
	if c := p.RGBAAt(55, 25); c.R < 200 || c.G < 200 {
		t.Fatalf("the arc path is %v", c)
	}
}

func TestSVGRefusesWhatItWouldDrawWrongly(t *testing.T) {
	for name, source := range map[string]string{
		"radial gradient": `<svg viewBox="0 0 10 10"><defs><radialGradient id="r"/></defs><rect width="10" height="10" fill="url(#r)"/></svg>`,
		"rotation":        `<svg viewBox="0 0 10 10"><style>.s{animation:spin 1s}@keyframes spin{to{transform:rotate(90deg)}}</style><rect class="s" width="10" height="10"/></svg>`,
		"text":            `<svg viewBox="0 0 10 10"><text>Hi</text></svg>`,
		"no svg":          `<html></html>`,
		"huge":            `<svg width="16000" height="16000"><rect width="1" height="1"/></svg>`,
		"filter":          `<svg viewBox="0 0 10 10"><filter id="f"><feTurbulence/></filter><rect filter="url(#f)" width="10" height="10"/></svg>`,
	} {
		if _, err := DecodeSVG([]byte(source)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestDecodeBitmapAndImageSourcesReadSVG(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 10"><rect width="20" height="10" fill="red"/></svg>`
	bitmap, err := DecodeBitmap(strings.NewReader(source))
	if err != nil || bitmap.svg == nil {
		t.Fatalf("DecodeBitmap: %v", err)
	}
	if w, h := bitmap.Size(); w != 20 || h != 10 {
		t.Fatalf("size %dx%d", w, h)
	}
	loaded, err := loadImageSource("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(source)))
	if err != nil || loaded.svg == nil {
		t.Fatalf("a data URL: %v", err)
	}
}

func TestCSSCascadeAndReducedMotion(t *testing.T) {
	sheet, err := parseCSS(`
		/* a comment */
		path { fill: red; opacity: .5 }
		.a { fill: green }
		#x { fill: blue }
		.a.b { stroke: black }
		div > p { fill: pink }
		@media (prefers-reduced-motion: reduce) { .a { fill: gray } }
		@font-face { font-family: x }
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got := sheet.style("path", "", []string{"a"}, false, nil); got["fill"] != "green" || got["opacity"] != ".5" {
		t.Fatalf("a class beats a tag: %v", got)
	}
	if got := sheet.style("path", "x", []string{"a"}, false, nil); got["fill"] != "blue" {
		t.Fatalf("an id beats a class: %v", got)
	}
	if got := sheet.style("path", "", []string{"a", "b"}, false, cssDecls{"fill": "white"}); got["fill"] != "white" || got["stroke"] != "black" {
		t.Fatalf("the style attribute wins, and compound classes match: %v", got)
	}
	if got := sheet.style("path", "", []string{"a"}, true, nil); got["fill"] != "gray" {
		t.Fatalf("reduced motion: %v", got)
	}
}

func TestCSSAnimationsTimeAsBrowsersDo(t *testing.T) {
	sheet, err := parseCSS(`
		.a { animation: fade 2s linear .5s both }
		.b { animation: fade 1s ease-in-out infinite alternate }
		.c { animation: fade 1s; animation-delay: 1s }
		@keyframes fade { from { opacity: 0 } 50% { opacity: 1; animation-timing-function: steps(2) } to { opacity: .2 } }
	`)
	if err != nil {
		t.Fatal(err)
	}
	get := func(class string) cssAnimation {
		list, err := sheet.animations(sheet.style("g", "", []string{class}, false, nil))
		if err != nil || len(list) != 1 {
			t.Fatalf("%s: %v %v", class, list, err)
		}
		return list[0]
	}
	a := get("a")
	if a.duration != 2 || a.delay != .5 || !a.backwards || !a.forwards || a.end() != 2.5 {
		t.Fatalf("shorthand: %+v", a)
	}
	value := func(an cssAnimation, at float64) string {
		v, _ := an.value("opacity", at, "1", mixNumbers)
		return v
	}
	if got := value(a, 0); got != "0" {
		t.Fatalf("filling backwards, before its delay it is %s", got)
	}
	if got := value(a, 1); got != "0.5" {
		t.Fatalf("a quarter through, linear: %s", got)
	}
	// From 50% the keyframe's own steps(2) hold the value, then jump.
	if got := value(a, 1.6); got != "1" {
		t.Fatalf("stepped: %s", got)
	}
	if got, _ := strconv.ParseFloat(value(a, 99), 64); math.Abs(got-.2) > 1e-9 {
		t.Fatalf("filling forwards: %v", got)
	}
	b := get("b")
	if !math.IsInf(b.end(), 1) {
		t.Fatalf("infinite ends at %v", b.end())
	}
	if got, back := value(b, .25), value(b, 1.75); got != back {
		t.Fatalf("alternate runs back: %s and %s", got, back)
	}
	c := get("c")
	if c.delay != 1 {
		t.Fatalf("a longhand after the shorthand: %+v", c)
	}
	if _, active := c.at(.5); active {
		t.Fatal("with no fill mode it does not apply before its delay")
	}
}

func TestAnImagePlaysItsSVGOnceAndSettles(t *testing.T) {
	logo := wailsLogoSVG(t)
	view := testUI(t, idNewImage("logo", ImageProps{Image: logo}).WithFlex(FlexStyle{Width: Px(200), Height: Px(50)}))
	w, _ := view.Lookup("logo")
	if view.HasPendingTimers() {
		t.Fatal("with no clock running, as when drawing a single picture, it plays nothing")
	}
	if got := view.svgTime(w); !math.IsInf(got, 1) {
		t.Fatalf("with no clock it shows the moment %v, want its end", got)
	}
	elapsed := time.Second
	if !view.Update(elapsed) || !view.HasPendingTimers() {
		t.Fatal("it does not ask for frames to play")
	}
	if got := view.svgTime(w); got != 0 {
		t.Fatalf("it starts at %v", got)
	}
	frames := 0
	for ; frames < 1000 && view.HasPendingTimers(); frames++ {
		elapsed += time.Second / 60
		view.Update(elapsed)
	}
	if frames < 200 || frames > 220 {
		t.Fatalf("it played for %d frames at 60 a second, want about 3.52s of them", frames)
	}
	if view.Update(elapsed + time.Second) {
		t.Fatal("finished, it still changes")
	}
	// A stall moves it on a little, not to the end.
	w.svgPlay = svgPlayback{}
	view.Update(elapsed)
	view.Update(elapsed + 5*time.Second)
	if w.svgPlay.clock > svgLongestStep+1e-9 {
		t.Fatalf("a 5s stall moved it to %v", w.svgPlay.clock)
	}
	view.ReducedMotion = true
	if view.HasPendingTimers() || !math.IsInf(view.svgTime(w), 1) {
		t.Fatal("with motion reduced it does not play")
	}
}

func TestSVGMaskSamplerCompositesAlongEachAxis(t *testing.T) {
	var doc svgDocument
	for axis := range 2 {
		region := Rect{X: 1, Y: 3, W: 10, H: 12}
		overlay := Rect{X: 4, Y: 6, W: 2, H: 2}
		m := &svgMaskUse{region: region, axis: axis, rects: []svgMaskRect{
			{rect: region, ctm: svgIdentity, paint: svgPaint{current: true}, opacity: 1},
			{rect: overlay, ctm: svgIdentity, paint: svgPaint{color: color.NRGBA{A: 255}}, opacity: .5},
		}}
		sample := doc.maskSampler(m, 0, color.NRGBA{255, 255, 255, 255})
		start := region.X
		if axis == 1 {
			start = region.Y
		}
		for _, tc := range []struct{ pos, want float64 }{{-1, 0}, {1, 1}, {4, .5}, {8, 1}, {14, 0}} {
			if got := sample(start + tc.pos); math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("axis %d, sample %v = %v, want %v", axis, tc.pos, got, tc.want)
			}
		}
	}
}

func TestSVGItemBufferClearsPreviousLayer(t *testing.T) {
	pixels := make([][4]float64, 8)
	pixels[7] = [4]float64{1, 1, 1, 1}
	got := svgPixelsInto(pixels, 4, 2, Rect{W: 4, H: 2}, nil)
	if &got[0] != &pixels[0] || got[7] != ([4]float64{}) {
		t.Fatal("expected clean, reused pixel storage")
	}
}

func BenchmarkDecodeAnimatedSVG(b *testing.B) {
	data, err := os.ReadFile("testdata/wails-logo.svg")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := DecodeSVG(data); err != nil {
			b.Fatal(err)
		}
	}
}
