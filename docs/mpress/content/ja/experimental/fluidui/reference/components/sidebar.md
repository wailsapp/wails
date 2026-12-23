---
title: "サイドバー"
description: "サイドバーは、アプリケーションのメインナビゲーションです。移動先の一覧で構成され、必要に応じてヘッダーとフッターを配置できます。アイコンのみの表示に折りたたむことができ、狭いウィンドウではシート内に移動します。"
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Acme という見出しの縦長のサイドバーに、Inbox、Projects、Calendar、Settings が並び、Inbox が選択されています。フッターには Signed in as Alex と表示され、その横には移動先を選択するよう促すテキストがあります" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Acme という見出しの縦長のサイドバーに、Inbox、Projects、Calendar、Settings が並び、Inbox が選択されています。フッターには Signed in as Alex と表示され、その横には移動先を選択するよう促すテキストがあります" width="587" height="475">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func sidebarExample() fluidui.Element {
	status := fluidui.NewText("Pick a destination", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16},
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(300)},
			Header: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewTypography("Acme", fluidui.TypographyProps{Style: fluidui.Heading4}))},
			Items: []fluidui.SidebarItem{
				{Value: "inbox", Text: "Inbox"},
				{Value: "projects", Text: "Projects"},
				{Value: "calendar", Text: "Calendar"},
				{Value: "settings", Text: "Settings"},
			},
			Footer: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewText("Signed in as Alex", fluidui.TextProps{Size: 12}))},
			Active: "inbox",
			// Below this window width the sidebar collapses; the default is 768.
			Breakpoint: 320,
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewSidebar

```go
func NewSidebar(options SidebarOptions) Element
```

NewSidebar は、狭いウィンドウではシートになる、折りたたみ可能なナビゲーションです。Options.ID は id に置き換えられます。Into を使用すると、その \*Sidebar にアクセスできます。

### SidebarOptions

```go
type SidebarOptions struct {
	ID, Parent                        string
	Bounds                            Rect
	Flex                              *FlexStyle
	Items                             []SidebarItem
	Header, Footer                    []Element
	Active                            string
	Collapsed                         bool
	Width, CollapsedWidth, Breakpoint float64
	OnChange                          func(SidebarState)
	OnNavigate                        func(string)
}
```

SidebarOptions は、必要に応じてヘッダー／フッターのスロットを配置できる単一のナビゲーションツリーを構成します。狭いビューポートでは、保持されている同じツリーがモーダル Sheet 内に移動します。移動後も入力値と選択中の移動先は維持されます。Width のデフォルト値は 256、CollapsedWidth は 56、Breakpoint は 768 論理ピクセルです。

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem はナビゲーションの移動先です。Icon は、折りたたみ時に使用される任意指定の短いグリフラベルです。指定しない場合は、Text の先頭文字が使用されます。

### SidebarState

```go
type SidebarState struct {
	Active                  string
	Collapsed, Mobile, Open bool
}
```

### UI.AddSidebar

```go
func (ui *UI) AddSidebar(options SidebarOptions) (*Sidebar, error)
```

### Sidebar

```go
type Sidebar struct {
	// contains filtered or unexported fields
}
```

#### メソッド

```go
func (s *Sidebar) Open() error
```

Open はデスクトップのレールを展開します。モバイルではモーダルシートを開き、既存のコントロール内にフォーカスを移動します。

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive は、ナビゲーションアクションのコールバックを呼び出さずに選択状態を変更します。

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle は、デスクトップのレールを折りたたむか、モバイルシートを開閉します。

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar` を実行します。
