---
title: "ドックワークスペース"
description: "ドックワークスペースは、パネルをタブグループや分割領域に配置する IDE 形式のレイアウトです。ユーザーはタブをドラッグして結合、分割、またはフローティング表示にでき、パネルを閉じることもできます。また、レイアウトの保存と復元が可能です。アプリでは NewWorkspace を使用します。これは NewDockWorkspace のレイアウトモデルをラップし、スキンのクロームを適用してマウントします。"
slug: "experimental/fluidui/reference/components/dock-workspace"
sourcePath: "experimental/fluidui/reference/components/dock-workspace.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark" alt="左側に Files タブグループ、右上に main.go と notes.md のエディターグループ、その下に Console グループがあり、それぞれにタブバーを備えたワークスペース" width="828" height="475">
<img src="/assets/fluidui/reference/dock-workspace-light.webp?theme=light" alt="左側に Files タブグループ、右上に main.go と notes.md のエディターグループ、その下に Console グループがあり、それぞれにタブバーを備えたワークスペース" width="828" height="475">
</figure>

## 例

上の図を描画したコードです。このコードは、ID が `parent` のウィジェットの下にある `*fluidui.UI` にコンポーネントを追加します。

```go
// A workspace is added to a live UI, inside the element named parent.
func dockWorkspaceExample(u *fluidui.UI, parent string) error {
	// Each panel's content is an ordinary element.
	pad := func(id, text string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)}, fluidui.NewText(text, fluidui.TextProps{}).ID(id+"-text")).ID(id)
	}
	ws, err := fluidui.NewWorkspace([]fluidui.DockPanel{
		{ID: "files", Title: "Files", Icon: lucide.Folder, Content: pad("files-body", "main.go, notes.md")},
		{ID: "main.go", Title: "main.go", Content: pad("main-body", "package main")},
		{ID: "notes.md", Title: "notes.md", Content: pad("notes-body", "# Release notes")},
		{ID: "console", Title: "Console", Icon: lucide.Terminal, Content: pad("console-body", "$ go build ./...")},
	},
		// A tree of splits and tab groups. Every panel appears in exactly one group.
		fluidui.HorizontalSplit("root", 0.3,
			fluidui.TabGroup("sidebar", "files", "files"),
			fluidui.VerticalSplit("main", 0.65,
				fluidui.TabGroup("editor", "main.go", "main.go", "notes.md"),
				fluidui.TabGroup("bottom", "console", "console"))))
	if err != nil {
		return err
	}
	// Mount adds the workspace, with its tabs and splitters, inside parent.
	return ws.Mount(u, fluidui.WorkspaceProps{ID: "workspace", Parent: parent, Flex: fluidui.FlexStyle{Grow: 1}})
}
```

## API

### NewWorkspace

```go
func NewWorkspace(panels []DockPanel, root *DockNode) (*Workspace, error)
```

NewWorkspace は、何かをマウントする前にツリー全体を検証します。登録した各パネルは、必ず 1 つのタブグループだけに属している必要があります。

### WorkspaceProps

```go
type WorkspaceProps struct {
	ID, Parent string
	Flex       FlexStyle
	// OnNewTab, when set, shows a "+" button after each group's last tab and
	// calls it with that group's ID. Typically it calls Workspace.AddPanel.
	OnNewTab func(group string)
}
```

WorkspaceProps は、マウント済みのワークスペースを UI ツリーに配置します。

### Workspace

```go
type Workspace struct {
	*DockWorkspace
	// contains filtered or unexported fields
}
```

Workspace は、ユーザーがタブをドラッグしたり、タブをグループにまとめたり、パネルを分割、フローティング、非表示にしたりしている間も、パネルのコンテンツを保持します。ライブラリのほかの部分と同様に、すべての操作とコールバックは UI goroutine で実行されます。

### DockPanel

```go
type DockPanel struct {
	ID, Title string
	Content   Element
	// Recreate builds this panel's view for another UI from application-owned
	// state. Native-window transfers require it when Content is nonempty.
	// The source is still mounted while the factory and Mounted run, allowing
	// editing, selection and scroll state to be captured before it is retired.
	Recreate            func(destination *UI) (DockContent, error)
	MinWidth, MinHeight float64
	Unclosable          bool
	// Icon is passed to the retained tab's leading icon slot for its chrome to draw.
	Icon lucide.Icon
	// Fill gives Content the whole panel, for content that scrolls itself. Otherwise
	// it sits in a scroll area of the panel's.
	Fill bool
	// Actions are this panel's own commands, listed first in its header menu.
	Actions []DockAction
	// Pins are the actions shown as header buttons until the person changes them.
	// It may name the panel's Actions and the DockAction constants.
	Pins []string
	// Toolbar names Actions shown as buttons in the tab strip after the tabs while the
	// panel is its group's selected tab, as an IDE's tool window has its toolbar there.
	// An empty name is a separator. Buttons that do not fit are left to the menu.
	Toolbar []string
	// Header gives the panel room in its group's strip, after the tabs, for controls of
	// its own, as an editor has its open files there. The dock makes an empty row,
	// whose ID PanelHeaderID gives, for the application to fill; it shows while the
	// panel is its group's chosen tab. A panel alone in its group with a Header shows
	// no tab or title: what its Header holds says what it is.
	Header bool
	// Fixed keeps the panel where the layout puts it: it cannot be dragged, floated or
	// moved to another group, and neither can a group it is in. Other panels can still
	// be arranged around it, and dropped beside it.
	Fixed bool
}
```

