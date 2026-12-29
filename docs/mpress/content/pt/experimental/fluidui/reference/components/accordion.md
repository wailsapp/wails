---
title: "Acordeão"
description: "Um acordeão é uma pilha de cabeçalhos que podem ser abertos individualmente para revelar seu conteúdo. Abra uma ou várias seções por vez e permita que a seção aberta seja fechada novamente."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="Uma lista de três perguntas com setas de expansão; a primeira, sobre envio, está aberta e mostra a resposta, enquanto as outras duas estão fechadas" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="Uma lista de três perguntas com setas de expansão; a primeira, sobre envio, está aberta e mostra a resposta, enquanto as outras duas estão fechadas" width="828" height="298">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func accordionExample() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}
```

## API

### NewAccordion

```go
func NewAccordion(props AccordionProps) Element
```

NewAccordion compõe elementos filhos de conteúdo reais abaixo de cada acionador. O conteúdo fechado permanece retido, mas não ocupa espaço no layout.

### AccordionProps

```go
type AccordionProps struct {
	Items                 []AccordionItem
	Values                []string
	Multiple, Collapsible bool
	OnChange              func([]string)
}
```

### AccordionItem

```go
type AccordionItem struct {
	Value, Title, Description string
	Disabled                  bool
	// Icons place Lucide icons beside the title; the disclosure chevron keeps its own slot.
	Icons    IconSlots
	Children []Element
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion` com qualquer um dos nomes acima.
