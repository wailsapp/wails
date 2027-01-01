---
title: "工具提示"
description: "工具提示是一段簡短的提示文字，當指標停留在控制項上或控制項取得鍵盤焦點時，會顯示在其旁邊。任何元素都能使用 WithTooltip 加上工具提示，並可透過 WithTooltipOptions 設定其側邊位置、對齊方式和寬度。"
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="一個「儲存」按鈕，其下方有一則靠左邊緣對齊的小提示，內容為「儲存文件 (Ctrl+S)」，旁邊是一個「分享」按鈕" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="一個「儲存」按鈕，其下方有一則靠左邊緣對齊的小提示，內容為「儲存文件 (Ctrl+S)」，旁邊是一個「分享」按鈕" width="313" height="151">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹狀結構中任何接受此類型的位置。

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip 會將工具提示新增至元素的根小工具。

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions 會設定 WithTooltip 的放置位置、延遲時間及游標懸停行為。

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions 控制已附加的工具提示。預設值與 Australis 相同：位於上方、置中、側邊位移為零，並啟用視區碰撞處理。測得的10px 箭頭尺寸會加到 SideOffset。起點／終點會依循觸發元素的文字方向。若 TooltipBounds 的寬度和高度明確設為正值，則會保留手動放置方式。

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming 設定 UI 中所有已附加的工具提示。OpenDelay 預設為零（與 Australis 相同）。NewUI 使用300ms 的 SkipDelay：工具提示關閉後，若在此時間間隔內將游標懸停於另一個觸發元素上，該工具提示會立即開啟。設為零會停用略過延遲。透過鍵盤取得焦點時一律立即開啟。負的持續時間視為零。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip`，並使用上方任一名稱。
