---
title: "停駐工作區"
description: "停駐工作區是 IDE 風格的面板配置，由分頁群組和分割區域組成；使用者可拖曳分頁，將其合併、分割或設為浮動，也可關閉面板，並能儲存及還原版面配置。在應用程式中應使用 NewWorkspace：它封裝 NewDockWorkspace 的版面配置模型，並使用外觀主題的介面框架掛載該模型。"
slug: "experimental/fluidui/reference/components/dock-workspace"
sourcePath: "experimental/fluidui/reference/components/dock-workspace.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark" alt="一個工作區，左側是 Files 分頁群組，右上方是 main.go 和 notes.md 編輯器群組，下方是 Console 群組，每個群組都有分頁列" width="828" height="475">
<img src="/assets/fluidui/reference/dock-workspace-light.webp?theme=light" alt="一個工作區，左側是 Files 分頁群組，右上方是 main.go 和 notes.md 編輯器群組，下方是 Console 群組，每個群組都有分頁列" width="828" height="475">
</figure>

## 範例

這是繪製上圖的程式碼。它會將元件新增至`*fluidui.UI`，並置於 ID 為`parent`的 Widget 之下。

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

NewWorkspace 會在掛載任何內容之前驗證整棵樹。每個已註冊的面板都必須恰好出現在一個分頁群組中。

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

WorkspaceProps 會將已掛載的工作區置於 UI 樹中。

### Workspace

```go
type Workspace struct {
	*DockWorkspace
	// contains filtered or unexported fields
}
```

當使用者拖曳分頁、將其併入群組，以及分割、浮動或隱藏面板時，Workspace 會保留面板內容。與程式庫的其他部分一樣，所有操作與回呼都在 UI goroutine 上執行。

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

DockPanel 會註冊穩定的內容識別碼。工作區附加至 UI 時，內容只會掛載一次。Close 會將其隱藏；Reopen 會保留其狀態。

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

DockNode 可以是分頁群組（Tabs 和 Active），也可以是二元分割（Axis、Ratio、First 和 Second）。祖先節點正規化時，ID 仍保持穩定。Ratio 是第一個子項在可用空間中所占的比例，不包含分隔線。也可以改用 FirstSize 或 SecondSize，使工作區調整大小時，該子項維持以邏輯像素表示的尺寸，從而讓側欄保持不動，由中間區域退讓。

### TabGroup

```go
func TabGroup(id, active string, panels ...string) *DockNode
```

TabGroup 是保存面板 ID 的葉節點；active 是目前選取的面板。

### HorizontalSplit

```go
func HorizontalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

HorizontalSplit 會將 first 置於 second 左側。ratio 是 first 所占的比例。

### VerticalSplit

```go
func VerticalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

VerticalSplit 會將 first 置於 second 上方。ratio 是 first 所占的比例。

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

DockLayout 僅包含版面配置狀態。應用程式內容會另行註冊，且 RestoreJSON 絕不會將其序列化或重新建立。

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

DockWorkspace 擁有停駐模型。與 UI 一樣，請在 UI goroutine 上使用它。失敗的操作具有原子性，且絕不會叫用 OnEvent。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkspace`。
