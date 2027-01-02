package fluidui

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/measure"
)

// wrapEveryGrapheme wraps a line of code as wrapMarkdownCode must, by measuring it up
// to each grapheme in turn.
func wrapEveryGrapheme(source string, width float64, measure func(string) float64) []markdownCodeChunk {
	b := segmentText(source)
	var chunks []markdownCodeChunk
	start := 0
	for first := 0; first < len(b.stops)-1; {
		part := func(last int) string { return string(b.runes[b.stops[first]:b.stops[last]]) }
		last := first + 1
		for last+1 < len(b.stops) && measure(part(last+1)) <= width {
			last++
		}
		text := part(last)
		chunks = append(chunks, markdownCodeChunk{text: text, start: start, w: measure(text)})
		start += len(text)
		first = last
	}
	return chunks
}

var markdownCodeLines = []string{
	"a", "\u754c", "    return nil", strings.Repeat(" ", 90), strings.Repeat("x", 300),
	`if err := store.Put(ctx, "item", value); err != nil { return err } // 7919`,
	"-> => != === <!-- --> ::= |> /* */ 0xFF ffi fl AVAWATo",
	"日本語のコメント、そして漢字。한국어 문장 中文，标点。 ＡＢＣ　ｶﾞｷﾞ",
	"👩‍💻👨‍👩‍👧‍👦 👍🏽 🇳🇴🇩🇰 ❤️ 1️⃣ text 🙂",
	"e\u0301a\u0308o\u0302\u0323 n\u0303 z\u0335\u0336\u0337 \u0301start",
	"a" + strings.Repeat("\u0301", 40) + "b", // one grapheme, then another
	strings.Repeat("i", 60) + strings.Repeat("漢", 60) + strings.Repeat("i", 60),
	"Ελληνικά Русский текст \u200b\u2009\u3000 ─│█ →∀∈≤",
}

func TestMarkdownCodeWrapsWhereMeasuringEveryGraphemeDoes(t *testing.T) {
	r := testRenderer(t, 320, 240)
	lines := slices.Clone(markdownCodeLines)
	rng := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		var b strings.Builder
		for range 1 + rng.IntN(5) {
			part := segmentText(markdownCodeLines[rng.IntN(len(markdownCodeLines))])
			from := rng.IntN(len(part.stops) - 1)
			to := min(len(part.stops)-1, from+1+rng.IntN(40))
			b.WriteString(string(part.runes[part.stops[from]:part.stops[to]]))
		}
		lines = append(lines, b.String())
	}
	for name, measure := range map[string]func(string) float64{
		"renderer": func(text string) float64 {
			width, _ := r.measureDocumentText(text, markdownCodeSize, markdownCodeWeight, MonospaceFont)
			return width
		},
		"equal": func(text string) float64 { return tenPerRune(text, 0, 0, "") },
	} {
		for _, line := range lines {
			// The widths are narrower than any character, as wide as some number of
			// them, in between, and wider than the line.
			for _, width := range []float64{1, 10, 39, 78, 100, 101.5, 234, 700, 1e5} {
				got, want := wrapMarkdownCode(line, measure(line), width, measure), wrapEveryGrapheme(line, width, measure)
				if !slices.Equal(got, want) {
					t.Fatalf("%s: %q in %g\n got %+v\nwant %+v", name, line, width, got, want)
				}
			}
		}
	}
}

// A long line, such as minified code, takes a few measurements for each line it is
// broken into, none of them much longer than that line.
func TestMarkdownCodeWrapsALongLineInFewMeasurements(t *testing.T) {
	line := strings.Repeat("abc漢", 5000)
	count, runes := 0, 0
	chunks := wrapMarkdownCode(line, 10*20000, 1000, func(text string) float64 {
		count++
		runes += len([]rune(text))
		return tenPerRune(text, 0, 0, "")
	})
	if len(chunks) != 200 || count > 3*len(chunks) || runes > 3*20000 {
		t.Fatalf("%d chunks took %d measurements of %d characters", len(chunks), count, runes)
	}
}

// markdownLayoutValues is everything that a view paints and selects by.
func markdownLayoutValues(v *MarkdownView) []any {
	l := v.layout
	values := []any{l.width, l.height, l.boxes, l.lines, l.links, l.tables, l.text}
	for _, image := range l.images {
		values = append(values, image.rect)
	}
	for _, code := range l.code {
		values = append(values, code.x, code.w, code.lines, code.syntax.Text, code.syntax.Syntax)
	}
	for i := range l.selectLines {
		line := l.selectLines[i]
		boundaries := v.lineBoundaries(&line)
		for j := range boundaries {
			values = append(values, v.boundaryX(&line, j))
		}
		line.boundaries = nil
		values = append(values, line, boundaries, v.selectionAt(60, line.y+1), v.selectionAt(333, line.y+1))
	}
	return values
}

