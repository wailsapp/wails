---
title: "输入一次性密码"
description: "一次性密码输入框通过多个独立单元格逐字符收集短代码，支持自动移动焦点和粘贴，并会在代码输入完整时通知你。"
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="六个代码单元格，分为两组，每组三个；前三个分别包含4、2和8，其下方显示“输入六位代码”" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="六个代码单元格，分为两组，每组三个；前三个分别包含4、2和8，其下方显示“输入六位代码”" width="415" height="147">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该值的位置。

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

InputOTPOptions 配置一个显示在固定槽位中的可编辑值。MaxLength 默认为六个 rune 槽位。Groups 对这些槽位进行分组；nil 表示仅使用一组。各组之间以减号分隔；隐藏分隔符时，则仅保留8px 的间距。Pattern 使用 Go 正则表达式语法，并对整个拟议的非空值进行匹配；需要匹配完整值时，请为自定义表达式添加锚点。空值始终有效。Pattern 为 nil 或空时允许任意字符。PasteTransformer 在模式验证之前运行，例如可用于移除复制的验证码中的连字符。输入、剪贴板和历史记录方法直接使用 OTP 小部件 ID。Widget.Text 即为该值。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP`。
