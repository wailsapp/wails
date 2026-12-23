---
title: "マーカー"
description: "マーカーは、チャット内を区切るラベル付きの線です。日付の見出しや、未読メッセージの開始位置などを示します。"
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="メッセージの上に「今日」マーカーがあり、その下に「未読メッセージ」マーカーと、ここから新しいアクティビティが始まることを示す注記がある" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="メッセージの上に「今日」マーカーがあり、その下に「未読メッセージ」マーカーと、ここから新しいアクティビティが始まることを示す注記がある" width="828" height="271">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker` を実行します。