// markdownLayouts compares a view that changes with one that is new each time.
type markdownLayouts struct {
	t        *testing.T
	r        *Renderer
	ui       *UI
	view     *MarkdownView
	width    float64
	maxWidth float64
}

func (l *markdownLayouts) mount(text string) (*UI, *MarkdownView) {
	l.t.Helper()
	ui := NewUI()
	ui.SetRendererMeasurer(l.r)
	var view *MarkdownView
	message := idNewMarkdownView("md", MarkdownViewOptions{Text: text, AutoHeight: true}).Into(&view)
	if l.maxWidth > 0 {
		message = idNewMessageScroller("chat", MessageScrollerOptions{MaxWidth: l.maxWidth, Messages: []Element{message}})
	}
	if err := ui.AddTree(message); err != nil {
		l.t.Fatal(err)
	}
	l.layout(ui)
	return ui, view
}

func (l *markdownLayouts) layout(ui *UI) {
	l.t.Helper()
	if err := ui.Layout(Rect{W: l.width, H: 600}); err != nil {
		l.t.Fatal(err)
	}
}

// check lays the view out and fails if a new view of its text differs.
func (l *markdownLayouts) check(context string) {
	l.t.Helper()
	l.layout(l.ui)
	_, fresh := l.mount(l.view.Text())
	got, want := markdownLayoutValues(l.view), markdownLayoutValues(fresh)
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			l.t.Fatalf("%s: value %d of the layout\n got %+v\nwant %+v", context, i, got[i], want[i])
		}
	}
	// The ends of a line of code are not measured again, and the rest is.
	for i := range l.view.layout.selectLines {
		line := &l.view.layout.selectLines[i]
		if line.boundaries != nil {
			continue
		}
		width, _ := l.r.measureDocumentText(line.text, markdownCodeSize, markdownCodeWeight, MonospaceFont)
		if line.w != width {
			l.t.Fatalf("%s: %q is %g wide, want %g", context, line.text, line.w, width)
		}
	}
}

func markdownCodeMix() string {
	code := strings.Join(markdownCodeLines, "\n\n")
	return "Words with [a link](https://example.com).\n\n```go\n\tif a {\n\t\treturn \"\t\"\n\t}\n" + code +
		"\n```\n\n> - ```\n>   quoted " + strings.Repeat("code ", 30) + "\n>   ```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```python\n" + code + "\n"
}

func TestMarkdownCodeThatChangesIsLaidOutAsNew(t *testing.T) {
	for _, maxWidth := range []float64{0, 420} {
		t.Run(fmt.Sprintf("max width %g", maxWidth), func(t *testing.T) {
			l := &markdownLayouts{t: t, r: testRenderer(t, 900, 600), width: 700, maxWidth: maxWidth}
			l.ui, l.view = l.mount("")
			set := func(text string) {
				t.Helper()
				if err := l.view.SetText(text); err != nil {
					t.Fatal(err)
				}
			}
			text := markdownCodeMix()
			runes := []rune(text)
			for end := 0; end < len(runes); end += 61 {
				set(string(runes[:end]))
				l.check(fmt.Sprintf("the first %d characters", end))
			}
			for _, width := range []float64{690, 300, 120, 301, 40, 2000, 700} {
				l.width = width
				l.check(fmt.Sprintf("%g wide", width))
			}
			set(text + "\tmore\n") // and another scale and width before the next layout
			l.width = 500
			for _, scale := range []float64{1.5, .8, 1} {
				if err := l.r.SetTextScale(scale); err != nil {
					t.Fatal(err)
				}
				if err := l.ui.SetTextScale(scale); err != nil {
					t.Fatal(err)
				}
				set(l.view.Text() + "\tagain\n")
				l.check(fmt.Sprintf("text %g times as large", scale))
			}
			set(strings.Replace(text, "\n", "\nFirst.\n\n```\nfunc\n```\n", 1))
			l.check("a block above")
			set("Short.")
			l.check("without code")
		})
	}
}

