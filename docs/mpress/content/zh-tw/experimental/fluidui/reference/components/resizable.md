---
title: "可調整大小"
description: "可調整大小的面板會並排或上下排列，面板之間設有可拖曳的分隔線。面板可設定大小限制及摺疊，分隔線也支援鍵盤操作。"
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="兩張並排的卡片，左側為「資料夾」，右側為「訊息」，兩者之間有一條帶握把的分隔線" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="兩張並排的卡片，左側為「資料夾」，右側為「訊息」，兩者之間有一條帶握把的分隔線" width="828" height="308">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹中任何接受此值的位置。

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions 會將群組的直接子項目排列為內容經裁切的面板。Panels 以子項目 ID 為鍵；未指定的子項目會採用相同的自動大小，且不受任何限制。群組或視窗調整大小後，各面板的大小會以百分比保留。分隔線支援指標拖曳、方向鍵（KeyboardStep%，預設為5）、Home/End，以及使用 Enter 摺疊或還原前一個面板。Escape 會取消進行中的拖曳。

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions 描述扣除一像素分隔線後，各面板占群組空間的百分比。Size=0表示自動調整；MaxSize=0表示100。面板摺疊時會使用 CollapsedSize，否則其大小會維持在 MinSize 與 MaxSize 之間。

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize 是 Change 與 Commit 事件所攜帶之複製的\[]ResizablePanelSize 中的一個項目。新配置完成後會觸發 Change；Commit 表示使用指標或鍵盤調整大小的操作結束。CancelPointer/Escape 會還原拖曳前的原始配置。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable`，並使用上述任一名稱。
