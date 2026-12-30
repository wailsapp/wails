//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func newRichTextGPU() *richTextGPU {
	return &richTextGPU{recordingGPU: &recordingGPU{}}
}

func richTextRenderer(t *testing.T, gpu uihost.Backend[fluidui.Rect], theme fluidui.Theme) *fluidui.Renderer {
	t.Helper()
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 480, 240, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	return renderer
}

func richTextFind(draws []richTextDraw, text string) (richTextDraw, bool) {
	for _, draw := range draws {
		if draw.text == text {
			return draw, true
		}
	}
	return richTextDraw{}, false
}

func TestRichTextMatchesNanoUIStyledRuns(t *testing.T) {
	plain := "Run the build and read the log"
	boldStart := strings.Index(plain, "build")
	codeStart := strings.Index(plain, "log")
	background := fluidui.RGB(0xe8e8ed)
	element := NewRichText("rich", plain, RichTextProps{Size: 14},
		RichTextSpan{Start: boldStart, End: boldStart + len("build"), Weight: 700},
		RichTextSpan{Start: codeStart, End: codeStart + len("log"), Mono: true, Background: background},
	)

	gpu := newRichTextGPU()
	renderer := richTextRenderer(t, gpu, Light())
	defer renderer.Close()
	widget := element.Widget
	widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: 320, H: 40}
	if !widget.PaintControl(renderer, widget, fluidui.ControlState{}) {
		t.Fatal("PaintControl did not claim the typography leaf")
	}

	bold, ok := richTextFind(gpu.texts, "build")
	if !ok {
		t.Fatalf("bold run was not painted: %+v", gpu.texts)
	}
	if bold.weight != 700 || bold.italic || bold.family != "" && bold.family != fluidui.SansFont {
		t.Fatalf("bold run = %+v", bold)
	}
	code, ok := richTextFind(gpu.texts, "log")
	if !ok {
		t.Fatalf("inline code run was not painted: %+v", gpu.texts)
	}
	if code.family != fluidui.MonospaceFont || code.weight != 400 {
		t.Fatalf("inline code run = %+v", code)
	}
	if want := RichTextSize * RichTextMonoScale; code.size != want {
		t.Fatalf("inline code size = %g, want %g", code.size, want)
	}
	foundBackground := false
	for _, fill := range gpu.fills {
		if fill.ink == background {
			foundBackground = true
		}
	}
	if !foundBackground {
		t.Fatalf("inline code background was not painted: %+v", gpu.fills)
	}
	if got := strings.Join(textsOf(gpu.texts), ""); got != plain {
		t.Fatalf("painted text = %q, want %q", got, plain)
	}
}

func TestRichTextWrapsAndSelectsAcrossLines(t *testing.T) {
	plain := "A paragraph with bold words long enough to wrap onto lines in a narrow column."
	boldStart := strings.Index(plain, "bold")
	var selected string
	element := NewRichText("rich", plain, RichTextProps{
		Size:              14,
		OnSelectionChange: func(_, _ int) {},
		OnCopy:            func(text string) { selected = text },
	}, RichTextSpan{Start: boldStart, End: boldStart + len("bold"), Weight: 700, Italic: true})

	gpu := newRichTextGPU()
	renderer := richTextRenderer(t, gpu, Light())
	defer renderer.Close()
	widget := element.Widget
	widget.Bounds = fluidui.Rect{W: 120, H: 120}
	widget.PaintControl(renderer, widget, fluidui.ControlState{})

	lines := map[float64]bool{}
	for _, draw := range gpu.texts {
		lines[draw.bounds.Y] = true
	}
	if len(lines) < 3 {
		t.Fatalf("narrow rich text did not wrap: %+v", gpu.texts)
	}
	bold, ok := richTextFind(gpu.texts, "bold")
	if !ok || !bold.italic || bold.weight != 700 {
		t.Fatalf("styled wrapped run = %+v, present=%t", bold, ok)
	}

	// A press on the second visual line selects from the start of the text.
	element.Widget.OnPointer(fluidui.PointerEvent{Phase: fluidui.PointerPress, X: 1, Y: RichTextLineHeight + 1})
	element.Widget.OnPointer(fluidui.PointerEvent{Phase: fluidui.PointerRelease, X: 1, Y: RichTextLineHeight + 1})
	if got := element.Widget.Text; got != plain {
		t.Fatalf("selection changed the retained text: %q", got)
	}
	if selected != "" {
		t.Fatalf("copy callback fired without a copy shortcut: %q", selected)
	}
	if !element.Widget.OnKey(fluidui.KeyA, fluidui.Modifiers{Control: true}) {
		t.Fatal("select all was not consumed")
	}
	if !element.Widget.OnKey(fluidui.KeyC, fluidui.Modifiers{Control: true}) {
		t.Fatal("copy was not consumed")
	}
	if selected != plain {
		t.Fatalf("copied text = %q, want %q", selected, plain)
	}
}

