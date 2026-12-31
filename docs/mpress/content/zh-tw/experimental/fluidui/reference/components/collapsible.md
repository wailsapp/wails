---
title: "可摺疊區域"
description: "按下觸發控制項時，可摺疊區域會顯示或隱藏一個內容區域。內容在隱藏期間仍會保留其狀態，例如已輸入的文字。"
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="一個標示「顯示已變更檔案」並帶有展開圖示的外框按鈕，下方是已展開的三個檔名清單" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="一個標示「顯示已變更檔案」並帶有展開圖示的外框按鈕，下方是已展開的三個檔名清單" width="308" height="214">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹狀結構中任何接受此物件的位置。

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible`。
