---
title: "ツールチップ"
description: "ツールチップは、ポインターをコントロール上に置いたとき、またはコントロールがキーボードフォーカスを得たときに、その横に表示される短いヒントです。WithTooltip を使うと任意の要素に追加でき、WithTooltipOptions で表示する側、配置、幅を設定できます。"
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="「共有」ボタンの横にある「保存」ボタンと、その下に左端を揃えて表示された「ドキュメントを保存 (Ctrl+S)」という短いヒント" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="「共有」ボタンの横にある「保存」ボタンと、その下に左端を揃えて表示された「ドキュメントを保存 (Ctrl+S)」という短いヒント" width="313" height="151">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返し、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip は、要素のルートウィジェットにツールチップを追加します。

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions は、WithTooltip の配置、遅延、ホバー時の動作を設定します。

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions は、関連付けられたツールチップを制御します。デフォルトは Australis と同じで、上側、中央揃え、側面オフセット 0、ビューポートとの衝突回避が有効です。測定された 10px の矢印幅が SideOffset に加算されます。先頭／末尾は、トリガーのテキスト方向に従います。TooltipBounds の幅と高さを明示的に正の値にすると、手動配置が維持されます。

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming は、UI に関連付けられたすべてのツールチップを設定します。OpenDelay のデフォルトは 0（Australis）です。NewUI では 300ms の SkipDelay が使用されます。ツールチップが閉じた後、この時間内に別のトリガーにホバーすると、そのツールチップが即座に開きます。0 にするとスキップが無効になります。キーボードフォーカスでは常に即座に開きます。負の期間は 0 として扱われます。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip` を実行します。
