package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"unicode/utf8"
	"weak"
)

type documentScopeGPU struct {
	recordingGPU
	family                  FontFamily
	direction               Direction
	fontMode, directionMode string
	trace                   []string
	pending                 []func()
	beforeDirection         func()
	panicMeasure            bool
}

func (g *documentScopeGPU) scope(mode string, draw func()) {
	switch mode {
	case "decline":
	case "defer":
		g.pending = append(g.pending, draw)
	case "repeat":
		draw()
		draw()
	default:
		draw()
	}
}
func (g *documentScopeGPU) WithFontFamily(f FontFamily, draw func()) {
	g.trace = append(g.trace, "font:"+string(f))
	previous := g.family
	g.family = f
	defer func() { g.family = previous; g.trace = append(g.trace, "font:end") }()
	g.scope(g.fontMode, draw)
}
func (g *documentScopeGPU) WithTextDirection(d Direction, draw func()) {
	g.trace = append(g.trace, "direction:"+string(d))
	previous := g.direction
	g.direction = d
	defer func() { g.direction = previous; g.trace = append(g.trace, "direction:end") }()
	if g.beforeDirection != nil {
		g.beforeDirection()
	}
	g.scope(g.directionMode, draw)
}
func (g *documentScopeGPU) Measure(text string, size float64, weight int) (float64, float64) {
	g.trace = append(g.trace, fmt.Sprintf("measure:%q/%x/%d/%s/%s", text, math.Float64bits(size), weight, g.family, g.direction))
	if g.panicMeasure {
		panic("measurement panic")
	}
	return float64(utf8.RuneCountInString(text))*size + float64(weight)/100, 12345
}
func newDocumentScopeRenderer() (*Renderer, *documentScopeGPU) {
	g := &documentScopeGPU{family: "outer", direction: RightToLeft}
	r := &Renderer{gpu: g, textFamily: "outer", textDirection: RightToLeft, textScale: 1.5}
	return r, g
}

func TestBoundDocumentTextDefaultsAndScopes(t *testing.T) {
	const text = "كلمة café 👩‍💻"
	for _, family := range []FontFamily{"", SansFont, MonospaceFont, "application-font"} {
		for _, size := range []float64{-1, 0, math.NaN(), 14, 17.25, math.Inf(1)} {
			for _, weight := range []int{-1, 0, 700} {
				r, g := newDocumentScopeRenderer()
				wantSize, wantWeight, wantHeight := 14., 400, 20.
				if size > 0 {
					wantSize, wantHeight = size, math.Round(size*1.4)
				}
				if weight > 0 {
					wantWeight = weight
				}
				wantWidth := float64(utf8.RuneCountInString(text))*wantSize*1.5 + float64(wantWeight)/100
				oldWidth, oldHeight := r.MeasureWidget(&Widget{Kind: TextKind, Text: text, Size: size, Weight: weight, FontFamily: family})
				oldTrace := slices.Clone(g.trace)
				g.trace = nil
				width, height := r.measureDocumentText(text, size, weight, family)
				if width != wantWidth || height != wantHeight || width != oldWidth || height != oldHeight || !slices.Equal(oldTrace, g.trace) {
					t.Fatalf("family=%q size=%g weight=%d got=%g,%g old=%g,%g want=%g,%g traces=%v / %v", family, size, weight, width, height, oldWidth, oldHeight, wantWidth, wantHeight, oldTrace, g.trace)
				}
				if r.textFamily != "outer" || r.textDirection != RightToLeft || g.family != "outer" || g.direction != RightToLeft {
					t.Fatal("text scope leaked")
				}
				actualFamily := family
				if actualFamily == "" {
					actualFamily = SansFont
				}
				if oldTrace[0] != "font:"+string(actualFamily) || oldTrace[1] != "direction:"+string(LeftToRight) {
					t.Fatal("synthetic text did not reset ambient font/direction")
				}
			}
		}
	}
}

func TestBoundDocumentTextWithoutContextExtension(t *testing.T) {
	r := &Renderer{gpu: &recordingGPU{}, textFamily: MonospaceFont, textDirection: RightToLeft, textScale: 2}
	wantWidth, wantHeight := r.MeasureWidget(&Widget{Kind: TextKind, Text: "café", Size: 16, Weight: 600})
	width, height := r.measureDocumentText("café", 16, 600, "")
	if width != wantWidth || height != wantHeight || width != 64 || height != 22 {
		t.Fatalf("context-free metrics changed: %g,%g / %g,%g", width, height, wantWidth, wantHeight)
	}
	if r.textFamily != MonospaceFont || r.textDirection != RightToLeft {
		t.Fatal("context-free backend leaked scope")
	}
}

