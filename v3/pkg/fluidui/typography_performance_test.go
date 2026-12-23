package fluidui

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestWrappedTextPreservesRunsWhitespaceAndUnicode(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width float64
		want  []string
	}{
		{"", 30, []string{""}},
		{"AV AV", 25, []string{"AV ", "AV"}},
		{"ab  cd\n\n終\n", 30, []string{"ab ", " cd", "", "終", ""}},
		{"😀éx", 0, []string{"😀", "é", "x"}},
		{"abc", 10, []string{"a", "b", "c"}},
		{"a\xffb", 10, []string{"a", "�", "b"}},
	} {
		t.Run(tc.text, func(t *testing.T) {
			ui := NewUI()
			var scratch *Widget
			ui.MeasureWidget = func(w *Widget) (float64, float64) {
				if scratch != nil && scratch != w {
					t.Fatal("wrapping allocated a different widget for another prefix")
				}
				scratch = w
				// AV has a kerned advance; adding independent glyph widths would
				// produce a different line break for the second test case.
				return float64(utf8.RuneCountInString(w.Text)*10 - strings.Count(w.Text, "AV")*8), 20
			}
			if got := componentTextLines(ui, tc.text, tc.width, 14, 400); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("lines=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestTypographyWrapCacheTracksTextWidthAndInheritedContext(t *testing.T) {
	ui := NewUI()
	prose := idNewTypography("prose", "AV AV AV", TypographyProps{})
	direction := idNewDirection("direction", LeftToRight, prose)
	if err := ui.AddTree(direction); err != nil {
		t.Fatal(err)
	}
	parent, current := ui.byID["direction"], ui.byID["prose"]
	calls, factor := 0, 10.
	ui.MeasureWidget = func(w *Widget) (float64, float64) {
		calls++
		width := factor * float64(utf8.RuneCountInString(w.Text))
		if widgetFontFamily(w) == MonospaceFont {
			width *= 2
		}
		if widgetDirection(w) == RightToLeft {
			width *= 2
		}
		return width, 20
	}
	measure := func(width float64) float64 { _, h := current.component.measure(ui, current, width, 100); return h }
	current.component.beforeLayout(ui, current)
	first := measure(50)
	before := calls
	if got := measure(50); calls != before || got != first {
		t.Fatal("same wrap was measured again")
	}
	for _, change := range []func(){
		func() { current.Text = "AV AV AV AV AV" },
		func() { parent.FontFamily = MonospaceFont },
		func() { parent.component.state = directionContext{RightToLeft} },
	} {
		before = calls
		change()
		measure(50)
		if calls == before {
			t.Fatal("changed text context reused a stale wrap")
		}
	}
	before = calls
	measure(30)
	if calls == before {
		t.Fatal("changed width reused a stale wrap")
	}
	// Mutable custom-measurer state becomes visible on the next layout even
	// when the callback and every widget property retain their identity.
	before = calls
	factor = .1
	current.component.beforeLayout(ui, current)
	if got := measure(50); calls == before || got >= first {
		t.Fatal("new layout reused old custom metrics")
	}
}

func TestTypographyPaintingReusesWrapAndObservesTextChanges(t *testing.T) {
	ui := NewUI()
	e := idNewTypography("prose", "AV AV AV", TypographyProps{})
	if err := ui.AddTree(e); err != nil {
		t.Fatal(err)
	}
	gpu := &wrapCountingGPU{recordingGPU: recordingGPU{width: 300, height: 200, scale: 1}}
	r, err := newGPURenderer(300, 200, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w := ui.byID["prose"]
	w.Bounds = Rect{W: 50, H: 200}
	ui.drawNode(r, w)
	before := gpu.measures
	ui.drawNode(r, w)
	if gpu.measures != before {
		t.Fatal("unchanged paint measured its wrap again")
	}
	w.Text = "changed text"
	ui.drawNode(r, w)
	if gpu.measures == before {
		t.Fatal("paint reused wrap after a direct text edit")
	}
}

type wrapCountingGPU struct {
	recordingGPU
	measures int
}

func (g *wrapCountingGPU) Measure(s string, size float64, weight int) (float64, float64) {
	g.measures++
	return g.recordingGPU.Measure(s, size, weight)
}