func TestRichTextSelectionPaintsBeforeGlyphs(t *testing.T) {
	plain := "select these words"
	element := NewRichText("rich", plain, RichTextProps{
		Selection: &RichTextRange{Anchor: 0, Caret: len([]rune(plain))},
	})
	gpu := newRichTextGPU()
	renderer := richTextRenderer(t, gpu, Dark())
	defer renderer.Close()
	widget := element.Widget
	widget.Bounds = fluidui.Rect{W: 260, H: 24}
	widget.PaintControl(renderer, widget, fluidui.ControlState{})

	want := Dark().Primary
	want.A = uint8(float64(want.A)*.22 + .5)
	found := false
	for _, fill := range gpu.fills {
		if fill.ink == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("selection fill %v missing from %+v", want, gpu.fills)
	}
}

func TestRichTextSyntaxUsesSharedColorModel(t *testing.T) {
	plain := "const answer = 42"
	element := NewRichText("rich", plain, RichTextProps{Size: 14, Syntax: syntax.Go})
	gpu := newRichTextGPU()
	renderer := richTextRenderer(t, gpu, Light())
	defer renderer.Close()
	widget := element.Widget
	widget.Bounds = fluidui.Rect{W: 260, H: 24}
	widget.PaintControl(renderer, widget, fluidui.ControlState{})

	keyword, ok := richTextFind(gpu.texts, "const")
	if !ok {
		t.Fatalf("keyword run missing: %+v", gpu.texts)
	}
	if keyword.ink != syntaxColorFor(syntax.Keyword, false) {
		t.Fatalf("keyword ink = %v, want %v", keyword.ink, syntaxColorFor(syntax.Keyword, false))
	}
	number, ok := richTextFind(gpu.texts, "42")
	if !ok {
		t.Fatalf("number run missing: %+v", gpu.texts)
	}
	if number.ink != syntaxColorFor(syntax.Number, false) {
		t.Fatalf("number ink = %v, want %v", number.ink, syntaxColorFor(syntax.Number, false))
	}
}

func TestRichTextExplicitColorWinsOverSyntax(t *testing.T) {
	plain := "const answer = 42"
	explicit := fluidui.RGB(0x123456)
	start := strings.Index(plain, "const")
	element := NewRichText("rich", plain, RichTextProps{Size: 14, Syntax: syntax.Go},
		RichTextSpan{Start: start, End: start + len("const"), Color: explicit})
	gpu := newRichTextGPU()
	renderer := richTextRenderer(t, gpu, Light())
	defer renderer.Close()
	widget := element.Widget
	widget.Bounds = fluidui.Rect{W: 260, H: 24}
	widget.PaintControl(renderer, widget, fluidui.ControlState{})

	keyword, ok := richTextFind(gpu.texts, "const")
	if !ok {
		t.Fatalf("keyword run missing: %+v", gpu.texts)
	}
	if keyword.ink != explicit {
		t.Fatalf("explicit color = %v, want %v", keyword.ink, explicit)
	}
}

func textsOf(draws []richTextDraw) []string {
	texts := make([]string, 0, len(draws))
	for _, draw := range draws {
		texts = append(texts, draw.text)
	}
	return texts
}
