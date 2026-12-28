---
title: "コンボボックス"
description: "コンボボックスは、ユーザーの入力に応じて候補が絞り込まれるリスト付きのテキスト入力です。長いリストに適しており、選択をクリアできます。"
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="「フレームワークを検索」というプレースホルダーが表示され、その下にリストが開いて Wails、Gio、Ebitengine、Fyne が表示されているコンボボックス" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="「フレームワークを検索」というプレースホルダーが表示され、その下にリストが開いて Wails、Gio、Ebitengine、Fyne が表示されているコンボボックス" width="487" height="315">
</figure>

## 例

これは上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーでこれを受け付ける任意の場所に配置できます。

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions は、編集可能な単一選択コンボボックスを設定します。Selected は確定済みの Value であるのに対し、Query は編集可能なラベルです。生成される ID+"::input" では、通常のテキスト選択、編集履歴、クリップボードを利用できます。Add の後は Selected や Query に直接代入せず、セッターを使用してください。

フィルタリングでは選択肢の順序が維持され、ラベルおよび Keywords に対して大文字と小文字を区別しない部分文字列一致が使用されます。Filter を使用すると、ロケールを考慮した照合や別のポリシーを指定できます。このデフォルト動作は Intl.Collator のロケール規則を再現するものではありません。MaxHeight はスクロール可能なリストの高さを制限します（デフォルトは論理ピクセル単位で 348）。AutoHighlight は入力中に最初の有効な結果を選択します。無効の場合、矢印キーまたはポインターの移動によってのみ結果がハイライトされます。デフォルトでは、ナビゲーションは末尾から先頭へ、または先頭から末尾へ循環します。

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption は単一の選択肢です。Value は空でない一意の値でなければなりません。Text のデフォルト値は Value です。無効な選択肢も表示されたままですが、選択することはできません。

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection は、確定済みの選択内容を表す不変のスナップショットです。クリア後は両方のフィールドが空になります。ハイライトされた結果は選択済みとは見なされません。

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox は、キーボードフォーカスを入力欄に維持したまま、入力欄にアンカーされたリストを開きます。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox` を実行します。
