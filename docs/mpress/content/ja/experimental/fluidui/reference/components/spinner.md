---
title: "スピナー"
description: "スピナーは、進捗の度合いを示せない処理が進行中であることを、回転する円弧で示します。進捗が分かる場合は、プログレスバーを使用します。"
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="「ライブラリを同期中」というテキストの横にある小さなスピナー" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="「ライブラリを同期中」というテキストの横にある小さなスピナー" width="289" height="84">
</figure>

## 例

上の図を描画したコードを以下に示します。このコードは `Element` を返します。これは、ウィンドウのツリーで受け入れられる任意の場所に配置できます。

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

ターミナルでこの API を確認するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner` を実行します。
