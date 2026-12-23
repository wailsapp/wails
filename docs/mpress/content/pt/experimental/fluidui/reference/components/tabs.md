---
title: "Abas"
description: "As abas exibem um painel de conteúdo relacionado por vez, escolhido em uma linha de rótulos. As teclas de seta permitem navegar entre as abas, e uma aba pode ser desabilitada ou exibir um ícone."
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="Uma linha com três abas — Conta, Senha e Cobrança esmaecida — com a aba Conta selecionada e, abaixo, seu cartão contendo um campo de nome de exibição" width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="Uma linha com três abas — Conta, Senha e Cobrança esmaecida — com a aba Conta selecionada e, abaixo, seu cartão contendo um campo de nome de exibição" width="828" height="308">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func tabsExample() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard(fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}
```

## API

### NewTabs

```go
func NewTabs(props TabsProps) Element
```

NewTabs mantém todos os painéis, portanto as edições persistem ao alternar entre as abas. Um Value vazio seleciona a primeira aba habilitada. Os painéis ocultos não participam do layout nem do teste de acerto.

### TabsProps

```go
type TabsProps struct {
	Items          []TabItem
	Value          string
	Variant        Variant
	OnChange       func(string)
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	// Toolbar sits in the tab strip after the tabs, as an IDE's tool windows have
	// theirs: buttons for what the tabs show.
	Toolbar []Element
}
```

### TabItem

```go
type TabItem struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the tab label.
	Icons    IconSlots
	Children []Element
}
```

### TabsOrientation

```go
type TabsOrientation string
```

```go
const (
	TabsHorizontal TabsOrientation = "horizontal"
	TabsVertical   TabsOrientation = "vertical"
)
```

### TabsActivationMode

```go
type TabsActivationMode string
```

```go
const (
	TabsAutomatic TabsActivationMode = "automatic"
	TabsManual    TabsActivationMode = "manual"
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs` com qualquer um dos nomes acima.
