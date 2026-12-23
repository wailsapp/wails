---
title: "計畫卡片"
description: "計畫卡片會在代理程式開始工作前，以 Markdown 顯示其提出的計畫。標頭中的選單包含可對計畫執行的操作，底部的按鈕則讓使用者繼續規劃或直接執行。"
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="一張計畫卡片，包含標題、三個編號步驟、標頭中的選單按鈕，以及「繼續規劃」和「執行計畫」按鈕，下方另有一行狀態資訊" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="一張計畫卡片，包含標題、三個編號步驟、標頭中的選單按鈕，以及「繼續規劃」和「執行計畫」按鈕，下方另有一行狀態資訊" width="828" height="362">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹狀結構中任何接受此項目的位置。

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

NewPlanCard 是一張包含 Markdown 格式計畫的卡片。其標頭由「計畫」徽章和標題組成：若計畫有標題，便採用第一個標題，並從內文中省略該標題；否則顯示「建議的計畫」。當計畫超過20行或900個字元時，初始會收合為前十行，內容以漸隱方式融入卡片，並在下方顯示「展開計畫」按鈕以顯示完整內容，以及「收合計畫」按鈕以再次收合。內文可供選取與複製，其中的連結和表格也和任何 MarkdownView 中的一樣可正常使用。使用 Into 存取其\*PlanCard：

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

PlanCardProps 用於設定 PlanCard。Text 是 Markdown 格式的計畫，例如代理程式在開始工作前提出的計畫。Actions 會填入卡片標頭中的「⋯」選單，供使用者對計畫執行複製等操作。Buttons 位於卡片底部，供使用者選擇下一步，例如「執行計畫」和「繼續規劃」。OnAction 會接收使用者所選選單項目或按鈕的 Value。Expanded 會讓較長的計畫初始即為展開狀態。

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction 是 PlanCard 底部的按鈕，例如「執行計畫」。Value 是 OnAction 接收的值，Label 則是使用者看到的文字；兩者皆為必填。Primary 會將其顯示為預設按鈕，用於多數人會採取的操作。

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard 是代理程式提出的計畫，以卡片形式顯示在其時間軸中，其中包含標題、Markdown 格式的計畫，以及使用者可對計畫執行的操作。

#### 方法

```go
func (p *PlanCard) Expanded() bool
```

Expanded 會回報是否顯示完整計畫。較短的計畫一律完整顯示。

```go
func (p *PlanCard) Long() bool
```

Long 會回報計畫是否長到足以收合。

```go
func (p *PlanCard) Root() *Widget
```

Root 會傳回卡片。

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded 會顯示完整計畫，或將較長的計畫收合為開頭數行。

```go
func (p *PlanCard) SetText(text string)
```

SetText 會在串流計畫逐漸增長或修訂版送達時取代計畫。計畫變長後會自動收合，除非使用者已將其展開。

```go
func (p *PlanCard) Text() string
```

Text 會傳回原樣提供的計畫，包括標題。

```go
func (p *PlanCard) Title() string
```

Title 會傳回計畫的標題，也就是第一個標題；若沒有，則傳回「建議的計畫」。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard`，並使用上述任一名稱。
