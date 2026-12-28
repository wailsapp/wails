package fluidui

import (
	"reflect"
	"testing"
)

type measurementScopeGPU struct {
	documentScopeGPU
	beforeFont func()
}

func (g *measurementScopeGPU) WithFontFamily(f FontFamily, draw func()) {
	g.documentScopeGPU.WithFontFamily(f, func() {
		if g.beforeFont != nil {
			g.beforeFont()
		}
		draw()
	})
}

type synchronousMeasurementGPU struct{ *measurementScopeGPU }

func (g *synchronousMeasurementGPU) SynchronousDrawingScopes(b gpuBackend) bool { return b == g }

type inheritedMeasurementGPU struct{ *synchronousMeasurementGPU }
type noncomparableMeasurementGPU struct {
	*synchronousMeasurementGPU
	values []int
}

func measurementRenderer() (*Renderer, *measurementScopeGPU) {
	g := &measurementScopeGPU{documentScopeGPU: documentScopeGPU{family: "outer", direction: RightToLeft}}
	return &Renderer{gpu: &synchronousMeasurementGPU{g}, textFamily: "outer", textDirection: RightToLeft, textScale: 1}, g
}
func checkMeasurementRestored(t *testing.T, r *Renderer, g *measurementScopeGPU) {
	t.Helper()
	if r.textFamily != "outer" || r.textDirection != RightToLeft || g.family != "outer" || g.direction != RightToLeft {
		t.Fatal("text scope leaked")
	}
}
func TestWidgetMeasurementScopeOrder(t *testing.T) {
	const measured = `measure:"abc"/402c000000000000/400/monospace/rtl`
	for _, tc := range []struct {
		name, font, direction string
		panic                 bool
		width, height         float64
		trace                 []string
	}{
		{"once", "", "", false, 46, 20, []string{"font:monospace", "direction:rtl", measured, "direction:end", "font:end"}},
		{"font declined", "decline", "", false, 0, 0, []string{"font:monospace", "font:end"}},
		{"direction declined", "", "decline", false, 0, 0, []string{"font:monospace", "direction:rtl", "direction:end", "font:end"}},
		{"repeated", "repeat", "repeat", false, 46, 20, []string{"font:monospace", "direction:rtl", measured, measured, "direction:end", "direction:rtl", measured, measured, "direction:end", "font:end"}},
		{"panic", "", "", true, 0, 0, []string{"font:monospace", "direction:rtl", measured, "direction:end", "font:end"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, g := measurementRenderer()
			g.fontMode, g.directionMode, g.panicMeasure = tc.font, tc.direction, tc.panic
			w := &Widget{Kind: TextKind, Text: "abc", FontFamily: MonospaceFont, Direction: LeftToRight}
			g.beforeFont = func() { w.FontFamily = SansFont; w.Direction = RightToLeft }
			var x, y float64
			var failure any
			func() { defer func() { failure = recover() }(); x, y = r.MeasureWidget(w) }()
			if (failure != nil) != tc.panic || x != tc.width || y != tc.height || !reflect.DeepEqual(g.trace, tc.trace) {
				t.Fatalf("result%g,%g panic%v trace%v; want%g,%g panic%t trace%v", x, y, failure, g.trace, tc.width, tc.height, tc.panic, tc.trace)
			}
			if tc.panic && failure != "measurement panic" {
				t.Fatalf("panic = %v", failure)
			}
			checkMeasurementRestored(t, r, g)
		})
	}
}
func TestWidgetMeasurementNestedScopes(t *testing.T) {
	r, g := measurementRenderer()
	g.fontMode = "repeat"
	entered := false
	var families []FontFamily
	g.beforeDirection = func() {
		families = append(families, g.family)
		if g.family == MonospaceFont && !entered {
			entered = true
			x, y := r.MeasureWidget(&Widget{Kind: TextKind, Text: "bb", FontFamily: SansFont, Direction: RightToLeft})
			if x != 32 || y != 20 {
				t.Fatalf("inner =%g,%g", x, y)
			}
		}
	}
	x, y := r.MeasureWidget(&Widget{Kind: TextKind, Text: "abc", FontFamily: MonospaceFont, Direction: LeftToRight})
	if x != 46 || y != 20 || !reflect.DeepEqual(families, []FontFamily{MonospaceFont, SansFont, SansFont, MonospaceFont}) {
		t.Fatalf("outer =%g,%g families%v", x, y, families)
	}
	checkMeasurementRestored(t, r, g)
}
func TestWidgetMeasurementDeferredFallback(t *testing.T) {
	for _, kind := range []string{"unknown", "inherited", "noncomparable"} {
		t.Run(kind, func(t *testing.T) {
			r, g := measurementRenderer()
			sync := r.gpu.(*synchronousMeasurementGPU)
			switch kind {
			case "unknown":
				r.gpu = g
			case "inherited":
				r.gpu = &inheritedMeasurementGPU{sync}
			case "noncomparable":
				r.gpu = noncomparableMeasurementGPU{sync, []int{1}}
			}
			g.fontMode = "defer"
			a := &Widget{Kind: TextKind, Text: "first", Direction: LeftToRight}
			b := &Widget{Kind: TextKind, Text: "second", Direction: LeftToRight}
			for _, w := range []*Widget{a, b} {
				if x, y := r.MeasureWidget(w); x != 0 || y != 0 {
					t.Fatalf("deferred result%g,%g", x, y)
				}
			}
			a.Text, b.Text = "late1", "late2"
			other, _ := measurementRenderer()
			for i := 0; i < 20; i++ {
				other.MeasureWidget(&Widget{Kind: IconKind})
			}
			if len(g.pending) != 2 {
				t.Fatalf("retained callbacks%d", len(g.pending))
			}
			g.pending[1]()
			g.pending[0]()
			want := []string{"font:sans", "font:end", "font:sans", "font:end", "direction:ltr", `measure:"late2"/402c000000000000/400/outer/ltr`, "direction:end", "direction:ltr", `measure:"late1"/402c000000000000/400/outer/ltr`, "direction:end"}
			if !reflect.DeepEqual(g.trace, want) {
				t.Fatalf("late trace%v, want%v", g.trace, want)
			}
			checkMeasurementRestored(t, r, g)
		})
	}
}
func TestWidgetMeasurementRelease(t *testing.T) {
	r := &Renderer{textFamily: "outer", textDirection: RightToLeft}
	w := &Widget{Kind: IconKind, Text: "source"}
	if x, y := r.MeasureWidget(w); x != 24 || y != 24 {
		t.Fatalf("nilGPU =%g,%g", x, y)
	}
	m := &widgetMeasurement{renderer: r, widget: w, width: 12, height: 34}
	m.fontScope, m.measure = m.withDirection, m.measureWidget
	releaseWidgetMeasurement(m)
	m = widgetMeasurements.Get().(*widgetMeasurement)
	defer releaseWidgetMeasurement(m)
	if m.renderer != nil || m.widget != nil || m.width != 0 || m.height != 0 || m.fontScope == nil || m.measure == nil {
		t.Fatal("scope retained source/results or lost callbacks")
	}
	if w.Text != "source" || w.Kind != IconKind || r.textFamily != "outer" || r.textDirection != RightToLeft {
		t.Fatal("release changed original source")
	}
}
