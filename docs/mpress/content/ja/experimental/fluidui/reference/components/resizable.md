---
title: "サイズ変更可能"
description: "サイズ変更可能なパネルは、ドラッグできる区切り線を挟んで横または縦に配置されます。パネルにはサイズ制限を設定したり、折りたたんだりできます。区切り線はキーボードでも操作できます。"
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="横に並んだ2枚のカード。左に Folders、右に Message があり、その間にグリップハンドル付きの区切り線がある" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="横に並んだ2枚のカード。左に Folders、右に Message があり、その間にグリップハンドル付きの区切り線がある" width="828" height="308">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウツリーがこの型を受け取る任意の場所に配置できます。

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions は、グループの直接の子要素をクリップされたパネルとして配置します。Panels は子 ID をキーとします。省略した子要素には、制約のない均等な自動サイズが設定されます。グループやウィンドウのサイズを変更しても、サイズはパーセント値として維持されます。区切り線は、ポインターによるドラッグ、矢印キー（KeyboardStep%、デフォルトは 5）、Home/End、および直前のパネルを折りたたむ／復元する Enter キーに対応しています。Escape キーを押すと、進行中のドラッグがキャンセルされます。

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions は、1 ピクセルの区切り線を除いたグループ領域に対する割合を示します。Size=0 は自動サイズを意味し、MaxSize=0 は 100 を意味します。折りたたまれたパネルには CollapsedSize が使用され、それ以外の場合は MinSize 以上 MaxSize 以下に維持されます。

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize は、Change イベントと Commit イベントで渡される、コピーされた \[]ResizablePanelSize の1エントリです。Change は新しいレイアウトの適用後に発生し、Commit はポインターまたはキーボードによるサイズ変更の終了時に発生します。CancelPointer/Escape は、ドラッグ開始時のレイアウトを復元します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable` を実行します。
