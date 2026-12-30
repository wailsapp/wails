---
title: "Liste de sources"
description: "Une liste de sources est une barre latérale de style macOS : un panneau teinté comportant de petits titres de section et des lignes dotées chacune d’une icône, avec une sélection aux angles arrondis. Elle peut se replier entièrement, comme dans le Finder."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="Une barre latérale teintée comprenant une section Favoris avec Récents, Documents et Téléchargements, ainsi qu’une section Emplacements avec Macintosh HD et Cloud ; Récents est sélectionné et le nom de la sélection apparaît à côté" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="Une barre latérale teintée comprenant une section Favoris avec Récents, Documents et Téléchargements, ainsi qu’une section Emplacements avec Macintosh HD et Cloud ; Récents est sélectionné et le nom de la sélection apparaît à côté" width="457" height="420">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func sourceListExample() fluidui.Element {
	status := fluidui.NewText("Recents", fluidui.TextProps{})
	list, err := fluidui.NewSourceList("places", fluidui.SourceListProps{
		Sections: []fluidui.SourceListSection{
			{Title: "Favourites", Items: []fluidui.SourceListItem{
				{ID: "recents", Title: "Recents", Icon: lucide.Clock},
				{ID: "documents", Title: "Documents", Icon: lucide.FileText},
				{ID: "downloads", Title: "Downloads", Icon: lucide.Download},
			}},
			{Title: "Locations", Items: []fluidui.SourceListItem{
				{ID: "disk", Title: "Macintosh HD", Icon: lucide.HardDrive},
				{ID: "cloud", Title: "Cloud", Icon: lucide.Cloud},
			}},
		},
		Selected: "recents",
		OnSelect: func(id string) { status.Widget.Text = id },
	})
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(260)},
		list.Element,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(16)}, status))
}
```

## API

### NewSourceList

```go
func NewSourceList(id string, p SourceListProps) (*SourceList, error)
```

NewSourceList construit la barre latérale. Les identifiants doivent être uniques et non vides.

### SourceListProps

```go
type SourceListProps struct {
	Sections []SourceListSection
	Selected string  // ID of the initially selected item; default is the first item
	Width    float64 // default 232
	// OnSelect runs on the UI goroutine after the selection changes.
	OnSelect func(id string)
}
```

SourceListProps configure NewSourceList.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection regroupe des éléments sous un petit titre discret, comme les sections Favoris, iCloud et Emplacements du Finder.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem représente une destination dans une section de la barre latérale.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList est une liste de sources de style macOS : une barre latérale teintée, des titres de section discrets et des lignes comportant une icône bleue et une sélection aux angles arrondis. Elle peut se replier entièrement, comme dans le Finder, et SourceListToggle permet de l’afficher ou de la masquer.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList` en indiquant l’un des noms ci-dessus.
