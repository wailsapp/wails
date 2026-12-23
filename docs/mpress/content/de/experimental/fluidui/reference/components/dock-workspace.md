---
title: "Dock-Arbeitsbereich"
description: "Ein Dock-Arbeitsbereich ist eine IDE-ähnliche Anordnung von Panels in Registerkartengruppen und geteilten Bereichen. Benutzer können Registerkarten ziehen, um sie einer Gruppe hinzuzufügen, einen Bereich zu teilen oder sie schwebend anzuordnen, Panels schließen sowie das Layout speichern und wiederherstellen. Verwenden Sie in einer App NewWorkspace: Es umschließt das Layoutmodell von NewDockWorkspace und bindet es mit den Bedienelementen des Skins ein."
slug: "experimental/fluidui/reference/components/dock-workspace"
sourcePath: "experimental/fluidui/reference/components/dock-workspace.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark" alt="Ein Arbeitsbereich mit einer Files-Registerkartengruppe links, einer Editorgruppe mit main.go und notes.md rechts oben und einer Console-Gruppe darunter, jeweils mit einer Registerkartenleiste" width="828" height="475">
<img src="/assets/fluidui/reference/dock-workspace-light.webp?theme=light" alt="Ein Arbeitsbereich mit einer Files-Registerkartengruppe links, einer Editorgruppe mit main.go und notes.md rechts oben und einer Console-Gruppe darunter, jeweils mit einer Registerkartenleiste" width="828" height="475">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er fügt die Komponente unter dem Widget mit der ID `parent` zu einem `*fluidui.UI` hinzu.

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

NewWorkspace validiert den gesamten Baum, bevor etwas eingebunden wird. Jedes registrierte Panel muss in genau einer Registerkartengruppe vorkommen.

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

WorkspaceProps platziert einen eingebundenen Arbeitsbereich im UI-Baum.

### Workspace

```go
type Workspace struct {
	*DockWorkspace
	// contains filtered or unexported fields
}
```

Workspace bewahrt den Panelinhalt, während Benutzer Registerkarten ziehen, sie zu Gruppen zusammenführen oder Panels teilen, frei schweben lassen oder ausblenden. Wie im Rest der Bibliothek werden alle Operationen und Callbacks auf der UI-Goroutine ausgeführt.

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

DockPanel registriert eine stabile Inhaltsidentität. Der Inhalt wird einmal eingebunden, wenn der Arbeitsbereich an eine UI angehängt wird. Close blendet ihn aus; Reopen behält seinen Zustand bei.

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

DockNode ist entweder eine Registerkartengruppe (Tabs und Active) oder eine binäre Teilung (Axis, Ratio, First und Second). IDs bleiben stabil, wenn übergeordnete Elemente normalisiert werden. Ratio ist der Anteil des ersten Kindelements am verfügbaren Platz ohne den Trenner. FirstSize oder SecondSize hält stattdessen dieses Kind beim Ändern der Arbeitsbereichsgröße auf einer Größe in logischen Pixeln. So bleibt eine Seitenspalte unverändert, während der mittlere Bereich nachgibt.

### TabGroup

```go
func TabGroup(id, active string, panels ...string) *DockNode
```

TabGroup ist ein Blattknoten, der Panel-IDs enthält; active bezeichnet das ausgewählte Panel.

### HorizontalSplit

```go
func HorizontalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

HorizontalSplit platziert first links von second. ratio ist der Anteil von first.

### VerticalSplit

```go
func VerticalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

VerticalSplit platziert first über second. ratio ist der Anteil von first.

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

DockLayout enthält ausschließlich den Layoutzustand. Anwendungsinhalte werden separat registriert und von RestoreJSON weder serialisiert noch neu erstellt.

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

DockWorkspace verwaltet das Docking-Modell. Verwenden Sie es wie UI auf der UI-Goroutine. Fehlgeschlagene Operationen sind atomar und rufen OnEvent niemals auf.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkspace` mit einem beliebigen der oben genannten Namen aus.
