---
title: "Barre latérale"
description: "Une barre latérale constitue la navigation principale d’une application : une liste de destinations avec, facultativement, un en-tête et un pied de page. Elle peut être réduite à des icônes et, dans une fenêtre étroite, elle se déplace dans un panneau."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Une grande barre latérale intitulée Acme, qui répertorie Boîte de réception, Projets, Calendrier et Paramètres, avec Boîte de réception comme destination active et un pied de page indiquant Connecté en tant qu’Alex, à côté d’une ligne de texte invitant à choisir une destination" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Une grande barre latérale intitulée Acme, qui répertorie Boîte de réception, Projets, Calendrier et Paramètres, avec Boîte de réception comme destination active et un pied de page indiquant Connecté en tant qu’Alex, à côté d’une ligne de texte invitant à choisir une destination" width="587" height="475">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewSidebar crée une navigation réductible qui devient un panneau dans les fenêtres étroites. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*Sidebar.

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

SidebarOptions compose une seule arborescence de navigation avec des emplacements facultatifs pour l’en-tête et le pied de page. Dans les zones d’affichage étroites, la même arborescence conservée se déplace dans un panneau modal ; les valeurs saisies et les destinations sélectionnées sont préservées lors de ce déplacement. Width vaut par défaut 256, CollapsedWidth 56 et Breakpoint 768 pixels logiques.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem est une destination de navigation. Icon est une courte étiquette facultative sous forme de glyphe, utilisée lorsque la barre est réduite ; sinon, la première lettre de Text est utilisée.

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

#### Méthodes

```go
func (s *Sidebar) Open() error
```

Open développe le rail sur ordinateur ; sur mobile, il ouvre le panneau modal et déplace le focus vers ses contrôles existants.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive modifie la sélection sans appeler la fonction de rappel de l’action de navigation.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle réduit le rail sur ordinateur ou ouvre et ferme son panneau mobile.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar` avec l’un des noms ci-dessus.
