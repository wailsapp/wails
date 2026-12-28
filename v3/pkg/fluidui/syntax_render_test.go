package fluidui

import (
	"context"
	"image/color"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
)

type syntaxRecordingGPU struct {
	styledRecordingGPU
	runs []syntaxRun
}

type syntaxRun struct {
	text  string
	spans []TextSpan
}

func (g *syntaxRecordingGPU) TextSpans(_ Rect, text string, _ float64, _ int, _ color.Color, spans []TextSpan) {
	g.runs = append(g.runs, syntaxRun{text, append([]TextSpan(nil), spans...)})
}

func TestSyntaxEditorPreservesCaretAndSource(t *testing.T) {
	ui := NewUI()
	e := idTextarea("code").Value("var café = `hello\nworld`").WithSyntax(syntax.Go).WithFontFamily(MonospaceFont).WithBounds(Rect{X: 10, Y: 10, W: 400, H: 120})
	if err := ui.AddTree(e); err != nil {
		t.Fatal(err)
	}
	g := &syntaxRecordingGPU{}
	r, err := newGPURenderer(900, 300, 1, NeutralDark(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.Draw(r)
	if len(g.runs) != 2 {
		t.Fatalf("coloured runs: %+v", g.runs)
	}
	if got := g.runs[1]; got.text != "world`" || len(got.spans) != 1 || got.spans[0].Start != 0 || got.spans[0].End != len(got.text) {
		t.Fatal("lost multiline string state", got)
	}
	w := e.Widget
	if err = ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDownWithModifiers(KeyEnd, Modifiers{Control: true})
	highlighted := textCaretBounds(w, w.textPresentation)
	w.Syntax = syntax.Plain
	ui.Draw(r)
	if plain := textCaretBounds(w, w.textPresentation); plain != highlighted {
		t.Fatalf("highlighting changed caret: %v vs %v", highlighted, plain)
	}
	w.Syntax = syntax.Go
	ui.TextInput("\n// typed comment")
	g.runs = nil
	ui.Draw(r)
	last := g.runs[len(g.runs)-1]
	if last.text != "// typed comment" || last.spans[0].Color != syntaxColor(syntax.Comment, r.Theme) {
		t.Fatal("edit retained stale highlighting", last)
	}
}

func TestTextViewSyntaxAndDiffState(t *testing.T) {
	ui := NewUI()
	v, err := ui.AddTextView(TextViewOptions{ID: "source", Text: "\tvar π = 1\r\n", Language: syntax.Go, Bounds: Rect{W: 300, H: 100}})
	if err != nil {
		t.Fatal(err)
	}
	if v.Text() != "\tvar π = 1\r\n" {
		t.Fatal("highlighting changed original bytes")
	}
	spans := v.highlight.document.AppendSpans(nil, 0, len(v.lines[0]))
	if len(spans) < 1 || spans[0].Start != 4 {
		t.Fatal("tab expansion changed token placement", spans)
	}
	diff, err := CompareText(context.Background(), "/* removed\ninside */\nvar x = 1\n", "var x = 1\n")
	if err != nil {
		t.Fatal(err)
	}
	d, err := ui.AddDiffView(DiffViewOptions{ID: "diff", Language: syntax.Go, Diff: diff})
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range diff.Lines {
		if strings.HasPrefix(line.Text, "var") {
			found := false
			for _, span := range d.spans[i] {
				found = found || span.Kind == syntax.Keyword
			}
			if !found {
				t.Fatal("deleted comment leaked into surviving source")
			}
		}
	}
	before := d.view.Text()
	if err = d.SetLanguage(syntax.Plain); err != nil {
		t.Fatal(err)
	}
	if d.view.Text() != before || !reflect.DeepEqual(d.spans, make([][]syntax.Span, len(diff.Lines)+1)) {
		t.Fatal("language change mutated diff or retained tokens")
	}
}

func TestTypographySyntaxSurvivesWrapping(t *testing.T) {
	ui := NewUI()
	code := idNewTypography("comment", "// this is a long comment that wraps across several rows", TypographyProps{Style: CodeBlock}).WithSyntax(syntax.Go).Width(Px(160))
	if err := ui.AddTree(code); err != nil {
		t.Fatal(err)
	}
	g := &syntaxRecordingGPU{}
	r, err := newGPURenderer(900, 500, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.Draw(r)
	if len(g.runs) < 2 {
		t.Fatal("fixture did not wrap")
	}
	for _, run := range g.runs {
		if len(run.spans) != 1 || run.spans[0].Start != 0 || run.spans[0].End != len(run.text) || run.spans[0].Color != syntaxColor(syntax.Comment, r.Theme) {
			t.Fatal("wrapped comment lost its source token", run)
		}
	}
	if err = ui.AddTree(idText("invalid", "text").WithSyntax("missing")); err == nil {
		t.Fatal("accepted unknown language")
	}
}

func TestTypographyInvalidUTF8KeepsRendering(t *testing.T) {
	for _, language := range []syntax.Language{syntax.Plain, syntax.Go} {
		ui := NewUI()
		code := idNewTypography("invalid", "\xff\xff\nok", TypographyProps{Style: CodeBlock}).WithSyntax(language).Width(Px(300))
		if err := ui.AddTree(code); err != nil {
			t.Fatal(err)
		}
		g := &styledRecordingGPU{}
		r, err := newGPURenderer(900, 300, 1, NeutralDark(), g)
		if err != nil {
			t.Fatal(err)
		}
		ui.Draw(r)
		r.Close()
		var rendered strings.Builder
		for _, run := range g.text {
			rendered.WriteString(run.label)
		}
		if len(g.text) < 2 || rendered.String() != "\ufffd\ufffdok" {
			t.Fatalf("%s malformed source changed rendered lines: %+v", language, g.text)
		}
	}
}
