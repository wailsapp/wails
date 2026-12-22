---
title: "Entrada numérica"
description: "Um campo de entrada numérica permite editar um número com o teclado, as teclas de seta ou arrastando o próprio campo. Ele pode incluir uma unidade, palavras-chave como auto, um incremento e limites."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="Duas entradas numéricas: a primeira mostra 240 com uma lista suspensa de unidades em px, e a segunda mostra 0.3 com o sufixo s; abaixo delas, aparece a linha Largura: 240px" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="Duas entradas numéricas: a primeira mostra 240 com uma lista suspensa de unidades em px, e a segunda mostra 0.3 com o sufixo s; abaixo delas, aparece a linha Largura: 240px" width="392" height="214">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar
em qualquer lugar que aceite esse tipo na árvore de uma janela.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput edita um número, geralmente com uma unidade. Options.ID é substituído por id. Use Into para acessar seu \*NumberInput.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions configura um campo numérico com uma unidade opcional ao lado, ambos combinados em um único controle. Units fornece uma lista suspensa, enquanto Suffix é a alternativa para uma única unidade fixa. Keywords são valores sem número, como auto: eles são adicionados à lista suspensa e, ao selecionar um deles, o número fica desativado até que uma unidade seja selecionada novamente.

O valor padrão de Step é 1, e Precision é o número máximo de casas decimais que um valor mantém, nunca inferior ao necessário para Step. Se Min ou Max for nil, o limite correspondente fica aberto. Value é restringido aos limites à medida que é digitado ou arrastado, não quando é fornecido; portanto, um valor fora do intervalo em um arquivo ainda é exibido.

OnChange é acionado para cada valor percorrido por um gesto, e OnCommit uma vez ao final; assim, cada OnCommit corresponde a uma etapa de desfazer. Um arrasto, uma edição digitada, o pressionamento de uma tecla de seta e cada incremento da roda são, individualmente, um gesto. Pressionar Escape durante um arrasto restaura o valor, que é informado por OnChange e finalizado por OnCommit como qualquer outro. Apenas digitar não aciona nada até pressionar Enter ou sair do campo.

AllowEmpty permite limpar o campo, gerando um valor Empty, e Default define de onde começa o incremento quando o campo está vazio. OnText recebe o texto digitado que não constitui um valor, como calc(100% - 8px); retornar true o aceita. Caso contrário, o campo é marcado como inválido e o texto permanece para ser corrigido.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue é o que um NumberInput contém: um número e sua unidade; uma palavra-chave sem número, como auto; ou, com AllowEmpty, nada. Number e Unit não têm significado quando Keyword está definido ou Empty é true.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit é uma opção na lista suspensa de unidades de um NumberInput. Value é o que um NumberValue contém e o que uma pessoa digita após o número; Label usa esse valor por padrão. Step e Precision substituem os valores do campo para essa unidade: um rem avança menos do que um pixel. Factor é o tamanho da unidade em qualquer base compartilhada por toda a lista, como px 1 e rem 16. Duas unidades com Factor são convertidas entre si ao selecionar uma unidade e em cálculos digitados, como 1rem+4px. Uma unidade sem Factor mantém o número inalterado.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit cria um Min ou Max para NumberInputOptions.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput monta uma entrada numérica e retorna seu controlador.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput` com qualquer um dos nomes acima.
