---
title: "ネイティブ選択"
description: "ネイティブセレクトは、単純な選択肢のリストを受け取り、プラットフォームのセレクトと同様に動作するドロップダウンです。オペレーティングシステムではなく、ウィンドウの他の部分とともに GPU で描画されるメニューです。"
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="「言語を選択」というプレースホルダーと山形アイコンを備え、その上に「言語を選んでください」という行があるドロップダウンボックス" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="「言語を選択」というプレースホルダーと山形アイコンを備え、その上に「言語を選んでください」という行があるドロップダウンボックス" width="420" height="147">
</figure>

## 例

上の画像を描画したコードです。`Element` を返すため、ウィンドウツリーがこれを受け取る任意の場所に配置できます。

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps は、ネイティブ GPU メニューを通じて、プラットフォーム形式の選択セマンティクスを提供します。オペレーティングシステムが所有するポップアップでも、HTML の select でもありません。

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

ターミナルでこの API を確認するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect` を実行します。
