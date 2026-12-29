---
title: "懸停卡片"
description: "當指標停留在連結或名稱上時，懸停卡片會預覽其指向的內容；指標離開時，卡片便會關閉。它用於顯示使用者可以略過的額外詳細資訊。"
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="一行「發布者」文字和一個「@wails」連結，連結下方開啟了一張標題為「Wails 團隊」並附有簡短說明的卡片" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="一行「發布者」文字和一個「@wails」連結，連結下方開啟了一張標題為「Wails 團隊」並附有簡短說明的卡片" width="399" height="230">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此類值的位置。

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions 會將非模態預覽附加至現有的小工具。延遲設為 nil 時，會使用 Radix 預設的700毫秒開啟延遲和300毫秒關閉延遲；指向零值的指標則表示立即執行。SideOffset 設為 nil 時為4像素。Side 和 Align 預設為底部／置中。Bounds.W 預設為256像素，而 Bounds.H 由內容決定。Parent 預設為錨點的父項，因此會保留模態所有權，同時讓卡片本身不受祖先項目的裁切限制。Text／Content 會組成可選取的標題／本文。也支援任意子小工具，但和 Radix HoverCard 一樣，這些小工具不會納入依序按 Tab 鍵的導覽順序。

Manual 適用於由使用者主動要求顯示的卡片：錨點上的指標和焦點不會觸發任何動作，卡片會透過 OpenHoverCard 和 CloseHoverCard 開啟與關閉。卡片仍為非模態，因此在卡片外按下或按 Escape 仍會將其關閉，而且按下動作會繼續傳遞至其落點。AlignOffset 會沿著錨點的邊緣移動卡片。

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard 會立即開啟卡片，且不會移動焦點或中斷指標手勢。若要套用已設定的延遲，請使用指標／焦點事件和 StepHoverCards。

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard 會立即關閉卡片。靜止不動的指標或焦點不會重新開啟已關閉的預覽；離開錨點再重新進入後，才會開始新的延遲。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard`，並使用上方任一名稱。
