---
title: "Quellenliste"
description: "Eine Quellenliste ist eine Seitenleiste im macOS-Stil: eine getönte Fläche mit kleinen Abschnittsüberschriften und Zeilen, die jeweils ein Symbol enthalten und eine abgerundete Auswahlmarkierung aufweisen. Wie im Finder lässt sie sich vollständig einklappen."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="Eine getönte Seitenleiste mit dem Abschnitt „Favoriten“, der „Zuletzt verwendet“, „Dokumente“ und „Downloads“ enthält, sowie dem Abschnitt „Orte“ mit „Macintosh HD“ und „Cloud“; „Zuletzt verwendet“ ist ausgewählt, daneben steht der Name der Auswahl" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="Eine getönte Seitenleiste mit dem Abschnitt „Favoriten“, der „Zuletzt verwendet“, „Dokumente“ und „Downloads“ enthält, sowie dem Abschnitt „Orte“ mit „Macintosh HD“ und „Cloud“; „Zuletzt verwendet“ ist ausgewählt, daneben steht der Name der Auswahl" width="457" height="420">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erstellt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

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

NewSourceList erstellt die Seitenleiste. IDs müssen eindeutig und dürfen nicht leer sein.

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

SourceListProps konfiguriert NewSourceList.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection gruppiert Einträge unter einer kleinen, dezenten Überschrift, ähnlich den Abschnitten „Favoriten“, „iCloud“ und „Orte“ im Finder.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem stellt ein Ziel in einem Seitenleistenabschnitt dar.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList ist eine Quellenliste im macOS-Stil: eine getönte Seitenleistenfläche, dezente Abschnittsüberschriften und Zeilen mit einem blauen Symbol und einer abgerundeten Auswahlmarkierung. Sie lässt sich wie im Finder vollständig einklappen und mit SourceListToggle ein- und ausblenden.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList` mit einem beliebigen der oben genannten Namen aus.
