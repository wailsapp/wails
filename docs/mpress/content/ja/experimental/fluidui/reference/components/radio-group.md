---
title: "ラジオグループ"
description: "ラジオグループには複数の選択肢があり、そのうち必ず1つだけが選択されます。矢印キーで選択肢間を移動でき、個々の選択肢を無効にすることもできます。"
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="4つのラジオ選択肢（Starter（選択済み）、Pro、Team、淡色表示のEnterprise）と、その下にある「プラン：Starter」という行" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="4つのラジオ選択肢（Starter（選択済み）、Pro、Team、淡色表示のEnterprise）と、その下にある「プラン：Starter」という行" width="178" height="262">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。これは、ウィンドウのツリーが同じ型の値を受け取る任意の場所に配置できます。

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroupは、各選択肢にラジオコントロールと読みやすいラベルを付けます。グループの状態とキーボードナビゲーションには、既存のラジオ操作モデルが使用されます。

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choiceは、保持される選択グループ内の1つの値を表します。

ターミナルでこのAPIを参照するには、上記の任意の名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup`を実行します。
