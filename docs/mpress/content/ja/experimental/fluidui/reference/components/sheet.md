---
title: "シート"
description: "シートは、設定などの補助的なタスクに使用するために、ページを背後に残したままウィンドウの端からスライドして表示されるパネルです。モーダルとして動作し、Escape キー、閉じるボタン、または外側のクリックで閉じます。"
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="暗く表示されたウィンドウの上に、右端から開いた「設定」というタイトルのシートがあり、説明、表示名の入力欄、オンになっている「メール通知」スイッチ、「変更を保存」ボタンが表示されている" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="暗く表示されたウィンドウの上に、右端から開いた「設定」というタイトルのシートがあり、説明、表示名の入力欄、オンになっている「メール通知」スイッチ、「変更を保存」ボタンが表示されている" width="475" height="475">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet は、ウィンドウの端からスライドして表示されるパネルです。通常の子要素は、タイトルと説明の下に 16px の間隔で積み重ねられ、利用可能な領域より高くなるとスクロールします。最後の子要素がボタンの行である場合、または FooterID で指定された子要素は、下端のフッターになります。コンテンツを独自に配置するには、スクロール領域を Options.ContentID として指定します。子要素を正確な位置に配置するには、Bounds を指定します。

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions は、ビューポートに固定されたモーダルパネルを制御します。Side のデフォルトは右です。Extent は、任意指定の幅（左／右）または高さ（上／下）です。ゼロの場合、shadcn のレスポンシブなサイド幅、または横方向のシートのコンテンツの高さが使用されます。FooterID には、直接の FlexKind 子要素を任意で指定できます。その子要素は 8px の間隔で縦に配置され、フッターとシートの端との間隔は 16px に保たれます。Text と Content でタイトルと説明を指定します。カスタムヘッダーの子要素を使用する場合は、これらを省略します。通常の子要素の座標は、単一の境界線の内側から始まります。

### SheetSide

```go
type SheetSide string
```

SheetSide は、シートを固定するビューポートの端を表します。

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay はダイアログまたはポップオーバーを表示し、OpenChange を発行して、最初の有効な子要素にフォーカスを移します。閉じると、以前のフォーカスが復元されます。ダイアログ内では、キーボードフォーカスがその内部に制限されます。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay は、下にあるコントロールをアクティブ化せずに、オーバーレイと、その中にネストされたオーバーレイおよびセレクトを閉じます。

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet` を実行します。
