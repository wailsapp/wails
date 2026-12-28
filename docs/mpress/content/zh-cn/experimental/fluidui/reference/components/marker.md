---
title: "标记线"
description: "标记线是聊天中带有标签的分隔线，例如日期标题或未读消息开始的位置。"
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="一条消息上方有“今天”标记线，下方有“未读消息”标记线，并注明新动态从这里开始" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="一条消息上方有“今天”标记线，下方有“未读消息”标记线，并注明新动态从这里开始" width="828" height="271">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型值的位置。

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

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker`。
