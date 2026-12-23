---
title: "Espaço de trabalho com painéis acopláveis"
description: "Um espaço de trabalho com encaixe é uma organização de painéis no estilo de uma IDE, dispostos em grupos de abas e divisões, na qual o usuário arrasta abas para agrupá-las, dividi-las ou torná-las flutuantes, pode fechar painéis e pode salvar e restaurar o layout. NewWorkspace é a opção a ser usada em um aplicativo: ele encapsula o modelo de layout de NewDockWorkspace e o monta com os elementos visuais do tema."
slug: "experimental/fluidui/reference/components/dock-workspace"
sourcePath: "experimental/fluidui/reference/components/dock-workspace.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark" alt="Um espaço de trabalho com um grupo de abas Files à esquerda, um grupo de editores main.go e notes.md no canto superior direito e um grupo Console abaixo dele, cada um com uma barra de abas" width="828" height="475">
<img src="/assets/fluidui/reference/dock-workspace-light.webp?theme=light" alt="Um espaço de trabalho com um grupo de abas Files à esquerda, um grupo de editores main.go e notes.md no canto superior direito e um grupo Console abaixo dele, cada um com uma barra de abas" width="828" height="475">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele adiciona o componente a um `*fluidui.UI`, sob o widget cujo ID é `parent`.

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

NewWorkspace valida toda a árvore antes que qualquer elemento seja montado. Cada painel registrado deve aparecer em exatamente um grupo de abas.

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

WorkspaceProps posiciona um espaço de trabalho montado na árvore da interface do usuário.

### Workspace

```go
type Workspace struct {
	*DockWorkspace
	// contains filtered or unexported fields
}
```

Workspace preserva o conteúdo dos painéis enquanto os usuários arrastam abas, agrupam-nas, dividem, tornam flutuantes ou ocultam painéis. Assim como no restante da biblioteca, todas as operações e callbacks são executados na goroutine da interface do usuário.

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

DockPanel registra uma identidade de conteúdo estável. O conteúdo é montado uma única vez quando o espaço de trabalho é anexado a uma interface do usuário. Close o oculta; Reopen preserva seu estado.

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

DockNode é um grupo de abas (Tabs e Active) ou uma divisão binária (Axis, Ratio, First e Second). Os IDs permanecem estáveis quando os ancestrais são normalizados. Ratio é a parcela do espaço disponível destinada ao primeiro filho, excluindo o divisor. Como alternativa, FirstSize ou SecondSize mantém esse filho com um tamanho em pixels lógicos quando o espaço de trabalho é redimensionado, para que uma coluna lateral permaneça fixa e a área central ceda espaço.

### TabGroup

```go
func TabGroup(id, active string, panels ...string) *DockNode
```

TabGroup é um nó folha que contém IDs de painéis; active indica o painel selecionado.

### HorizontalSplit

```go
func HorizontalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

HorizontalSplit posiciona first à esquerda de second. ratio é a parcela de first.

### VerticalSplit

```go
func VerticalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

VerticalSplit posiciona first acima de second. ratio é a parcela de first.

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

DockLayout contém apenas o estado do layout. O conteúdo do aplicativo é registrado separadamente e nunca é serializado nem recriado por RestoreJSON.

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

DockWorkspace é responsável pelo modelo de acoplamento. Assim como UI, use-o na goroutine da interface do usuário. As operações que falham são atômicas e nunca invocam OnEvent.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkspace` com qualquer um dos nomes acima.