func TestBoundDocumentTextScopedCallbackBehavior(t *testing.T) {
	for _, modes := range [][2]string{{"decline", ""}, {"", "decline"}, {"defer", ""}, {"", "defer"}, {"repeat", "repeat"}, {"defer", "defer"}} {
		run := func(typed bool) ([][2]float64, []string) {
			r, g := newDocumentScopeRenderer()
			g.fontMode, g.directionMode = modes[0], modes[1]
			g.beforeDirection = func() { r.textScale = 2 }
			var results [][2]float64
			for i, text := range []string{"first", "second 👩‍💻"} {
				var w, h float64
				if typed {
					w, h = r.measureDocumentText(text, float64(13+i), 400, MonospaceFont)
				} else {
					w, h = r.MeasureWidget(&Widget{Kind: TextKind, Text: text, Size: float64(13 + i), Weight: 400, FontFamily: MonospaceFont})
				}
				results = append(results, [2]float64{w, h})
			}
			if modes[0] == "decline" || modes[1] == "decline" || modes[0] == "defer" || modes[1] == "defer" {
				for _, v := range results {
					if v != ([2]float64{}) {
						t.Fatalf("%v returned dimensions before callback: %v", modes, results)
					}
				}
			}
			// Execute retained callbacks out of query order, including nested deferrals.
			for generation := 0; len(g.pending) > 0; generation++ {
				if generation > 3 {
					t.Fatal("callback queue did not drain")
				}
				pending := g.pending
				g.pending = nil
				for i := len(pending) - 1; i >= 0; i-- {
					pending[i]()
				}
			}
			if r.textFamily != "outer" || r.textDirection != RightToLeft || g.family != "outer" || g.direction != RightToLeft {
				t.Fatal("deferred/repeated scope leaked")
			}
			return results, g.trace
		}
		oldResults, oldTrace := run(false)
		newResults, newTrace := run(true)
		if !slices.Equal(oldResults, newResults) || !slices.Equal(oldTrace, newTrace) {
			t.Fatalf("%v changed callback results/order: %v / %v; %v / %v", modes, oldResults, newResults, oldTrace, newTrace)
		}
	}
	for _, typed := range []bool{false, true} {
		r, g := newDocumentScopeRenderer()
		g.panicMeasure = true
		func() {
			defer func() {
				if recover() != "measurement panic" {
					t.Fatal("measurement panic changed")
				}
			}()
			if typed {
				r.measureDocumentText("panic", 14, 400, SansFont)
			} else {
				r.MeasureWidget(&Widget{Kind: TextKind, Text: "panic", Size: 14, Weight: 400, FontFamily: SansFont})
			}
		}()
		if r.textFamily != "outer" || r.textDirection != RightToLeft || g.family != "outer" || g.direction != RightToLeft {
			t.Fatal("panic leaked text scope")
		}
	}
}

type retainingDocumentMeasurer struct {
	tag       float64
	arguments []*Widget
}

func (m *retainingDocumentMeasurer) measure(w *Widget) (float64, float64) {
	m.arguments = append(m.arguments, w)
	return m.tag, 1
}

