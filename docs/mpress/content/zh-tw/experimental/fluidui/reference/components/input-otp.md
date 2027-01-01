---
title: "輸入一次性密碼"
description: "一次性密碼輸入元件會在分開的儲存格中逐字元收集短代碼，並支援自動移動焦點與貼上操作。代碼輸入完成時，它會通知您。"
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="六個代碼儲存格分成兩組，每組三個；前三個分別包含4、2和8，位於「輸入六位數代碼」文字上方" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="六個代碼儲存格分成兩組，每組三個；前三個分別包含4、2和8，位於「輸入六位數代碼」文字上方" width="415" height="147">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此類值的位置。

```go
func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP(fluidui.InputOTPProps{
			Value: "428",
			Options: fluidui.InputOTPOptions{
				Groups:     []int{3, 3},
				Pattern:    fluidui.OTPDigits,
				OnComplete: func(code string) { status.Widget.Text = "Code " + code + " entered" },
			},
		}),
		status)
}
```

## API

### NewInputOTP

```go
func NewInputOTP(props InputOTPProps) Element
```

### InputOTPProps

```go
type InputOTPProps struct {
	Value              string
	Options            InputOTPOptions
	Disabled, Invalid  bool
	OnChange, OnCommit func(string)
}
```

### InputOTPOptions

```go
type InputOTPOptions struct {
	MaxLength        int
	Groups           []int
	HideSeparators   bool
	Pattern          string
	PasteTransformer func(string) string
	OnComplete       func(string)
	// contains filtered or unexported fields
}
```

InputOTPOptions 會設定顯示於固定欄位中的單一可編輯值。MaxLength 預設為六個 rune 欄位。Groups 會將這些欄位分組；nil 表示使用單一群組。各群組以減號分隔；若隱藏分隔符號，則只留8px 的間距。Pattern 使用 Go 的 regexp 語法，並測試整個擬議的非空值；需要比對完整值時，請為自訂運算式加上錨點。空值一律有效。Pattern 為 nil 或空值時，允許任何字元。PasteTransformer 會在模式驗證前執行，例如可用來移除複製之驗證碼中的連字號。輸入、剪貼簿和歷程記錄方法會直接使用 OTP 小工具 ID。Widget.Text 即為該值。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP`，並使用上方任一名稱。
