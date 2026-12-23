---
title: "スクロール領域"
description: "スクロール領域は、ボックスより大きいコンテンツに、スクロールバー、ホイール、タッチ、キーボードでスクロールできるビューポートを提供します。スクロールオフセットを通知し、スクロール先を指定できます。"
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="2.30.0 から下へ続くバージョン一覧を表示する枠線付きのボックス。ボックス下端で一覧が途切れ、スクロールバーがあり、その下に一覧をスクロールするよう促す行がある" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="2.30.0 から下へ続くバージョン一覧を表示する枠線付きのボックス。ボックス下端で一覧が途切れ、スクロールバーがあり、その下に一覧をスクロールするよう促す行がある" width="828" height="345">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウのツリーでこの型を受け取る任意の場所に配置できます。

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea は 300x200 のビューポートから開始します。サイズの指定には WithBounds/WithFlex を使用します。保持されている子要素によってコンテンツの寸法が決まる場合は、その寸法を省略できます。

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset は、コンテンツの論理ピクセル単位で表されます。

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions は ScrollAreaKind を設定します。Nil を指定すると、滑らかな動きと自動的な弾性効果が選択されます。Instant を指定すると、動きを抑えるためにスプリング／イージングアニメーションも無効になりますが、直接のプル操作と明示的な更新ホールドは引き続き利用できます。

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea` を実行します。