func TestBoundDocumentMeasurerLiveReplacementAndRetention(t *testing.T) {
	r, _ := newDocumentScopeRenderer()
	app := NewUI()
	app.SetRendererMeasurer(r)
	original := app.MeasureWidget
	measure := documentMeasurement(app, 3)
	if measure("builtin", 14, 400, SansFont) != 151 {
		t.Fatal("bound renderer was not used")
	}
	first, second := &retainingDocumentMeasurer{tag: 91}, &retainingDocumentMeasurer{tag: 92}
	app.MeasureWidget = first.measure
	inputs := []documentMeasureKey{{"word", 14, 400, SansFont}, {"word", 16, 400, SansFont}, {"word", 14, 700, SansFont}, {"word", 14, 400, MonospaceFont}, {"other", 14, 400, SansFont}}
	for _, k := range inputs {
		if measure(k.text, k.size, k.weight, k.family) != 91 {
			t.Fatal("custom callback replaced by bound shortcut")
		}
	}
	for i, k := range inputs {
		w := first.arguments[i]
		if w.Kind != TextKind || w.Text != k.text || w.Size != k.size || w.Weight != k.weight || w.FontFamily != k.family {
			t.Fatal("retained custom argument changed")
		}
		for j := 0; j < i; j++ {
			if w == first.arguments[j] {
				t.Fatal("custom callback arguments were reused")
			}
		}
	}
	app.MeasureWidget = second.measure
	if measure("new receiver", 14, 400, SansFont) != 92 || len(second.arguments) != 1 {
		t.Fatal("same method stub with a different receiver used old binding")
	}
	app.MeasureWidget = nil
	if math.Abs(measure("word", 14, 400, SansFont)-87.36) > 1e-9 {
		t.Fatal("nil callback did not precede cached-width lookup")
	}
	app.MeasureWidget = original
	if measure("restored", 14, 400, SansFont) != 172 {
		t.Fatal("saved bound callback was not restored")
	}
	other, _ := newDocumentScopeRenderer()
	other.textScale = 2
	app.MeasureWidget = other.MeasureWidget
	if measure("different renderer", 14, 400, SansFont) != 508 {
		t.Fatal("direct method assignment used the wrong renderer")
	}
	otherUI := NewUI()
	otherUI.SetRendererMeasurer(other)
	app.MeasureWidget = otherUI.MeasureWidget
	if measure("second binding", 14, 400, SansFont) != 396 {
		t.Fatal("same private method stub with a different binding used the old renderer")
	}
	trial := app.elementTrial()
	if trial.rendererMeasurer.Value() != nil || documentMeasurement(trial, 1)("copied callback", 14, 400, SansFont) != 424 {
		t.Fatal("copied legacy callback changed renderer behaviour")
	}
	runtime.KeepAlive(original)

}

func TestBoundDocumentMeasurerCurrentCallbackAndCacheLimit(t *testing.T) {
	r, g := newDocumentScopeRenderer()
	app := NewUI()
	app.SetRendererMeasurer(r)
	retained := &retainingDocumentMeasurer{tag: 77}
	g.beforeDirection = func() { app.MeasureWidget = retained.measure }
	measure := documentMeasurement(app, 1)
	measure("changes callback", 14, 400, SansFont)
	if measure("next uncached query", 14, 400, SansFont) != 77 {
		t.Fatal("callback was captured for the entire layout")
	}
	for i := range 520 {
		measure(fmt.Sprint(i), 14, 400, SansFont)
	}
	before := len(retained.arguments)
	measure("uncached after limit", 14, 400, SansFont)
	measure("uncached after limit", 14, 400, SansFont)
	if len(retained.arguments) != before+2 || retained.arguments[before] == retained.arguments[before+1] {
		t.Fatal("cache-limit misses did not retain fresh arguments")
	}
}

func TestBoundDocumentMeasurerGCAndWeakFallback(t *testing.T) {
	r, _ := newDocumentScopeRenderer()
	app := NewUI()
	app.SetRendererMeasurer(r)
	saved := app.MeasureWidget
	runtime.GC()
	b := app.rendererMeasurer.Value()
	if b == nil || reflect.ValueOf(app.MeasureWidget) != b.callback {
		t.Fatal("published callback lost its live binding")
	}
	app.MeasureWidget = nil
	runtime.GC()
	app.MeasureWidget = saved
	if app.rendererMeasurer.Value() == nil {
		t.Fatal("saved callback did not keep its binding alive")
	}
	runtime.KeepAlive(saved)
	app.rendererMeasurer = weak.Pointer[rendererMeasurerBinding]{}
	if documentMeasurement(app, 1)("fallback", 14, 400, SansFont) != 172 {
		t.Fatal("weak-nil fallback changed legacy callback behaviour")
	}
	app.SetRendererMeasurer(nil)
	if app.MeasureWidget != nil || app.rendererMeasurer.Value() != nil {
		t.Fatal("nil renderer did not clear the explicit binding")
	}
}

func BenchmarkDocumentMeasurementBinding(b *testing.B) {
	for _, bound := range []bool{false, true} {
		name := "legacy"
		if bound {
			name = "bound"
		}
		b.Run(name, func(b *testing.B) {
			r := &Renderer{gpu: &recordingGPU{}}
			app := NewUI()
			if bound {
				app.SetRendererMeasurer(r)
			} else {
				app.MeasureWidget = r.MeasureWidget
			}
			inputs := []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth"}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				measure := documentMeasurement(app, 1)
				for _, text := range inputs {
					measure(text, 14, 400, SansFont)
				}
			}
		})
	}
}
