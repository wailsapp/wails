---
title: "提示輸入框"
description: "提示輸入框是用來與代理程式聊天的輸入編輯器。它會隨使用者輸入而增高，可包含用於顯示提示或選擇模型的頁尾；代理程式工作時，「傳送」按鈕會變成「停止」。"
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="一個多行提示輸入框，預留位置文字為「請助理變更某些內容」，底部有提示和「傳送」按鈕，下方另有狀態列" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="一個多行提示輸入框，預留位置文字為「請助理變更某些內容」，底部有提示和「傳送」按鈕，下方另有狀態列" width="828" height="237">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受此項目的位置。

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput 是聊天輸入編輯器：一個帶框線並會隨文字增高的欄位，下方是一列 Footer 元素和「傳送」按鈕；Busy 時則顯示「停止」。BindValue 會像繫結 Textarea 一樣繫結欄位文字，BindEnabled 則啟用整個輸入編輯器。使用 Into 取得其\*PromptInput：

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps 用來設定 PromptInput，也就是與代理程式聊天的輸入編輯器。Value 是初始草稿，Placeholder 會在欄位空白時顯示。SubmitLabel 和 StopLabel 指定按鈕名稱，預設分別為「傳送」和「停止」。MinRows 和 MaxRows 限制欄位高度，預設分別為2行和10行：欄位會隨輸入內容增高，達到上限後便會捲動。

按 Enter 會送出，按 Shift+Enter 則會換行。送出時必須有非空白字元的文字、輸入編輯器不得處於 Busy 狀態或停用狀態，且不得正在進行輸入法組字；因此，用於確認組字的 Enter 只會確認該組字。送出時欄位會清空，OnSubmit 會收到移除前後空白字元的文字。Busy 期間，「傳送」按鈕會換成「停止」，按下後會呼叫 OnStop；此時仍可編輯草稿。每次文字變更都會呼叫 OnChange，包括送出時清空欄位。Footer 是按鈕左側的一列元素，可用於顯示提示或模型選擇器。

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput 等同於依序呼叫 NewPromptInput 和 AddTree。

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput 是具有「傳送」和「停止」按鈕的多行輸入編輯器。它使用工具組的 textarea 進行編輯，因此文字選取、剪貼簿、復原和輸入法的運作方式與任何文字欄位相同。

#### 方法

```go
func (p *PromptInput) Busy() bool
```

Busy 會回報代理程式是否正在工作，據此顯示「停止」而非「傳送」。

```go
func (p *PromptInput) Focus() error
```

Focus 會將鍵盤焦點置於欄位中；除非欄位原本已有鍵盤焦點，否則插入點會位於草稿末尾。

```go
func (p *PromptInput) Root() *Widget
```

Root 會傳回輸入編輯器的框架。

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy 會在代理程式工作時顯示「停止」而非「傳送」，並可切換回原狀。若鍵盤焦點位於即將消失的按鈕上，焦點會移至「停止」按鈕；切換回去時則移回欄位。

```go
func (p *PromptInput) SetValue(value string)
```

SetValue 會取代草稿，並將插入點置於末尾。系統會呼叫 OnChange，並更新已繫結的 Ref。

```go
func (p *PromptInput) Submit() bool
```

Submit 的作用與 Enter 相同：除非輸入編輯器處於 Busy 狀態、已停用或內容為空，否則它會清空欄位，並以移除前後空白字元的文字呼叫 OnSubmit。它會回報是否已送出。

```go
func (p *PromptInput) Value() string
```

Value 會傳回輸入時的原始草稿，包括前後空白字元。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput`，並使用上述任一名稱。
