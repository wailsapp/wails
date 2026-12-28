package fluidui

import (
	"testing"

	highlight "github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

const unifiedPatch = "--- a/main.go\n+++ b/main.go\n@@ -1,2 +1,2 @@ func main() {\n context\n-removed\n+added"

func TestTextViewHighlightsADiffInThemeColours(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		ui := NewUI()
		if _, err := ui.AddTextView(TextViewOptions{ID: "patch", Text: unifiedPatch, Language: syntax.Diff, Bounds: Rect{W: 400, H: 200}}); err != nil {
			t.Fatal(err)
		}
		g := &syntaxRecordingGPU{}
		r, err := newGPURenderer(400, 200, 1, theme, g)
		if err != nil {
			t.Fatal(err)
		}
		ui.Draw(r)
		r.Close()
		ink := map[string]TextSpan{}
		for _, run := range g.runs {
			if len(run.spans) > 0 {
				ink[run.text] = run.spans[0]
			}
		}
		checks := []struct {
			line string
			kind highlight.Kind
		}{{"--- a/main.go", highlight.Heading}, {"+++ b/main.go", highlight.Heading}, {"@@ -1,2 +1,2 @@ func main() {", highlight.Section},
			{"-removed", highlight.Deleted}, {"+added", highlight.Inserted}}
		for _, check := range checks {
			span, ok := ink[check.line]
			if !ok {
				t.Fatalf("%q was not coloured: %+v", check.line, g.runs)
			}
			if span.Color != syntaxColor(check.kind, theme) {
				t.Errorf("%q has %v", check.line, span.Color)
			}
		}
		if syntaxColor(highlight.Deleted, theme) != theme.Destructive || syntaxColor(highlight.Inserted, theme) != diffInsertInk(theme) {
			t.Error("removed and added lines do not use the destructive and DiffView colours")
		}
		if _, plain := ink[" context"]; plain {
			t.Error("a context line was coloured")
		}
	}
}

func TestElementWithSyntaxAcceptsDiff(t *testing.T) {
	element := idText("patch", "+added").WithSyntax(syntax.Diff)
	if element.Err() != nil || element.Widget.Syntax != syntax.Diff {
		t.Fatal(element.Err())
	}
	if markdownSyntaxLanguage("patch") != syntax.Diff || markdownSyntaxLanguage("diff") != syntax.Diff {
		t.Fatal("a fenced diff block is not highlighted as one")
	}
}
