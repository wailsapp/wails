---
title: "欄位"
description: "欄位會將控制項與其標籤、說明及驗證訊息組合在一起，並明確標示必填控制項。"
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="三個欄位：Email 欄位有必填星號、輸入框及其下方的說明；Username 欄位有紅色外框的輸入框及其下方的紅色訊息；Notifications 欄位的標籤旁有一個開關" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="三個欄位：Email 欄位有必填星號、輸入框及其下方的說明；Username 欄位有紅色外框的輸入框及其下方的紅色訊息；Notifications 欄位的標籤旁有一個開關" width="532" height="411">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹狀結構中任何接受此類項目的位置。

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField 會為控制項加上標籤，並將說明與驗證訊息置於其下方，同時建立輔助技術所需的關聯。按下標籤會讓控制項取得焦點。非空白的 Error 會將控制項標示為無效並顯示訊息；Required 會在標籤上加上星號，並預留訊息空間，因此訊息出現時版面配置不會移動。Horizontal 會將標籤置於控制項旁邊。

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps 會將可見的標籤、說明及驗證訊息與控制項建立關聯。Required 會明確顯示，而不是只用顏色表示。

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError 會使用佈景主題的破壞性操作色彩建立驗證訊息，並在訊息為空白時將其隱藏。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField`，並使用上述任一名稱。
