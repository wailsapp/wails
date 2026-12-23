---
title: "搜索字段"
description: "搜索字段是一种带有放大镜和清除按钮的文本输入框，用于在文档中查找内容。它会报告查询，并提供“上一个”和“下一个”操作，以逐一浏览匹配项。"
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="一个带有放大镜图标的搜索字段，占位文本为“查找文件”，右侧有“上一个”和“下一个”箭头，下方的状态行显示 5 个文件" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="一个带有放大镜图标的搜索字段，占位文本为“查找文件”，右侧有“上一个”和“下一个”箭头，下方的状态行显示 5 个文件" width="511" height="137">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该元素的位置。

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField 将 SearchField 作为元素返回。使用 Into 可访问其\*SearchField。

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps 用于配置搜索字段，即带有状态说明以及“上一个”和“下一个”操作的查询输入框。按 Enter 移至下一个匹配项，按 Shift+Enter 移至上一个匹配项，按 Escape 清除查询。

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField 是一个组合元素；使用 Element 挂载它，之后再使用相应方法读取和更新它。

#### 方法

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus 显示匹配项计数，例如“3 / 12”。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField`，并使用上面的任意名称。
