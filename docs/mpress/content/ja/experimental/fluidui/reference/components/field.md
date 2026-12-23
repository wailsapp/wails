---
title: "フィールド"
description: "フィールドは、コントロールをラベル、説明、検証メッセージとグループ化し、必須コントロールであることを明示します。"
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="3つのフィールド：必須を示すアスタリスク、入力欄、その下の説明で構成された「メールアドレス」；赤い枠線の入力欄とその下の赤いメッセージで構成された「ユーザー名」；ラベルの横にスイッチがある「通知」" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="3つのフィールド：必須を示すアスタリスク、入力欄、その下の説明で構成された「メールアドレス」；赤い枠線の入力欄とその下の赤いメッセージで構成された「ユーザー名」；ラベルの横にスイッチがある「通知」" width="532" height="411">
</figure>

## 例

上の画像は次のコードで描画されています。このコードは`Element`を返し、ウィンドウツリー内の対応する任意の場所に配置できます。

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

NewFieldはコントロールにラベルを付け、その下に説明と検証メッセージを配置し、支援技術で関連付けて利用できるようにします。ラベルを押すと、コントロールにフォーカスが移ります。Errorが空でない場合、コントロールを無効としてマークしてメッセージを表示します。Requiredはラベルにアスタリスクを追加し、メッセージ用の領域を確保するため、メッセージが表示されてもレイアウトは移動しません。Horizontalはラベルをコントロールの横に配置します。

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldPropsは、表示されるラベル、説明、検証メッセージをコントロールに関連付けます。必須であることは、色だけに頼らず明示的に表示されます。

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldErrorは、テーマの破壊的操作を示す色で検証メッセージを作成し、メッセージが空の間は非表示にします。

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField`を実行します。
