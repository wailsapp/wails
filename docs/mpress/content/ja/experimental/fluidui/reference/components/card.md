---
title: "カード"
description: "カードは、関連するコンテンツをまとめる境界線付きのパネルです。タイトル、説明、またはアクションがある場合は、細い区切り線の上にヘッダーが表示され、それ以外のすべての要素はその下に配置されます。"
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="「Team plan」というタイトル、右側の「Popular」バッジ、説明、価格、座席数に関する行、「Choose plan」ボタンを含むカード" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="「Team plan」というタイトル、右側の「Popular」バッジ、説明、価格、座席数に関する行、「Choose plan」ボタンを含むカード" width="588" height="324">
</figure>

## 例

これは、上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard はコンテナです。その子要素は、レイアウトと操作に関与します。

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps は、カードのヘッダーとコンテンツのレイアウトを制御します。

Title、Description、または Actions がある場合、カードにはヘッダーが表示されます。ヘッダーには、タイトル、その下に淡色で表示される説明、末尾のアクションが細い区切り線の上に配置されます。このとき Layout が nil なら、コンテンツは 16px のパディングと 8px の間隔を持つ縦一列に配置されます。ヘッダーがない場合は、24px のパディングと 16px の間隔を持つ縦一列に配置されます。レイアウトが指定されている場合は、その指定どおりに使用されます。

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard` を実行します。
