---
title: "Barra lateral"
description: "Uma barra lateral é a navegação principal de um aplicativo: uma lista de destinos com cabeçalho e rodapé opcionais. Ela pode ser recolhida para exibir apenas ícones e, em uma janela estreita, passa para um painel sobreposto."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Uma barra lateral alta com o cabeçalho Acme, listando Caixa de entrada, Projetos, Calendário e Configurações, com Caixa de entrada ativa e um rodapé com o texto Conectado como Alex, ao lado de uma linha de texto que orienta a escolher um destino" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Uma barra lateral alta com o cabeçalho Acme, listando Caixa de entrada, Projetos, Calendário e Configurações, com Caixa de entrada ativa e um rodapé com o texto Conectado como Alex, ao lado de uma linha de texto que orienta a escolher um destino" width="587" height="475">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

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

NewSidebar é uma navegação recolhível que se transforma em um painel sobreposto em janelas estreitas. Options.ID é substituído por id. Use Into para acessar seu \*Sidebar.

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

SidebarOptions compõe uma única árvore de navegação com espaços opcionais para cabeçalho e rodapé. Em áreas de exibição estreitas, a mesma árvore preservada passa para um Sheet modal; os valores de entrada e os destinos selecionados são mantidos durante a mudança. O padrão de Width é 256, o de CollapsedWidth é 56 e o de Breakpoint é 768 pixels lógicos.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem é um destino de navegação. Icon é um rótulo curto e opcional em forma de glifo, usado quando a barra está recolhida; caso contrário, é usada a primeira letra de Text.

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

#### Métodos

```go
func (s *Sidebar) Open() error
```

Open expande a barra de navegação no desktop; em dispositivos móveis, abre o painel modal e move o foco para os controles já existentes nele.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive altera a seleção sem invocar o callback da ação de navegação.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle recolhe a barra de navegação no desktop ou abre e fecha seu painel em dispositivos móveis.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar` com qualquer um dos nomes acima.
