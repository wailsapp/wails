---
title: "キーボードのキー"
description: "Kbd はキーキャップを描画し、ヘルプテキストやメニューでショートカットを実際に押すキーとして表示できるようにします。キーごとに Kbd を1つ使用します。"
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="それぞれキーキャップが続く2行のテキスト：Ctrl キーと S キーによる保存、および command キー、shift キー、P キーによるコマンドパレット" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="それぞれキーキャップが続く2行のテキスト：Ctrl キーと S キーによる保存、および command キー、shift キー、P キーによるコマンドパレット" width="308" height="118">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、ウィンドウツリーがこれを受け取る任意の場所に配置できます。

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd` を実行します。
