---
title: "ボタン"
description: "ボタンは、ポインター、Enter、またはSpaceで押すとアクションを実行します。6種類のバリアントがあり、アイコンを付けることも、アイコンだけにすることもできます。"
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="7つのボタン：Default、Secondary、Outline、Ghost、Destructive、色付きテキストとして描画されたLink、薄く表示されたDisabled。その下にアイコン付きボタンの行があり、さらにボタンが押された回数を示す行があります" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="7つのボタン：Default、Secondary、Outline、Ghost、Destructive、色付きテキストとして描画されたLink、薄く表示されたDisabled。その下にアイコン付きボタンの行があり、さらにボタンが押された回数を示す行があります" width="772" height="270">
</figure>

## 例

これは、上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButtonは、textというラベルが付いたボタンです。ポインター、Enter、またはSpaceで押すとprops.OnClickを実行します。IconOnlyを指定した場合、textはツールチップになり、スクリーンリーダーが読み上げる名前にもなります。

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonPropsはアクションを構成します。Triggerはオーバーレイを開くか、折りたたみ可能な要素を切り替えます。CloseTargetはオーバーレイを閉じます。OnClickはアクティブ化後に実行されます。

### Variant

```go
type Variant string
```

Variantはコントロールの外観を選択します。ゼロ値はDefaultと同等です。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlotsは、コンポーネントのテキストの前後にLucideアイコンを配置します。コンポーネントにアイコンを配置する方法として推奨されます。アイコンには型付きのlucide.Icon値を使用し、コードのコンパイル時にチェックされます。Element.Icon(name)は文字列の名前から同じ処理を行い、NewIconは単独で表示されるアイコンを作成します。サイズ、間隔、状態ごとの色、無効時の不透明度はコンポーネントが管理します。アイコンだけを表示するコントロールでは、ButtonPropsまたはTogglePropsにIconOnlyを設定します。Optionsはアイコンの色やストロークを上書きしますが、ラベルの外観は変更しません。型付きアイコンには、Renderer.DrawIconと同様にGPU IconBackendが必要です。

ターミナルでこのAPIを確認するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton`を実行します。
