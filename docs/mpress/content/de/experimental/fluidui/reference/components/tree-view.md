---
title: "Baumansicht"
description: "Eine Baumansicht stellt eine Hierarchie dar, beispielsweise einen Ordner mit Dateien. Zweige lassen sich über einen Pfeil oder die Tastatur öffnen und schließen. Jede Zeile kann ein Symbol, eine unaufdringliche Zusatzinformation und Badges enthalten."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Baumansicht eines Go-Projekts mit geöffneten Ordnern cmd und internal, Dateisymbolen, der Dateigröße hinter jedem Namen und ausgewählter Serverdatei" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Baumansicht eines Go-Projekts mit geöffneten Ordnern cmd und internal, Dateisymbolen, der Dateigröße hinter jedem Namen und ausgewählter Serverdatei" width="808" height="389">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewTreeView ist ein erweiterbarer Baum. id ersetzt Options.ID. Über Into greifen Sie auf die zugehörige \*TreeView zu.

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

TreeNode verwendet stabile IDs und übergeordnete IDs statt Zeigern. Geschwisterknoten behalten die Eingabereihenfolge bei. Mit Branch kann ein leerer Knoten erweitert werden, bevor seine untergeordneten Knoten geladen sind. Deaktivierte Knoten bleiben sichtbar, können vom Benutzer jedoch weder ausgewählt noch erweitert werden.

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

TreeView ist ein Baum mit Einzelauswahl und genau einer Tabstoppposition für die Tastaturnavigation. Unabhängig von der Anzahl der Knoten zeichnet er nur die Zeilen im sichtbaren Bereich. Alle Methoden müssen in der UI-Goroutine ausgeführt werden. Laden Sie untergeordnete Knoten an anderer Stelle und veröffentlichen Sie sie mit SetNodes.

#### Methoden

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt ermittelt die Zeile unter einem Punkt im Koordinatensystem der UI.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds gibt die Position einer Zeile im Koordinatensystem der UI an, unabhängig davon, ob sie in den sichtbaren Bereich gescrollt wurde. Für eine Zeile in einem geschlossenen Zweig wird false zurückgegeben.

```go
func (t *TreeView) Select(id string) error
```

Select macht einen Knoten sichtbar und wählt ihn aus, ohne OnSelect aufzurufen. Ein leerer Wert hebt die Auswahl auf. Übergeordnete Knoten werden ohne Benachrichtigung geöffnet; OnExpand meldet nur Benutzeraktionen.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop zeigt an, wo ein Ziehvorgang enden würde. Der Nullwert zeigt nichts an.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded ändert einen Zweig, ohne OnExpand aufzurufen. Beim Reduzieren bleibt die Auswahl erhalten, während der ausgeblendete Tastaturfokus zum nächstgelegenen sichtbaren übergeordneten Knoten verschoben wird.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked zeichnet diese Zeilen für eine Mehrfachauswahl ebenfalls als ausgewählt. Der Baum wählt sie nicht aus: Selected bleibt der Knoten, von dem aus die Tastatur navigiert.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes ersetzt den Wald atomar und behält Auswahl und Erweiterungszustand nach Möglichkeit anhand der ID bei. Bei ungültiger Eingabe bleibt der aktuelle Baum unverändert. Aktions-Callbacks werden nicht aufgerufen. Die Eingabe wird kopiert.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree ersetzt die Knoten und die geöffneten Zweige in einem Schritt, ohne OnExpand aufzurufen. Ein Zweig, der nicht in expanded enthalten ist, wird geschlossen.

```go
func (t *TreeView) State() TreeViewState
```


Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView` mit einem beliebigen der oben genannten Namen aus.
