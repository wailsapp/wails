---
title: "通知"
description: "通知是一種訊息卡片，包含標題、說明和關閉控制項。其嚴重程度各有對應的色彩和符號，因此不會只依賴色彩來傳達資訊。"
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="三張堆疊的通知卡片：「更新已就緒」為資訊通知、「上傳完成」為成功通知，而「儲存空間即將用盡」為警告通知；每張卡片都有符號和關閉按鈕" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="三張堆疊的通知卡片：「更新已就緒」為資訊通知、「上傳完成」為成功通知，而「儲存空間即將用盡」為警告通知；每張卡片都有符號和關閉按鈕" width="644" height="390">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此類值的位置。

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification 是一種行內通知，用來說明某件事的結果，並包含表示嚴重程度的符號和可關閉通知的按鈕。與會持續顯示的 Alert 不同，它可以關閉。Dismiss 會將它從版面配置和命中測試中隱藏，並在一般的按鈕啟用流程中呼叫 OnDismiss 一次。

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps 定義通知所要表達的內容。Severity 可設為 ToneInfo（零值也會顯示為資訊）、ToneSuccess、ToneWarning，或用於錯誤的 ToneDestructive；它會以各自的色彩和符號呈現，因此不會只依賴色彩來傳達資訊。

### Tone

```go
type Tone string
```

Tone 是元件的具名色彩，獨立於其 Variant，例如 Success 徽章、Warning 警示、Purple 切換控制項或 Muted 文字。每種色調都有淺色值和深色值，並依目前啟用的主題選用。若要使用自訂色彩，請使用 Element.Color。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive 是主題的破壞性操作色彩，也就是每種外觀的淺色與深色模式中 Destructive 按鈕所使用的色彩；它適用於錯誤狀態，例如失敗工作項目的 StatusDot。Tones 不會列出它，因為 Variant Destructive 已能讓控制項呈現這種外觀。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted 是主題中較低調的文字色彩，每種外觀的淺色與深色模式都有對應值。它用於文字與排版，不提供可套用至控制項的強調色。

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

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification`，並使用上方任一名稱。
