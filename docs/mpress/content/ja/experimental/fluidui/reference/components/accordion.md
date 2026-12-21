---
title: "アコーディオン"
description: "アコーディオンは、それぞれを開くと内容が表示される見出しを積み重ねたものです。一度に1つまたは複数のセクションを開くことができ、開いたセクションを再び閉じることもできます。"
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="開閉用の山形アイコンが付いた3つの質問のリスト。最初の配送に関する質問は開いて回答が表示され、残りの2つは閉じている" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="開閉用の山形アイコンが付いた3つの質問のリスト。最初の配送に関する質問は開いて回答が表示され、残りの2つは閉じている" width="828" height="298">
</figure>

## 例

上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func accordionExample() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}
```

## API

### NewAccordion

```go
func NewAccordion(props AccordionProps) Element
```

NewAccordion は、各トリガーの下に実際のコンテンツの子要素を構成します。閉じたコンテンツは保持されますが、レイアウト上のスペースは占有しません。

### AccordionProps

```go
type AccordionProps struct {
	Items                 []AccordionItem
	Values                []string
	Multiple, Collapsible bool
	OnChange              func([]string)
}
```

### AccordionItem

```go
type AccordionItem struct {
	Value, Title, Description string
	Disabled                  bool
	// Icons place Lucide icons beside the title; the disclosure chevron keeps its own slot.
	Icons    IconSlots
	Children []Element
}
```

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion` を実行します。
