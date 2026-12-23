---
title: "ツリービュー"
description: "ツリービューは、ファイルが入ったフォルダーなどの階層を表示します。ブランチは矢印またはキーボードで開閉でき、各行にはアイコン、控えめな補足情報、バッジを表示できます。"
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="cmd フォルダーと internal フォルダーが開かれ、ファイルアイコン、各ファイル名の後ろのファイルサイズ、選択された server ファイルが表示されている Go プロジェクトのツリー" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="cmd フォルダーと internal フォルダーが開かれ、ファイルアイコン、各ファイル名の後ろのファイルサイズ、選択された server ファイルが表示されている Go プロジェクトのツリー" width="808" height="389">
</figure>

## 例

これは上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView は展開可能なツリーです。Options.ID は id に置き換えられます。Into を使用すると、その \*TreeView にアクセスできます。

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode はポインターではなく、安定した ID と親 ID を使用します。兄弟ノードは入力順を維持します。Branch を使用すると、子が読み込まれる前でも空のノードを展開できます。無効なノードは表示されたままですが、ユーザーは選択も展開もできません。

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView は、キーボードのタブストップを 1 つだけ持つ単一選択ツリーです。ノード数にかかわらず、ビューポート内の行だけを描画します。すべてのメソッドは UI goroutine 上で実行してください。子は別の場所で読み込み、SetNodes で公開します。

#### メソッド

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt は、UI 座標上の指定した点の下にある行を見つけます。

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds は、行がビュー内にスクロールされているかどうかにかかわらず、UI 座標上の行の位置を返します。閉じたブランチ内の行の場合は false になります。

```go
func (t *TreeView) Select(id string) error
```

Select は OnSelect を呼び出さずにノードを表示範囲に入れて選択します。空の値を指定すると選択を解除します。祖先は通知せずに開かれ、OnExpand はユーザー操作だけを報告します。

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop は、ドラッグした項目がドロップされる位置を表示します。ゼロ値では何も表示しません。

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded は OnExpand を呼び出さずにブランチの状態を変更します。折りたたんでも選択は維持され、非表示になったキーボードフォーカスは最も近い表示中の祖先へ移動します。

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked は、複数選択を表すため、指定した行も選択済みとして描画します。ツリー自体がそれらを選択するわけではありません。Selected は引き続き、キーボード移動の起点となる 1 つのノードです。

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes はフォレストをアトミックに置き換え、可能な場合は ID に基づいて選択状態と展開状態を維持します。入力が無効な場合、現在のツリーは変更されません。アクションコールバックは呼び出しません。入力はコピーされます。

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree は、OnExpand を呼び出さずに、ノードと開いているブランチを一度に置き換えます。expanded に含まれないブランチは閉じられます。

```go
func (t *TreeView) State() TreeViewState
```


この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView` を実行します。