DockPanel は、変わらないコンテンツ ID を登録します。ワークスペースが UI に接続されると、コンテンツは一度だけマウントされます。Close はコンテンツを非表示にし、Reopen はその状態を保持します。

### DockNode

```go
type DockNode struct {
	ID     string    `json:"id"`
	Tabs   []string  `json:"tabs,omitempty"`
	Active string    `json:"active,omitempty"`
	Axis   DockAxis  `json:"axis,omitempty"`
	Ratio  float64   `json:"ratio,omitempty"`
	First  *DockNode `json:"first,omitempty"`
	Second *DockNode `json:"second,omitempty"`
	// FirstSize wins when both are set.
	FirstSize  float64 `json:"firstSize,omitempty"`
	SecondSize float64 `json:"secondSize,omitempty"`
	// AutoHide reduces a docked tab group to a strip that gives its neighbours the
	// space, until the pointer or the keyboard brings the group out over them. It
	// belongs to the group, as the header and the place in a split do. It has no
	// effect on a group with no neighbours, or while the group floats.
	AutoHide bool `json:"autoHide,omitempty"`
}
```

DockNode は、タブグループ（Tabs と Active）または二分割（Axis、Ratio、First、Second）のいずれかです。祖先が正規化されても ID は変わりません。Ratio は、ディバイダーを除いた使用可能な領域のうち、第 1 子が占める割合です。代わりに FirstSize または SecondSize を指定すると、ワークスペースのサイズが変わっても、その子のサイズが論理ピクセル単位で維持されます。そのため、サイドカラムは固定されたまま、中央の領域が伸縮します。

### TabGroup

```go
func TabGroup(id, active string, panels ...string) *DockNode
```

TabGroup はパネル ID を保持するリーフで、active は選択中のパネルを示します。

### HorizontalSplit

```go
func HorizontalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

HorizontalSplit は first を second の左側に配置します。ratio は first が占める割合です。

### VerticalSplit

```go
func VerticalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

VerticalSplit は first を second の上側に配置します。ratio は first が占める割合です。

### NewDockWorkspace

```go
func NewDockWorkspace(panels []DockPanel, layout DockLayout) (*DockWorkspace, error)
```

### DockLayout

```go
type DockLayout struct {
	Version       int          `json:"version"`
	Root          *DockNode    `json:"root,omitempty"`
	Floating      []DockFloat  `json:"floating,omitempty"`
	Hidden        []DockHidden `json:"hidden,omitempty"`
	Frame         string       `json:"frame,omitempty"`
	PreviousFrame string       `json:"previousFrame,omitempty"`
	// Pins lists, by panel, the actions shown as header buttons. A panel with no
	// entry uses DockPanel.Pins; an empty entry means the person removed them all.
	Pins map[string][]string `json:"pins,omitempty"`
}
```

DockLayout にはレイアウトの状態のみが含まれます。アプリケーションのコンテンツは別途登録され、RestoreJSON によってシリアライズまたは再作成されることはありません。

### DockWorkspace

```go
type DockWorkspace struct {

	// AnimationDuration controls rearrangements, including drag previews; zero is immediate.
	// ReducedMotion disables animation, including transitions already running.
	AnimationDuration time.Duration
	ReducedMotion     bool
	// DropSettle is how long the pointer must rest on a new drop target before the
	// layout makes room for it, so that sweeping across panels moves nothing.
	// Zero makes room at once. Release always takes the target under the pointer.
	DropSettle time.Duration
	// TabClose puts a close button on each closable tab. The header menu always
	// has Close, so tabs lose nothing without one. See SetTabClose.
	TabClose      bool
	OnEvent       func(DockEvent)
	WindowActions *DockWindowActions

}
```

DockWorkspace はドッキングモデルを所有します。UI と同様に、UI goroutine で使用してください。失敗した操作はアトミックであり、OnEvent を呼び出すことはありません。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkspace` を実行します。
