---
title: "Lista do inspetor"
description: "Uma lista do inspetor mostra valores nomeados no estilo das ferramentas de desenvolvimento de um navegador. As linhas podem ter uma caixa de seleção para desativá-las, uma amostra de cor, um valor tachado e uma origem à direita."
slug: "experimental/fluidui/reference/components/inspector-list"
sourcePath: "experimental/fluidui/reference/components/inspector-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/inspector-list-dark.webp?theme=dark" alt="Uma lista de declarações CSS para button.primary, cada uma com uma caixa de seleção, um nome, um valor e uma linha de origem, incluindo uma cor com uma amostra azul e uma declaração tachada" width="794" height="211">
<img src="/assets/fluidui/reference/inspector-list-light.webp?theme=light" alt="Uma lista de declarações CSS para button.primary, cada uma com uma caixa de seleção, um nome, um valor e uma linha de origem, incluindo uma cor com uma amostra azul e uma declaração tachada" width="794" height="211">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite um.

```go
func inspectorListExample() fluidui.Element {
	ink := fluidui.RGB(0x2563eb)
	return fluidui.NewInspectorList(fluidui.InspectorListOptions{
		NameWidth: 120,
		Flex:      &fluidui.FlexStyle{Height: fluidui.Px(140)},
		Rows: []fluidui.InspectorRow{
			{ID: "selector", Kind: fluidui.InspectorValue, Plain: true, Name: "button.primary {"},
			{ID: "display", Name: "display", Value: "flex", Checkable: true, Checked: true, Trailing: "app.css:12"},
			{ID: "padding", Name: "padding", Value: "8px 16px", Checkable: true, Checked: true, Trailing: "app.css:13"},
			{ID: "color", Name: "color", Value: "#2563eb", Swatch: &ink, Checkable: true, Checked: true, Trailing: "app.css:14"},
			{ID: "border", Name: "border", Value: "1px solid", Checkable: true, Strike: true, Trailing: "app.css:15"},
			{ID: "end", Plain: true, Name: "}"},
		},
	})
}
```

## API

### NewInspectorList

```go
func NewInspectorList(o InspectorListOptions) Element
```

NewInspectorList é uma lista de nomes e valores, como um inspetor mostra as propriedades do que está selecionado: linhas que podem ser desativadas, expandidas, coloridas ou usadas para executar ações. Options.ID é substituído por id. Use Into para acessar seu \*InspectorList.

### InspectorListOptions

```go
type InspectorListOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Rows       []InspectorRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	// FontFamily defaults to monospace for inspector compatibility.
	FontFamily FontFamily
	// NameWidth aligns values in a column when nonzero.
	NameWidth                     float64
	OnSelect, OnActivate, OnHover func(id string)
	// OnToggle reports a press on a row's checkbox, with the state it asks for;
	// OnSwatch a press on its colour swatch, with the swatch's rectangle.
	OnToggle func(id string, checked bool)
	OnSwatch func(id string, swatch Rect)
	// OnExpand reports a press on an expandable row's disclosure triangle.
	OnExpand func(id string)
	// OnAction reports a press on a row's Action button.
	OnAction func(id string)
	// OnKey sees keys for the selected row before the list's own navigation;
	// return true to consume one (Left and Right to close and open a row).
	OnKey func(id string, key Key, mods Modifiers) bool
}
```

### InspectorRow

```go
type InspectorRow struct {
	ID         string
	Kind       InspectorRowKind
	Name       string
	Value      string
	ValueSpans []TextSpan
	// Trailing is painted right-aligned and muted (a source, a count).
	Trailing string
	// Strike crosses the declaration out; Muted dims it; Important marks it.
	Strike, Muted, Important bool
	// Swatch paints a colour square before the value.
	Swatch *color.NRGBA
	// Checkable rows show a checkbox in the gutter on hover and selection, and
	// always when unchecked: a declaration that can be switched off.
	Checkable, Checked bool
	// Plain draws Name without the colon after it: a row that is not a property.
	Plain bool
	// FontFamily overrides the list's face for this row.
	FontFamily FontFamily
	// Color, when set, colours the row's text instead of the property colours.
	Color  *color.NRGBA
	Indent int
	// Action is a small button at the right end of the row (OnAction receives its press).
	Action string
	// Syntax colours Value as a JavaScript value would be: strings, numbers,
	// keywords, element tags and property names each in their own colour.
	Syntax bool
	// MutedName draws Name in the muted ink (an array index, a prototype).
	MutedName bool
	// Expandable rows show a disclosure triangle (Expanded: open).
	Expandable, Expanded bool
}
```

InspectorRow é uma linha de uma lista de propriedades.

### InspectorRowKind

```go
type InspectorRowKind uint8
```

InspectorRowKind indica o que uma linha de uma lista de propriedades representa.

```go
const (
	InspectorValue  InspectorRowKind = iota // Name: Value
	InspectorHeader                         // a section title, with an optional muted Value and Trailing text
	InspectorNote                           // one muted line (Name)
	InspectorSpacer                         // an empty row
)
```

### UI.AddInspectorList

```go
func (ui *UI) AddInspectorList(o InspectorListOptions) (*InspectorList, error)
```

AddInspectorList adiciona uma lista do inspetor à interface do usuário, assim como NewInspectorList e AddTree.

### InspectorList

```go
type InspectorList struct {
	// contains filtered or unexported fields
}
```

InspectorList é uma lista virtualizada de linhas de nome/valor, com cabeçalhos de seção, controles de expansão, texto tachado e amostras de cor: o formato de um painel de estilos ou de valores calculados. Todos os métodos devem ser executados na goroutine da interface do usuário.

#### Métodos

```go
func (p *InspectorList) Hovered() string
```

```go
func (p *InspectorList) Reveal(id string)
```

Reveal rola a tela para tornar uma linha visível.

```go
func (p *InspectorList) Root() *Widget
```

```go
func (p *InspectorList) RowBounds(id string) Rect
```

RowBounds é o retângulo de uma linha na área de visualização (vazio quando a linha não é exibida).

```go
func (p *InspectorList) Rows() []InspectorRow
```

```go
func (p *InspectorList) Select(id string)
```

Select seleciona uma linha pelo ID e rola a tela para torná-la visível, sem chamar OnSelect.

```go
func (p *InspectorList) Selected() string
```

```go
func (p *InspectorList) SetRows(rows []InspectorRow)
```

SetRows substitui as linhas, mantendo a seleção pelo ID.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInspectorList` com qualquer um dos nomes acima.
