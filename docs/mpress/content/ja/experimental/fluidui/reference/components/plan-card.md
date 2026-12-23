---
title: "プランカード"
description: "プランカードには、エージェントが作業を開始する前に提案するプランが Markdown で表示されます。ヘッダーのメニューにはプランに対する操作がまとめられ、下部のボタンではプランの検討を続けるか、実行に進むかを選択できます。"
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="見出し、番号付きの3つの手順、ヘッダーのメニューボタン、「プランの検討を続ける」ボタンと「プランを実行」ボタンがあり、その下にステータス行が表示されたプランカード" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="見出し、番号付きの3つの手順、ヘッダーのメニューボタン、「プランの検討を続ける」ボタンと「プランを実行」ボタンがあり、その下にステータス行が表示されたプランカード" width="828" height="362">
</figure>

## 例

上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取れる場所であれば、どこにでも配置できます。

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard は、Markdown で記述されたプランを格納するカードです。ヘッダーには「プラン」バッジとタイトルが表示されます。タイトルにはプランの最初の見出しが使用され、その見出しは本文から除外されます。見出しがない場合は「提案されたプラン」と表示されます。20行または900文字を超える長いプランは、最初の10行だけが表示された折りたたみ状態で始まり、末尾がカードへ溶け込むようにフェードアウトします。その下にある「プランを展開」ボタンですべてを表示し、「プランを折りたたむ」ボタンで再度折りたためます。本文は選択してコピーでき、リンクや表は通常の MarkdownView と同様に機能します。Into を使用すると、その \*PlanCard にアクセスできます：

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps は PlanCard を設定します。Text は Markdown 形式のプランであり、たとえばエージェントが作業を開始する前に提案するプランを指定します。Actions はカードのヘッダーにある「⋯」メニューに、コピーなどのプランに対する操作を追加します。Buttons はカードの下部に配置され、「プランを実行」や「プランの検討を続ける」など、次に行う操作を示します。OnAction は、ユーザーが選択したメニュー項目またはボタンの Value を受け取ります。Expanded を指定すると、長いプランが展開された状態で始まります。

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction は、「プランを実行」など、PlanCard の下部に配置されるボタンです。Value は OnAction が受け取る値、Label はユーザーに表示されるテキストであり、どちらも必須です。Primary を指定すると、多くのユーザーが選ぶ操作を示すデフォルトボタンとして描画されます。

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard は、エージェントが提案するプランをタイムライン内のカードとして表します。カードにはタイトル、Markdown 形式のプラン、ユーザーが実行できる操作が含まれます。

#### メソッド

```go
func (p *PlanCard) Expanded() bool
```

Expanded は、プラン全体が表示されているかどうかを返します。短いプランは常に全体が表示されます。

```go
func (p *PlanCard) Long() bool
```

Long は、プランが折りたたみ可能な長さかどうかを返します。

```go
func (p *PlanCard) Root() *Widget
```

Root はカードを返します。

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded はプラン全体を表示するか、長いプランを先頭の数行に折りたたみます。

```go
func (p *PlanCard) SetText(text string)
```

SetText は、ストリーミング中のプランが増えていく場合や、改訂版のプランを受信した場合に、プランを置き換えます。プランが長くなると、ユーザーが展開していない限り折りたたまれます。

```go
func (p *PlanCard) Text() string
```

Text は、タイトルを含め、指定されたプランをそのまま返します。

```go
func (p *PlanCard) Title() string
```

Title は、プランのタイトル、つまり最初の見出しまたは「提案されたプラン」を返します。

ターミナルでこの API を確認するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard`を実行します。
