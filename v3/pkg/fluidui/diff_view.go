package fluidui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	highlight "github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}

// DiffView displays a unified line comparison with before/after line numbers,
// +/- markers and theme-aware row shading. Its document uses TextView scrolling
// and viewport painting. Compute differences off-thread with CompareText.
type DiffView struct {
	view     *TextView
	kinds    []DiffKind
	changes  []int
	language syntax.Language
	diff     TextDiff
	spans    [][]highlight.Span
}

func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error) {
	return addMounted[*DiffView](ui, idNewDiffView(options.ID, options))
}

// NewDiffView is a unified diff with line numbers and +/- markers. Options.ID is
// replaced by id. Use Into to reach its *DiffView.
func NewDiffView(options DiffViewOptions) Element {
	return idNewDiffView(placeholderID(), options)
}

// idNewDiffView is NewDiffView with the ID it is given.
func idNewDiffView(id string, options DiffViewOptions) Element {
	if !options.Language.Valid() {
		return failedElement(id, fmt.Errorf("unknown syntax language %q", options.Language))
	}
	e := idNewTextView(id, TextViewOptions{Parent: options.Parent, Bounds: options.Bounds, Flex: options.Flex})
	if e.err != nil {
		return e
	}
	view := e.Widget.mount.controller.(*TextView)
	d := &DiffView{view: view, language: options.Language}
	view.paintLine = d.paintLine
	text, kinds, changes, err := diffDocument(options.Diff)
	if err != nil {
		return failedElement(id, err)
	}
	d.store(options.Diff, kinds, changes)
	view.setText(text)
	e.Widget.mount.controller = d
	return e
}

func (d *DiffView) Root() *Widget { return d.view.Root() }

// SetDiff copies its data and resets scrolling. A malformed row kind leaves the
// previous document intact. Diff row text must contain at most one source line.
func (d *DiffView) SetDiff(diff TextDiff) error {
	text, kinds, changes, err := diffDocument(diff)
	if err != nil {
		return err
	}
	if d.view.ui.byID[d.Root().ID] != d.Root() {
		return fmt.Errorf("diff view is no longer registered")
	}
	d.store(diff, kinds, changes)
	return d.view.SetText(text)
}

func (d *DiffView) store(diff TextDiff, kinds []DiffKind, changes []int) {
	d.kinds, d.changes = kinds, changes
	d.diff = diff
	d.diff.Lines = slices.Clone(diff.Lines)
	d.spans = diffSyntax(diff, d.language)
}

// diffGutter is the width of each line-number column, sized to the largest
// number in the diff. A column with no numbers at all, such as the old side of
// a new file, takes no room.
type diffGutter struct{ before, after int }

func newDiffGutter(diff TextDiff) diffGutter {
	var g diffGutter
	for _, line := range diff.Lines {
		g.before = max(g.before, len(diffLineNumber(line.Before)))
		g.after = max(g.after, len(diffLineNumber(line.After)))
	}
	return g
}

// prefix is what stands before a row's text: its line numbers and marker.
func (g diffGutter) prefix(line DiffLine, marker string) string {
	var b strings.Builder
	if g.before > 0 {
		fmt.Fprintf(&b, "%*s ", g.before, diffLineNumber(line.Before))
	}
	if g.after > 0 {
		fmt.Fprintf(&b, "%*s ", g.after, diffLineNumber(line.After))
	}
	return b.String() + marker + " "
}

func diffDocument(diff TextDiff) (string, []DiffKind, []int, error) {
	gutter := newDiffGutter(diff)
	var text strings.Builder
	kinds := make([]DiffKind, 0, len(diff.Lines))
	var changes []int
	// A missing final newline is marked only when it is part of the change:
	// both sides have text and only one of them ends with a newline. A new
	// file, or one that never had a final newline, says nothing.
	newlineChanged := diffFinalNewlineChanged(diff)
	for _, line := range diff.Lines {
		if line.Kind > DiffInsert || strings.Contains(strings.TrimSuffix(line.Text, "\n"), "\n") {
			return "", nil, nil, fmt.Errorf("invalid diff row")
		}
		marker := " "
		if line.Kind == DiffDelete {
			marker = "-"
		}
		if line.Kind == DiffInsert {
			marker = "+"
		}
		if line.Kind != DiffEqual && (len(kinds) == 0 || kinds[len(kinds)-1] == DiffEqual) {
			changes = append(changes, len(kinds))
		}
		label := strings.TrimSuffix(line.Text, "\n")
		if strings.HasSuffix(label, "\r") {
			label = strings.TrimSuffix(label, "\r") + "  [CRLF]"
		} else if newlineChanged && !strings.HasSuffix(line.Text, "\n") {
			label += "  [no final newline]"
		}
		text.WriteString(gutter.prefix(line, marker) + label + "\n")
		kinds = append(kinds, line.Kind)
	}
	return strings.TrimSuffix(text.String(), "\n"), kinds, changes, nil
}

func diffFinalNewlineChanged(diff TextDiff) bool {
	var before, after *DiffLine
	for i := range diff.Lines {
		if diff.Lines[i].Kind != DiffInsert {
			before = &diff.Lines[i]
		}
		if diff.Lines[i].Kind != DiffDelete {
			after = &diff.Lines[i]
		}
	}
	if before == nil || after == nil {
		return false
	}
	return strings.HasSuffix(before.Text, "\n") != strings.HasSuffix(after.Text, "\n")
}

// ChangeCount counts contiguous changed blocks. ScrollToChange is zero-based.
func (d *DiffView) ChangeCount() int { return len(d.changes) }
func (d *DiffView) ScrollToChange(index int) error {
	if d.view.ui.byID[d.Root().ID] != d.Root() {
		return fmt.Errorf("diff view is no longer registered")
	}
	if index < 0 || index >= len(d.changes) {
		return fmt.Errorf("unknown diff change %d", index)
	}
	return d.view.ui.ScrollTo(d.Root().ID, 0, float64(d.changes[index])*22)
}
func (d *DiffView) ChangeRows() []int { return slices.Clone(d.changes) }

func (d *DiffView) paintLine(r *Renderer, b Rect, index int) {
	foreground := r.Theme.Foreground
	if index < len(d.kinds) && d.kinds[index] != DiffEqual {
		ink := diffInsertInk(r.Theme)
		if d.kinds[index] == DiffDelete {
			ink = r.Theme.Destructive
		} else {
			foreground = ink
		}
		row := b
		row.X -= 8
		row.W = max(b.W+8, d.Root().Bounds.W)
		r.Fill(row, 0, alpha(ink, .14))
	}
	d.view.highlight.draw(r, b, d.view.lines[index], 13, 400, foreground, d.spans[index])
}

// diffInsertInk is the colour of an added line, in a DiffView and in text
// highlighted as syntax.Diff.
func diffInsertInk(theme Theme) color.NRGBA {
	if theme.Dark {
		return RGB(0x4ade80)
	}
	return RGB(0x15803d)
}
