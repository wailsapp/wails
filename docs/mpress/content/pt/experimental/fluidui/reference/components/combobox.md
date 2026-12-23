---
title: "Combobox"
description: "Um combobox é um campo de entrada de texto com uma lista de sugestões que é reduzida à medida que o usuário digita. Ele é adequado para listas longas e permite limpar a opção escolhida."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="Um combobox com o texto de espaço reservado Pesquise um framework e a lista aberta abaixo dele, exibindo Wails, Gio, Ebitengine e Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="Um combobox com o texto de espaço reservado Pesquise um framework e a lista aberta abaixo dele, exibindo Wails, Gio, Ebitengine e Fyne" width="487" height="315">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar na árvore de uma janela que aceite esse tipo.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions configura um combobox editável de seleção única. Selected é um Value confirmado, enquanto Query é o rótulo editável. O ID+"::input" gerado oferece suporte à seleção normal de texto, ao histórico de edições e à área de transferência. Depois de Add, use os setters em vez de atribuir valores diretamente a Selected ou Query.

A filtragem preserva a ordem das opções e procura correspondências de substrings sem diferenciar maiúsculas de minúsculas nos rótulos e em Keywords. Filter pode fornecer correspondência sensível à localidade ou outra política; o comportamento padrão não reproduz as regras de localidade de Intl.Collator. MaxHeight limita a lista rolável (348 pixels lógicos por padrão). AutoHighlight seleciona o primeiro resultado habilitado durante a digitação; caso contrário, somente as teclas de seta e o movimento do ponteiro destacam resultados. Por padrão, a navegação retorna ao início ao chegar ao fim.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption representa uma única opção. Value não pode estar vazio e deve ser exclusivo; por padrão, Text usa o valor de Value. As opções desabilitadas permanecem visíveis, mas não podem ser selecionadas.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection é um instantâneo imutável da opção confirmada. Ambos os campos ficam vazios após a limpeza; resultados destacados não são seleções.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox abre a lista ancorada enquanto o foco do teclado permanece no campo de entrada.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox` com qualquer um dos nomes acima.
