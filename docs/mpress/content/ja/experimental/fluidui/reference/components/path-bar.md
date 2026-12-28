---
title: "パスバー"
description: "パスバーは、ファイルマネージャーにあるもののように、ファイルパスやその他の深い場所を示す階層型の経路です。パスが表示領域より長い場合も末尾を表示し続け、各ステップを選択できます。"
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Home、Projects、website、assets、images の5つのステップが山形記号で区切られ、最後のステップが強調表示された経路。その下にはフォルダーをクリックするよう促す行がある" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Home、Projects、website、assets、images の5つのステップが山形記号で区切られ、最後のステップが強調表示された経路。その下にはフォルダーをクリックするよう促す行がある" width="505" height="122">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返し、ウィンドウツリーがこれを受け取れる任意の場所に配置できます。

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar は1つの Tab ストップを提供します。Left/Right と Home/End でキーボードカーソルを移動し、Enter/Space で OnSelect を介してカーソル位置のステップをアクティブにします。各ステップは、ネイティブのアクセシビリティにおけるフォーカス操作とアクティブ化操作も公開します。

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar は経路の状態です。アプリケーションは Items と Active をその場で変更してから、ホストを無効化します。経路が幅より長い場合も、その末尾を表示し続けます。キーボードフォーカスを移動すると、フォーカスされたステップが表示されます。

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep はパンくずリストを構成する1つのステップです。ID は論理的なステップを識別するもので、経路内で一意にする必要があります。

ターミナルでこの API を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar` を実行します。
