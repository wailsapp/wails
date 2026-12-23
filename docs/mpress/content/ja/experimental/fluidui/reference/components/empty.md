---
title: "空の状態"
description: "空の状態は、まだ何もない領域を埋め、何が不足しているか、どう対処すればよいかを示します。最初の操作を開始するボタンと組み合わせてください。"
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="「プロジェクトはまだありません」というタイトルの上にフォルダーアイコン、その下に1行の説明と「プロジェクトを作成」ボタンを中央揃えで配置" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="「プロジェクトはまだありません」というタイトルの上にフォルダーアイコン、その下に1行の説明と「プロジェクトを作成」ボタンを中央揃えで配置" width="337" height="340">
</figure>

## 例

これは、上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーでこれを受け取る任意の場所に配置できます。

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

ターミナルでこのAPIを参照するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty`を実行します。
