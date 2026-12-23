---
title: "折りたたみ"
description: "折りたたみは、トリガーが押されると、1つのコンテンツ領域を表示または非表示にします。非表示の間も、入力済みのテキストなど、コンテンツの状態は保持されます。"
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="展開アイコンと「変更されたファイルを表示」というラベルが付いたアウトラインボタン。その下には、3つのファイル名からなる展開されたリストがある" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="展開アイコンと「変更されたファイルを表示」というラベルが付いたアウトラインボタン。その下には、3つのファイル名からなる展開されたリストがある" width="308" height="214">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible` を実行します。
