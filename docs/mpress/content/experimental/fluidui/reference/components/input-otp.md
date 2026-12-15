---
title: "Input OTP"
description: "An input OTP collects a short code one character at a time in separate cells, with automatic focus movement and paste support. It tells you when the code is complete."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="Six code cells in two groups of three, the first three holding 4, 2 and 8, above the line Enter the six-digit code" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="Six code cells in two groups of three, the first three holding 4, 2 and 8, above the line Enter the six-digit code" width="415" height="147">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("code-status", "Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex("input-otp-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP("code", fluidui.InputOTPProps{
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
func NewInputOTP(id string, props InputOTPProps) Element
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

InputOTPOptions configures a single editable value displayed in fixed slots. MaxLength defaults to six rune slots. Groups partitions those slots; nil uses one group. Groups are separated by a minus, or just an 8px gap when hidden. Pattern uses Go regexp syntax and tests the entire proposed nonempty value; anchor custom expressions when a whole-value match is required. Empty values always remain valid. Nil/empty Pattern permits any characters. PasteTransformer runs before pattern validation, for example to remove a hyphen from a copied verification code. Input/clipboard/history methods use the OTP widget ID directly. Widget.Text is the value.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP`, with any name above.
