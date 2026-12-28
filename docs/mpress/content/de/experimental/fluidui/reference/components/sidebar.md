---
title: "Seitenleiste"
description: "Eine Seitenleiste ist die Hauptnavigation einer Anwendung: eine Liste von Zielen mit optionalem Kopf- und Fußbereich. Sie lässt sich auf Symbole reduzieren und wird in einem schmalen Fenster in ein Sheet verschoben."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Eine hohe Seitenleiste mit der Überschrift „Acme“, die „Posteingang“, „Projekte“, „Kalender“ und „Einstellungen“ auflistet, wobei „Posteingang“ aktiv ist und im Fußbereich „Angemeldet als Alex“ steht; daneben eine Textzeile mit der Aufforderung, ein Ziel auszuwählen" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Eine hohe Seitenleiste mit der Überschrift „Acme“, die „Posteingang“, „Projekte“, „Kalender“ und „Einstellungen“ auflistet, wobei „Posteingang“ aktiv ist und im Fußbereich „Angemeldet als Alex“ steht; daneben eine Textzeile mit der Aufforderung, ein Ziel auszuwählen" width="587" height="475">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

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

NewSidebar ist eine einklappbare Navigation, die in schmalen Fenstern zu einem Sheet wird. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die zugehörige \*Sidebar zuzugreifen.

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

SidebarOptions stellt eine einzelne Navigationsbaumstruktur mit optionalen Slots für Kopf- und Fußbereich zusammen. In schmalen Viewports wird dieselbe beibehaltene Baumstruktur in ein modales Sheet verschoben; Eingabewerte und ausgewählte Ziele bleiben dabei erhalten. Width ist standardmäßig auf 256, CollapsedWidth auf 56 und Breakpoint auf 768 logische Pixel festgelegt.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem ist ein Navigationsziel. Icon ist eine optionale kurze Symbolbeschriftung, die im eingeklappten Zustand verwendet wird; andernfalls wird der erste Buchstabe von Text verwendet.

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

#### Methoden

```go
func (s *Sidebar) Open() error
```

Open erweitert die Desktop-Leiste; auf Mobilgeräten öffnet es das modale Sheet und verschiebt den Fokus auf dessen vorhandene Steuerelemente.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive ändert die Auswahl, ohne den Callback der Navigationsaktion aufzurufen.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle klappt die Desktop-Leiste ein oder öffnet beziehungsweise schließt das zugehörige mobile Sheet.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar` mit einem beliebigen der oben genannten Namen aus.
