---
title: "狀態圓點"
description: "狀態圓點是用來表示某項目正在執行、狀況正常、執行失敗或離線的小型彩色圓點。由於僅靠顏色不足以傳達狀態，其 Label 會為螢幕閱讀器提供狀態名稱，並顯示為工具提示。"
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="四列內容，每列皆有一個彩色圓點和一個標籤：琥珀色圓點表示建置中，綠色表示測試通過，紅色表示部署失敗，灰色表示代理程式離線" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="四列內容，每列皆有一個彩色圓點和一個標籤：琥珀色圓點表示建置中，綠色表示測試通過，紅色表示部署失敗，灰色表示代理程式離線" width="191" height="191">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可將其放在視窗樹中任何接受此項目的位置。

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot 是一個8px 的圓形指示器，其顏色由 props.Tone 決定。它會在列中自行置中，位於其所說明的文字旁。使用 Into 可存取其\*StatusDot。

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps 用來設定 StatusDot。Tone 是其顏色：執行中的代理程式使用 ToneWarning 搭配 Pulse，閒置的代理程式使用 ToneSuccess，錯誤使用 ToneDestructive，離線則使用 ToneMuted。ToneNone 同樣是柔和色調。Label 說明圓點的含義，而圓點本身不會顯示它：它同時是無障礙名稱和工具提示。沒有 Label 的圓點是裝飾性元素。

### Tone

```go
type Tone string
```

Tone 是元件的具名顏色，與其 Variant 無關，例如 Success 徽章、Warning 警示、Purple 切換開關或 Muted 文字。每種色調都有淺色值和深色值，並依目前使用的主題選用。若要使用自訂顏色，請使用 Element.Color。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive 是主題的破壞性操作顏色，也就是 Destructive 按鈕在各個外觀之淺色與深色模式下使用的顏色；它適用於錯誤狀態，例如失敗工作項目的 StatusDot。Tones 不會列出此色調，因為 Destructive Variant 已能為控制項提供這種外觀。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted 是主題中較低調的文字顏色，在每個外觀中皆有淺色值與深色值。它適用於文字和排版，沒有可提供給控制項的強調色。

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot`。
