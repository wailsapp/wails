---
title: "Список источников"
description: "Список источников — это боковая панель в стиле macOS: тонированная область с небольшими заголовками разделов и строками со значками, где выбранная строка выделяется скруглённой рамкой. Панель можно полностью свернуть, как в Finder."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="Тонированная боковая панель с разделом «Избранное», содержащим пункты «Недавние», «Документы» и «Загрузки», и разделом «Расположения», содержащим пункты Macintosh HD и Cloud; выбран пункт «Недавние», а рядом показано название выбранного пункта" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="Тонированная боковая панель с разделом «Избранное», содержащим пункты «Недавние», «Документы» и «Загрузки», и разделом «Расположения», содержащим пункты Macintosh HD и Cloud; выбран пункт «Недавние», а рядом показано название выбранного пункта" width="457" height="420">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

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

NewSourceList создаёт боковую панель. Идентификаторы должны быть уникальными и непустыми.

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

SourceListProps настраивает NewSourceList.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection объединяет элементы под небольшим приглушённым заголовком, как в разделах «Избранное», iCloud и «Расположения» в Finder.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem представляет один пункт назначения в разделе боковой панели.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList — это список источников в стиле macOS: тонированная поверхность боковой панели, приглушённые заголовки разделов и строки с синими значками и скруглённым выделением. Он полностью сворачивается, как в Finder, а переключает его SourceListToggle.

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList`, указав любое из приведённых выше имён.
