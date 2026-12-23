---
title: "OTP 入力"
description: "OTP 入力は、短いコードを 1 文字ずつ別々のセルで受け取ります。フォーカスは自動的に移動し、貼り付けにも対応します。コードが完成すると通知します。"
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="「Enter the six-digit code」という行の上に、三つずつ二組に分かれた六つのコード入力セルが並び、最初の三つには 4、2、8 が入っています" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="「Enter the six-digit code」という行の上に、三つずつ二組に分かれた六つのコード入力セルが並び、最初の三つには 4、2、8 が入っています" width="415" height="147">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウのツリーが同じ型の値を受け取る任意の場所に配置できます。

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

InputOTPOptions は、固定のスロットに表示される単一の編集可能な値を設定します。MaxLength の既定値は、六つの rune スロットです。Groups はそれらのスロットを分割します。nil の場合は一つのグループを使います。グループ間はマイナス記号で区切られ、非表示にした場合は 8px の間隔だけになります。Pattern は Go の regexp 構文を使い、入力しようとしている空でない値の全体を検証します。値全体との一致が必要な場合は、独自の式にアンカーを付けてください。空の値は常に有効なままです。nil または空の Pattern は、任意の文字を許可します。PasteTransformer はパターンの検証より前に実行され、たとえばコピーした確認コードからハイフンを取り除くのに使えます。入力、クリップボード、履歴に関するメソッドは、OTP ウィジェットの ID を直接使います。Widget.Text が値です。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP` を実行します。
