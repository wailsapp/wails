---
title: "分页"
description: "分页功能让用户通过带编号的页面逐页浏览长列表。页码从一开始编号。"
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="一行从 1 到 12 的页码，其中第 4 页以轮廓线标示为当前页；下方有一行文字：“第 4 页，共 12 页”" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="一行从 1 到 12 的页码，其中第 4 页以轮廓线标示为当前页；下方有一行文字：“第 4 页，共 12 页”" width="704" height="147">
</figure>

## 示例

以下代码绘制了上图。它返回一个 `Element`，可将其放在窗口树中任何接受此类型的位置。

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationProps 使用从一开始的页码；Page 为零时选择第一页。

要在终端中查看此 API，请运行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination`，并使用上面的任意名称。
