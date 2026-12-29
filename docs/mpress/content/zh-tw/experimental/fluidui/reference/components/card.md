---
title: "卡片"
description: "卡片是用來將相關內容分組的帶框面板。設定標題、說明或操作後，卡片會顯示位於細分隔線上方的頁首，其餘內容則置於下方。"
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="一張標題為「團隊方案」的卡片，右側有「熱門」徽章，並包含說明、價格、席位相關文字和「選擇方案」按鈕" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="一張標題為「團隊方案」的卡片，右側有「熱門」徽章，並包含說明、價格、席位相關文字和「選擇方案」按鈕" width="588" height="324">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹中任何接受此類項目的位置。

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

NewCard 是容器：其子項目會參與版面配置和互動。

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps 控制卡片的頁首與內容配置。

設定 Title、Description 或 Actions 後，卡片會顯示頁首：標題、位於其下方的淡色說明文字，以及位於末端的操作；頁首下方有一條細分隔線。此時若 Layout 為 nil，內容會以直欄配置，內距為16px、間距為8px；若沒有頁首，內容同樣以直欄配置，但內距為24px、間距為16px。若提供版面配置，則會原樣使用。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard`，並使用上方任一名稱。
