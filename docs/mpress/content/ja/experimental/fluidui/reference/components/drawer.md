---
title: "ドロワー"
description: "ドロワーは下端からせり上がり、複数のサイズにスナップするシートです。ユーザーはハンドルをドラッグするか、ハンドル上で矢印キーを使用して、ドロワーの高さを変更できます。"
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="暗く表示されたウィンドウの下部に開いているドロワー。ドラッグハンドル、「Daily move goal」というタイトル、説明、スライダー、Done ボタンがあり、ハンドルの上には小さなツールチップが表示されている" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="暗く表示されたウィンドウの下部に開いているドロワー。ドラッグハンドル、「Daily move goal」というタイトル、説明、スライダー、Done ボタンがあり、ハンドルの上には小さなツールチップが表示されている" width="840" height="380">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer は、複数のサイズにスナップし、グリップでドラッグできるシートです。Options.ID は id に置き換えられます。Into を使用すると、その \*Drawer にアクセスできます。

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions は、キーボードで操作できるドラッグハンドル、独立してスクロールする Content、固定された Footer を備えたモーダル Sheet を構成します。Side のデフォルトは bottom です。SnapPoints は、ビューポートの該当する軸に対する (0,1] の範囲内の割合を昇順で指定します。省略した場合は、50% と 85% がデフォルトになります。InitialSnap は 0 から始まるインデックスです。AnimationDuration を指定すると、UI.Update のクロックを使用してスナップ間をイージングします。0 の場合は変更を即時に適用します。開閉には既存のモーダルライフサイクルを使用します。

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer は、状態を保持する Sheet コントローラーです。Root は通常のボタンの Trigger または CloseTarget にできます。ドラッグは HandleID に限定されるため、コンテンツのスクロールや編集によってドロワー操作が開始されることはありません。

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay はダイアログまたはポップオーバーを表示し、OpenChange を発行して、最初の有効な子要素にフォーカスを移します。閉じると、以前のフォーカスが復元されます。ダイアログ内ではキーボードフォーカスが循環します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer` を実行します。
