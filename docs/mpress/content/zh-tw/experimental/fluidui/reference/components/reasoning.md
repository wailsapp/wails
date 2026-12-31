---
title: "推理"
description: "推理列會顯示模型在回答前的思考內容。它可以收合；模型仍在思考時，會顯示「思考中」並呈現微光動畫。"
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="兩個推理列：一個展開的「思考結果」列，包含兩段 Markdown；以及一個仍在執行的「思考中」列" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="兩個推理列：一個展開的「思考結果」列，包含兩段 Markdown；以及一個仍在執行的「思考中」列" width="796" height="249">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此項目的位置。

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning 是代理程式時間軸中用來顯示模型推理的列。收合時只顯示一行：腦部圖示；Active 時顯示「思考中」並呈現微光動畫，完成後則顯示「思考結果」；接著以低調色彩的純文字顯示推理開頭，並截短以配合可用空間；最後是 V 形箭頭。使用指標、Enter 或 Space 可將其展開，在標籤下方以低調色彩的 Markdown 顯示推理內容。較長的推理超出限定高度後可以捲動；當它處於 Active 且已展開時，會讓最新文字保持在可視範圍內，但讀者已向上捲動閱讀時除外。BindOpen 可將它展開或收合。使用 Into 可存取其\*Reasoning：

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps 用來設定 Reasoning 列。Text 是模型以 Markdown 表示的推理內容。Active 表示模型仍在思考：此列會顯示「思考中」並呈現微光動畫；不再處於 Active 時，則顯示「思考結果」。Open 會讓它一開始就處於展開狀態。使用者展開或收合它時，會呼叫 OnOpenChange。

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning 是代理程式時間軸中的模型思考內容：平時以低調的一行顯示，展開後可查看完整內容。

#### 方法

```go
func (c *Reasoning) Active() bool
```

Active 會回報模型是否仍在思考。

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText 會在模型串流推理時，將增量內容加入推理結尾。

```go
func (c *Reasoning) Open() bool
```

Open 會回報此列是否顯示完整推理內容。

```go
func (c *Reasoning) Root() *Widget
```

Root 會傳回此列的可收合小工具。

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive 用來設定模型是否仍在思考：顯示「思考中」並呈現微光動畫，或顯示「思考結果」。非 Active 的列不會要求任何畫面更新。

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen 會像使用者操作一樣展開或收合此列，因此會呼叫 OnOpenChange。

```go
func (c *Reasoning) SetText(text string)
```

SetText 會取代推理內容。

```go
func (c *Reasoning) Text() string
```

Text 會傳回 Markdown 格式的推理內容。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning`。
