---
title: "フォースグラフ"
description: "フォースグラフは関係グラフを描画します。レイアウトが安定するまで、ノード同士は反発し、エッジは互いを引き寄せます。ユーザーはドラッグでパン、スクロールでズーム、ノードの選択ができ、グループごとに固有の色が割り当てられます。"
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="線で結ばれた色付きの円として7つの Go パッケージを示すグラフ。server パッケージが選択され、その下の行にパッケージ名が表示されている" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="線で結ばれた色付きの円として7つの Go パッケージを示すグラフ。server パッケージが選択され、その下の行にパッケージ名が表示されている" width="828" height="516">
</figure>

## 例

上の図を描画したコードを示します。このコードは `Element` を返します。これは、ウィンドウのツリーが同型の値を受け取る任意の場所に配置できます。

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph はグラフ要素を作成します。要素が追加されると初期データが検証され、レイアウトが行われます。データが無効な場合、AddTree はエラーを返します。

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps は関係グラフを設定します。Label と Description は、アクセシビリティ用のグループ名と操作説明に使用されます。Colors を指定すると、グループに使用するテーマのチャートパレットを上書きします。HideLabels は、アクセシビリティ用の名前と、ホバー時および選択時のラベルを維持したまま、ノードラベルを非表示にします。

ポインター操作：空白部分をドラッグするとパンします。グラフ上でスクロールすると、ポインターを中心にズームします。ノードをクリックすると選択します。キーボード操作：矢印キーを押すと、その方向にある最も近いノードへ選択が移動します。Home/End キーを押すと端へ移動し、Enter/Space キーを押すと選択中のノードをアクティブ化します。Escape キーを押すと選択を解除するか、ビューをリセットします。

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode は、アプリケーションが所有する1つのノードです。ID は空でない一意の値でなければなりません。Label のデフォルト値は ID です。Group はパレットの色を選択し、Color はその色を上書きします。Radius はスケーリング前のレイアウト単位で指定します（0 の場合は ForceGraphProps.NodeRadius を使用します）。

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge は2つのノード ID を接続します。ID と Label は省略可能です。Weight はばねの強さを調整します（0 の場合は 1 を使用します）。Width はエッジのストローク幅を上書きします。

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph は、グラフコンポーネントとそのコントローラーメソッドを保持します。すべてのメソッドは UI goroutine 上で実行する必要があります。Element は通常のレイアウト内にグラフをマウントします。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph` を実行します。
