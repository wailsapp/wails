---
title: "Source list"
description: "A source list is a macOS-style sidebar: a tinted panel with small section headings and rows that each have an icon, with a rounded selection. It collapses away completely, as in Finder."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="A tinted sidebar with a Favourites section holding Recents, Documents and Downloads and a Locations section holding Macintosh HD and Cloud, with Recents selected, beside the name of the selection" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="A tinted sidebar with a Favourites section holding Recents, Documents and Downloads and a Locations section holding Macintosh HD and Cloud, with Recents selected, beside the name of the selection" width="457" height="420">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func sourceListExample() fluidui.Element {
	status := fluidui.NewText("source-status", "Recents", fluidui.TextProps{})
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
		return fluidui.NewText("source-error", err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewFlex("source-example", fluidui.FlexStyle{Height: fluidui.Px(260)},
		list.Element,
		fluidui.NewFlex("source-detail", fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(16)}, status))
}
```

## API

### NewSourceList

```go
func NewSourceList(id string, p SourceListProps) (*SourceList, error)
```

NewSourceList builds the sidebar. IDs must be unique and non-empty.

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

SourceListProps configures NewSourceList.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection groups items under a small muted heading, like Finder's Favorites / iCloud / Locations.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem is one destination in a sidebar section.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList is a macOS-style source list: tinted sidebar surface, muted section headings, and rows with a blue icon and a rounded selection. It collapses completely (as in Finder) and is toggled by SourceListToggle.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList`, with any name above.
