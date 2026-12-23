---
title: "訊息撰寫器"
description: "訊息撰寫器是供使用者輸入訊息的方塊。按 Enter 會傳送，按 Shift+Enter 會換行，並且可顯示提示、忙碌狀態和停用狀態。它不保留歷史記錄，也不啟動任何傳輸。"
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="一個預留位置文字為「撰寫回覆」的訊息方塊，包含 Enter 和 Shift+Enter 的操作提示與「傳送」按鈕，下方另有狀態列" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="一個預留位置文字為「撰寫回覆」的訊息方塊，包含 Enter 和 Shift+Enter 的操作提示與「傳送」按鈕，下方另有狀態列" width="828" height="236">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此類值的位置。

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer 會建立訊息撰寫器。產生的 ID 分別為「\<id>::input」、「\<id>::submit」和「\<id>::hint」。使用 Into 可存取其\*Composer。

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps 用於設定多行訊息撰寫器。Value 是初始草稿。Disabled 會停用編輯和提交；Busy 會讓草稿維持可編輯狀態，但停用提交，並將提交動作標示為忙碌。

按 Enter 會提交，按 Shift+Enter 會插入換行；OnKey 可在這些預設行為生效前攔截其他按鍵。OnSubmit 會接收移除前後空白的草稿，若訊息撰寫器為空或無法使用，則不會呼叫 OnSubmit。此元件不會清除草稿，也不會啟動任何傳輸。

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer`。
