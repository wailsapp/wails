---
title: "カルーセル"
description: "カルーセルは、ドラッグ、矢印キー、またはボタンで横方向にスクロールできるスライドの列です。ループさせたり、縦方向に動かしたり、一度に複数のスライドを表示したりできます。"
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="カルーセル内にある「Mountains」というタイトルのカード。写真 1 / 4。両側に丸い前へボタンと丸い次へボタンがある" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="カルーセル内にある「Mountains」というタイトルのカード。写真 1 / 4。両側に丸い前へボタンと丸い次へボタンがある" width="830" height="280">
</figure>

## 例

上の画像を描画したコードです。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取れる場所であれば、どこにでも配置できます。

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

CarouselOptions は、カルーセルの直接の子要素を状態が保持されるスライドとして構成します。Bounds は、クリップされるスライドのビューポートを表します。標準の 32px のナビゲーションボタンは、その外側 16px の位置に配置されるため、周囲のレイアウトでは左右それぞれに 48px を確保してください。Gap のデフォルト値は 16 論理ピクセルです。スライドの FlexStyle.Basis は、ギャップを含むスロットのサイズを制御します。auto を指定するとビューポート全体を埋めます。Percent(50) を指定すると、2 枚のスライドが収まります。Index はゼロ起点のスナップ位置です。両端が範囲内に収まる場合、複数のスライドがまとめてスナップ位置を構成することがあります。ナビゲーションやサイズ変更によってスライドが移動しても、各スライドのウィジェットの状態は保持されます。マウスでドラッグした場合は、速度に基づいて収束するスプリングを使用します。ナビゲーションボタン、キー、および ScrollCarouselTo による移動は、ReducedMotion がローカルまたは UI に設定されていない限りアニメーションします。モーションを低減した場合は、ポインターの動きに追従し、即座に最終位置へ移動します。自動再生機能はありません。

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState は、現在のスナップインデックス、スナップ数、およびナビゲーションが可能かどうかを表します。複数のスライドが収まる場合、Count はスライド数より少なくなることがあります。Carousel の Change イベントは、選択されたスライドが変更された後にこの値を渡します。

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign は、スナップ位置におけるスライドの配置を制御します。ループしないカルーセルでは、どちらの端でもコンテンツが範囲内に収められるため、端に空の余白は生じません。

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel` を実行します。
