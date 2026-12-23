---
title: "ポップオーバー"
description: "ポップオーバーは、ボタンの横に開き、短いフォームなどの少量のインタラクティブなコンテンツを表示する小さなパネルです。モーダルではないため、別の場所をクリックするか Escape キーを押すと閉じます。"
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Dimensions ボタンの下に開いたポップオーバー。見出しは Dimensions で、控えめなヒントと幅および高さを入力するための2つの入力欄があります" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Dimensions ボタンの下に開いたポップオーバー。見出しは Dimensions で、控えめなヒントと幅および高さを入力するための2つの入力欄があります" width="473" height="351">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover は Options.AnchorID に固定されるパネルで、Trigger にその名前を指定したボタンによって開きます。Title または Description がある場合、通常の子要素はその下に 12px の間隔で縦に配置されます。Bounds で配置した子要素は、パネルの隅を基準に測定された位置を維持します。

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions は、既存のアンカーを基準にポップアップを配置します。オプションをゼロ値のままにすると、手動指定の Bounds が維持されます。Side/Align のデフォルトは bottom/center で、SideOffset が nil の場合は 4 論理ピクセルが使用されます。ゼロへのポインターを指定すると間隔がなくなります。start/end はアンカーのテキスト方向に従います。Bounds.W のデフォルトは 288 で、自動設定される高さには、子要素と 17px の下部パディングが収まります。Flex の寸法でこれらのサイズを上書きできます。Parent のデフォルトはアンカーの親です。配置は祖先要素のスクロールクリップの外側にも及びます。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay はダイアログまたはポップオーバーを表示し、OpenChange を発行して、最初の有効な子要素にフォーカスを移します。閉じると、以前のフォーカスが復元されます。ダイアログ内ではキーボードフォーカスが外に移動しません。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay は、その下にあるコントロールをアクティブ化せずに、オーバーレイと、その中にネストされたすべてのオーバーレイおよび選択コントロールを閉じます。

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover` を実行します。
