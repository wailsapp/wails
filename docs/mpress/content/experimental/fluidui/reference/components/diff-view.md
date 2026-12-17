---
title: "Diff view"
description: "A diff view shows what changed between two texts, line by line, with old and new line numbers, plus and minus markers and shaded rows. Added and removed lines keep their syntax colours."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="A unified diff of a Go function where one line is removed in red and two lines are added in green, with line numbers on the left" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="A unified diff of a Go function where one line is removed in red and two lines are added in green, with line numbers on the left" width="828" height="319">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText("diff-error", err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView("config", fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	})
}
```

## API

### NewDiffView

```go
func NewDiffView(id string, options DiffViewOptions) Element
```

NewDiffView is a unified diff with line numbers and +/- markers. Options.ID is replaced by id. Use Into to reach its \*DiffView.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText computes a line diff without normalising line endings. It can run on a worker goroutine. Context cancellation bounds the matching phase; large unmatched inputs use a complete replacement instead of quadratic work.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView displays a unified line comparison with before/after line numbers, +/- markers and theme-aware row shading. Its document uses TextView scrolling and viewport painting. Compute differences off-thread with CompareText.

#### Methods

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount counts contiguous changed blocks. ScrollToChange is zero-based.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff copies its data and resets scrolling. A malformed row kind leaves the previous document intact. Diff row text must contain at most one source line.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView`, with any name above.
