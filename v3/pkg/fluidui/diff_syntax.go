package fluidui

import (
	"fmt"
	"strings"

	highlight "github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

func (d *DiffView) SetLanguage(language syntax.Language) error {
	if !language.Valid() {
		return fmt.Errorf("unknown syntax language %q", language)
	}
	if d.view.ui.byID[d.Root().ID] != d.Root() {
		return fmt.Errorf("diff view is no longer registered")
	}
	d.language = language
	d.spans = diffSyntax(d.diff, language)
	return nil
}

// Reconstruct both sources so a deleted quote/comment cannot change the lexical
// state of added lines. Gutter numbers and newline markers are not source code.
func diffSyntax(diff TextDiff, language syntax.Language) [][]highlight.Span {
	result := make([][]highlight.Span, len(diff.Lines)+1)
	if language == syntax.Plain {
		return result
	}
	var before, after strings.Builder
	for _, line := range diff.Lines {
		text := strings.ReplaceAll(line.Text, "\t", "    ")
		if line.Kind != DiffInsert {
			before.WriteString(text)
		}
		if line.Kind != DiffDelete {
			after.WriteString(text)
		}
	}
	var old, current highlight.Document
	old.SetText(before.String(), language)
	current.SetText(after.String(), language)
	gutter := newDiffGutter(diff)
	left, right := 0, 0
	for i, line := range diff.Lines {
		text := strings.ReplaceAll(line.Text, "\t", "    ")
		length := len(strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r"))
		if line.Kind == DiffDelete {
			result[i] = old.AppendSpans(nil, left, left+length)
		} else {
			result[i] = current.AppendSpans(nil, right, right+length)
		}
		prefix := len(gutter.prefix(line, "+"))
		for j := range result[i] {
			result[i][j].Start += prefix
			result[i][j].End += prefix
		}
		if line.Kind != DiffInsert {
			left += len(text)
		}
		if line.Kind != DiffDelete {
			right += len(text)
		}
	}
	return result
}

func diffLineNumber(number int) string {
	if number > 0 {
		return fmt.Sprint(number)
	}
	return ""
}
