---
title: "Telas e navegação"
description: "Várias telas em uma única janela do FluidUI, com uma barra lateral, botões Voltar e Avançar e o estado de cada tela preservado."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

Um aplicativo FluidUI com várias telas não precisa de várias janelas. `fluidui.Pages`
contém as telas e exibe uma de cada vez, enquanto um `fluidui.Nav` indica qual delas.

## Pages e Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` começa na página chamada `"home"`. Esse nome não é o ID de um elemento. Ele
  corresponde ao primeiro argumento de um `Page`.
- `Page` adiciona uma tela: primeiro seu nome e depois o que ela exibe.
- Um nome que não corresponde a nenhuma página é relatado como erro, e a tela permanece como estava.

## Ir para uma tela

Chame `Set` com o nome de uma página, a partir de um manipulador ou de uma ação:

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

Um `Nav` mantém um histórico, como um navegador da Web. `Back` e `Forward` percorrem esse histórico, enquanto
`CanBack` e `CanForward` indicam se eles teriam algum efeito. Definir a página na qual você
já está não adiciona nada ao histórico.

`CanBack` é um método que retorna um `bool`. Para desabilitar um botão quando não houver para onde
ir, transforme-o em um valor que acompanhe o `Nav` usando `fluidui.Computed`:

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## Uma barra lateral ou abas

Um `Nav` contém uma string, portanto um widget que seleciona uma string pode controlá-lo. Vincule uma barra lateral a ele
com `BindValue` e atribua a cada item o nome de uma página:

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

A vinculação funciona nos dois sentidos: selecionar um item muda a página, e `nav.Back` move o
destaque.

No caso de abas, `fluidui.Tabs` contém as próprias telas, portanto não precisa de `Pages`:

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## O que uma tela preserva

`Pages` cria todas as telas quando a janela é aberta e oculta aquelas que não estão ativas. Assim,
o que alguém digitou, selecionou ou até onde rolou continua lá quando essa pessoa volta, e o foco
retorna ao local anterior. Não é preciso salvar nem restaurar nada.

## Rolar de volta ao topo

Às vezes, você quer o contrário: uma tela deve começar no topo todas as vezes. Dê a cada
tela uma [área de rolagem](/experimental/fluidui/layout/#scrolling) com um ID, observe o `Nav`
e chame `ScrollTo` no `*fluidui.UI` da janela.

`window.WithView` fornece o `UI` quando a janela é aberta:

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` é executado na goroutine que alterou a página, enquanto os widgets pertencem à thread da interface do usuário.
`Post` executa a chamada nessa thread:

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` é definido depois que os widgets da janela são criados, mas o `Nav` pode mudar antes disso,
por exemplo, quando `wails3 dev` leva você de volta à página em que estava. Por isso, é feita a verificação.

`ScrollToSmooth` recebe os mesmos argumentos, mas faz uma transição suave até essa posição.

## O programa completo

Três telas, uma barra lateral e botões Voltar e Avançar. Cada tela começa no topo:

<!-- compile: screens -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The names of the pages. A scroll area's ID is its page's name and "-scroll".
const (
	homePage     = "home"
	booksPage    = "books"
	settingsPage = "settings"
)

// screen is the window's UI, which ScrollTo is called on.
var screen *fluidui.UI

// page is one screen: a title over its content, in a scroll area of its own.
func page(name, title string, children ...fluidui.Element) fluidui.Element {
	body := append([]fluidui.Element{fluidui.Text(title).FontSize(24).Weight(600)}, children...)
	return fluidui.ScrollArea(
		fluidui.FlexColumn(body...).Gap(12).Padding(24).Fluid(),
	).ID(name + "-scroll").Fill()
}

func content() fluidui.Element {
	nav := fluidui.NewNav(homePage)
	nav.Watch(func(place string) {
		if screen != nil { // not yet set while the window is being built
			screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
		}
	})
	canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })
	canForward := fluidui.Computed(nav, func(string) bool { return nav.CanForward() })

	var books []fluidui.Element
	for i := range 30 {
		books = append(books, fluidui.Text(fmt.Sprintf("Book %d", i+1)))
	}

	home := page(homePage, "Home",
		fluidui.Text("Welcome back."),
		fluidui.Button("Browse books").OnClick(func() { nav.Set(booksPage) }),
	)
	library := page(booksPage, "Books", books...)
	settings := page(settingsPage, "Settings",
		fluidui.Input().Placeholder("Your name").Fluid(),
	)

	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: homePage, Text: "Home"},
				{Value: booksPage, Text: "Books"},
				{Value: settingsPage, Text: "Settings"},
			},
			Active: homePage,
		}).BindValue(nav),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Button("Back").Variant(fluidui.Outline).OnClick(nav.Back).BindEnabled(canBack),
				fluidui.Button("Forward").Variant(fluidui.Outline).OnClick(nav.Forward).BindEnabled(canForward),
			).Gap(8).Padding(12),
			fluidui.Pages(nav).
				Page(homePage, home).
				Page(booksPage, library).
				Page(settingsPage, settings),
		).Grow(1),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Screens",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Screens", Width: 800, Height: 500,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

O `Nav` é criado dentro de `content`, que é executado uma vez para cada janela, portanto cada janela tem seu
próprio histórico. `screen` contém o `UI` de uma janela: se você abrir mais de uma, mantenha um para cada janela.

Para alternar entre telas com uma animação na qual um cartão de uma tela cresce até se tornar um cabeçalho
na tela seguinte, consulte [Transição entre telas](/experimental/fluidui/motion/scenes/). Para manter
a tela atual enquanto você trabalha no código, consulte
[Preservar o estado após uma recompilação](/experimental/fluidui/rebuild-state/).

Próximo: [Seus próprios componentes](/experimental/fluidui/components-in-go/).
