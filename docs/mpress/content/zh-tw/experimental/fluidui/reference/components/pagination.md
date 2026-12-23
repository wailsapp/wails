---
title: "分頁"
description: "分頁功能可讓使用者透過編號頁碼，在長列表中逐頁瀏覽。頁碼從一開始。"
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="一列從 1 到 12 的頁碼，其中第 4 頁以外框標示為目前頁面；下方一行顯示「第 4 頁，共 12 頁」" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="一列從 1 到 12 的頁碼，其中第 4 頁以外框標示為目前頁面；下方一行顯示「第 4 頁，共 12 頁」" width="704" height="147">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回 `Element`，可放在視窗樹中任何接受此類型的位置。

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

PaginationProps 使用從一開始的頁碼；Page 為零時會選取第一頁。

若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination`，並使用上方任一名稱。
