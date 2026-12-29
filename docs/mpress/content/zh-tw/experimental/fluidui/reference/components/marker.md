---
title: "標記"
description: "標記是聊天中帶有標籤的分隔線，例如日期標題或未讀訊息開始的位置。"
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="訊息上方有「今天」標記，下方有「未讀訊息」標記，並附註新活動從這裡開始" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="訊息上方有「今天」標記，下方有「未讀訊息」標記，並附註新活動從這裡開始" width="828" height="271">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何可接受此項目的位置。

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker`。