func TestMarkdownCodeMovesWhenAnImageLoads(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewNRGBA(image.Rect(0, 0, 40, 20))); err != nil {
		t.Fatal(err)
	}
	r := testRenderer(t, 900, 600)
	ui := NewUI()
	ui.SetRendererMeasurer(r)
	var view *MarkdownView
	text := "![dot](data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes()) + ")\n\n" + markdownCodeMix()
	if err := ui.AddTree(idNewMarkdownView("md", MarkdownViewOptions{Text: text, AutoHeight: true}).Into(&view)); err != nil {
		t.Fatal(err)
	}
	layout := func() {
		t.Helper()
		if err := ui.Layout(Rect{W: 600, H: 600}); err != nil {
			t.Fatal(err)
		}
	}
	layout()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := view.WaitForImages(ctx); err != nil {
		t.Fatal(err)
	}
	layout()
	if images := view.Images(); len(images) != 1 || images[0].Bitmap == nil {
		t.Fatalf("the image did not load: %+v", images)
	}
	got := markdownLayoutValues(view)
	view.layout, view.previous, view.wraps = nil, nil, [2]*markdownCodeWraps{}
	layout()
	if want := markdownLayoutValues(view); !reflect.DeepEqual(got, want) {
		t.Fatal("the code around a loaded image is not laid out as in a new view")
	}
}

// An application's own measurer may change its mind at any time, so the lines that it
// measured for one text are not used for the next.
func TestMarkdownCodeIsMeasuredAgainByAnotherMeasurer(t *testing.T) {
	ui := NewUI()
	ui.SetRendererMeasurer(testRenderer(t, 900, 600))
	var view *MarkdownView
	if err := ui.AddTree(idNewMarkdownView("md", MarkdownViewOptions{Text: "```\n" + strings.Repeat("x", 40) + "\n```", AutoHeight: true}).Into(&view)); err != nil {
		t.Fatal(err)
	}
	lines := func() int {
		t.Helper()
		if err := ui.Layout(Rect{W: 452, H: 600}); err != nil { // 400 for the code
			t.Fatal(err)
		}
		return len(view.layout.code[0].lines)
	}
	if got := lines(); got != 1 {
		t.Fatalf("the renderer puts the code on %d lines, want 1", got)
	}
	advance := 20.0
	ui.MeasureWidget = func(w *Widget) (float64, float64) {
		return advance * float64(len(w.Text)), 20
	}
	if got := lines(); got != 2 {
		t.Fatalf("with another measurer the code is on %d lines, want 2", got)
	}
	advance = 40
	if err := view.SetText(view.Text()); err != nil {
		t.Fatal(err)
	}
	if got := lines(); got != 4 {
		t.Fatalf("with a measurer that changed the code is on %d lines, want 4", got)
	}
}

type countingMeasureGPU struct {
	*measure.Backend[Rect, FontFamily, Direction]
	measured int
}

func (g *countingMeasureGPU) Measure(text string, size float64, weight int) (float64, float64) {
	g.measured++
	return g.Backend.Measure(text, size, weight)
}

// What is measured after a line is added to a block does not depend on how long the
// block is, and another width measures no line that fits both.
func TestMarkdownCodeMeasuresOnlyWhatChanged(t *testing.T) {
	for _, maxWidth := range []float64{0, 400} {
		added := map[int]int{}
		for _, lines := range []int{50, 500} {
			backend, err := measure.New[Rect, FontFamily, Direction](900, 600)
			if err != nil {
				t.Fatal(err)
			}
			gpu := &countingMeasureGPU{Backend: backend}
			r, err := newGPURenderer(900, 600, 1, NeutralLight(), gpu)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(r.Close)
			l := &markdownLayouts{t: t, r: r, width: 700, maxWidth: maxWidth}
			l.ui, l.view = l.mount(markdownCodeDocument(lines))
			gpu.measured = 0
			if err := l.view.SetText(l.view.Text() + "\tnext := 1\n"); err != nil {
				t.Fatal(err)
			}
			l.layout(l.ui)
			added[lines] = gpu.measured
			if maxWidth > 0 {
				continue
			}
			l.width = 1000
			l.layout(l.ui)
			l.width = 1100
			gpu.measured = 0
			l.layout(l.ui)
			if gpu.measured > 20 {
				t.Errorf("%d lines that fit took %d measurements at another width", lines, gpu.measured)
			}
		}
		if added[50] != added[500] || added[500] > 50 {
			t.Errorf("max width %g: one more line took %v measurements by lines before it", maxWidth, added)
		}
	}
}
