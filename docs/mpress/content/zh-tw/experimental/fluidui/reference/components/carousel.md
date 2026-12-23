---
title: "輪播"
description: "輪播是由一列投影片組成，可透過拖曳、方向鍵或按鈕橫向捲動。它可以循環播放、垂直執行，或一次顯示多張投影片。"
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="輪播中的一張標題為「山脈」的卡片，顯示第 1 張照片，共 4 張，卡片兩側分別有圓形的上一張與下一張箭頭按鈕" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="輪播中的一張標題為「山脈」的卡片，顯示第 1 張照片，共 4 張，卡片兩側分別有圓形的上一張與下一張箭頭按鈕" width="830" height="280">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此類型的位置。

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions 將輪播的直接子元素設定為保留狀態的投影片。Bounds 描述經裁切的投影片檢視區。標準的32px 導覽按鈕位於其外側16px 處；請在周圍版面配置的兩側各預留48px。Gap 預設為16個邏輯像素。投影片的 FlexStyle.Basis 控制其槽位大小（包含間距）；auto 會填滿檢視區。Percent(50) 可容納兩張投影片。Index 是從零開始的貼齊位置；在受限的兩端，一個位置可能會包含多張投影片。當導覽或調整大小使投影片移動時，投影片會保留其小工具狀態。滑鼠拖曳使用彈簧效果，並根據速度決定最終停駐位置。除非在本機或 UI 上設定 ReducedMotion，否則導覽按鈕、按鍵和 ScrollCarouselTo 都會以動畫方式移動。啟用減少動態效果後，輪播會跟隨指標移動並立即停駐。不提供自動播放。

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState 描述目前的貼齊索引、貼齊位置數量，以及導覽是否可用。當一次可容納多張投影片時，Count 可能少於投影片數量。所選投影片變更後，輪播的 Change 事件會攜帶此值。

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign 控制投影片在其貼齊點的位置。在任一端，非循環輪播都會將內容限制在範圍內，因此末端不會出現空白間距。

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel`，並使用上方任一名稱。
