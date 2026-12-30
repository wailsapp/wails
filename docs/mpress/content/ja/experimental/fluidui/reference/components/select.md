---
title: "選択"
description: "選択コンポーネントは、選択された項目をボタンに表示し、ポップアップに選択肢の一覧を表示します。グループ、アイコン、キーボード検索をサポートします。"
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Banana が選択され、その下にポップアップが開いて Apple、チェック付きの Banana、Cherry、Grape が一覧表示されている選択コンポーネント" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Banana が選択され、その下にポップアップが開いて Apple、チェック付きの Banana、Cherry、Grape が一覧表示されている選択コンポーネント" width="436" height="312">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption は、Go に渡される値と表示ラベルを分離します。

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect は、有効な選択コンポーネントのリストを開きます。PopupBounds を使用すると、トリガーの下に配置するデフォルト位置を上書きできます。選択肢は高さ 32px の行で表示されます。

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect` を実行します。
