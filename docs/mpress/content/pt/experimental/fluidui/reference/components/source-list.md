---
title: "Lista de fontes"
description: "Uma lista de fontes é uma barra lateral no estilo do macOS: um painel tonalizado com pequenos títulos de seção e linhas que contêm um ícone, com uma seleção arredondada. Ela pode ser completamente recolhida, como no Finder."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="Uma barra lateral tonalizada com uma seção Favoritos contendo Recentes, Documentos e Downloads e uma seção Locais contendo Macintosh HD e Nuvem, com Recentes selecionado, ao lado do nome da seleção" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="Uma barra lateral tonalizada com uma seção Favoritos contendo Recentes, Documentos e Downloads e uma seção Locais contendo Macintosh HD e Nuvem, com Recentes selecionado, ao lado do nome da seleção" width="457" height="420">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser inserido em qualquer lugar da árvore de uma janela que aceite esse tipo.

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

NewSourceList cria a barra lateral. Os IDs devem ser exclusivos e não podem estar vazios.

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

SourceListProps configura NewSourceList.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection agrupa itens sob um pequeno título discreto, como Favoritos / iCloud / Locais no Finder.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem representa um destino em uma seção da barra lateral.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList é uma lista de fontes no estilo do macOS: uma superfície de barra lateral tonalizada, títulos de seção discretos e linhas com um ícone azul e uma seleção arredondada. Ela pode ser completamente recolhida (como no Finder) e é alternada por SourceListToggle.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList` com qualquer um dos nomes acima.
