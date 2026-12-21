---
title: "差异视图"
description: "差异视图逐行显示两段文本之间的变化，包括新旧行号、加减标记和带底色的行。新增行和删除行会保留其语法高亮颜色。"
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Go 函数的统一差异视图，其中一行以红色标示为删除，两行以绿色标示为新增，左侧显示行号" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Go 函数的统一差异视图，其中一行以红色标示为删除，两行以绿色标示为新增，左侧显示行号" width="828" height="319">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView 是带有行号和 +/- 标记的统一差异视图。Options.ID 会被 id 替换。使用 Into 可访问其\*DiffView。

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

CompareText 在不规范化行尾符的情况下计算逐行差异。它可以在工作 goroutine 上运行。上下文取消会限制匹配阶段；对于大量不匹配的输入，它会执行完整替换，而不是进行二次方复杂度的计算。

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

DiffView 显示统一的逐行比较，其中包含变更前后的行号、+/- 标记以及适配主题的行底色。其文档使用 TextView 的滚动和视口绘制功能。请使用 CompareText 在线程外计算差异。

#### 方法

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount 统计连续的变更块。ScrollToChange 使用从零开始的索引。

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

SetDiff 会复制其数据并重置滚动位置。行类型格式错误时，原有文档保持不变。差异行文本最多只能包含一个源文本行。

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView`，并使用上面的任意名称。
