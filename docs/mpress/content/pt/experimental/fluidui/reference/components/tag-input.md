---
title: "Entrada de tags"
description: "Uma entrada de tags contém uma lista de tags curtas. Enter ou uma vírgula adiciona uma tag, Backspace ou o botão de remoção exclui uma, e um validador pode rejeitar uma tag com uma mensagem."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="Um campo Tópicos com uma descrição abaixo do rótulo e três tags — go, gpu e desktop —, cada uma com um botão de remoção, seguidas de uma caixa vazia para adicionar outra" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="Um campo Tópicos com uma descrição abaixo do rótulo e três tags — go, gpu e desktop —, cada uma com um botão de remoção, seguidas de uma caixa vazia para adicionar outra" width="588" height="106">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput edita uma lista de valores curtos exibidos como chips. Options.ID é substituído por id. Use Into para acessar seu \*TagInput.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions configura um controle de texto tokenizado. As tags são valores, e não widgets filhos, portanto a aplicação é responsável por seu significado. Enter e qualquer separador configurado confirmam o rascunho; sair do campo também o confirma.

Separators usa uma vírgula como padrão quando é nil. Um slice vazio não nil permite que somente Enter confirme. Validate é executado depois das verificações de remoção de espaços em branco, duplicidade e MaxTags. A comparação de duplicatas ignora maiúsculas e minúsculas, a menos que AllowDuplicates esteja definido. Todos os métodos e callbacks devem ser executados na goroutine de atualização da interface.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput é um campo de tags retido. Os botões dos chips removem tags quando ativados pelo ponteiro ou teclado; a entrada de rascunho mantém a edição de texto convencional.

#### Métodos

```go
func (t *TagInput) AddTag(value string) error
```

AddTag valida e acrescenta uma tag. Os valores inválidos são mantidos em Errors e informados por meio de OnChange; eles nunca substituem as tags atuais.

```go
func (t *TagInput) Error() error
```

Error retorna o erro de validação mais recente ou nil.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors retorna uma cópia dos erros de validação atuais.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag remove a primeira tag que corresponda exatamente e informa se ela existia.

```go
func (t *TagInput) Root() *Widget
```

Root retorna o widget raiz retido.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags substitui as tags aceitas após a validação. Ele emite OnChange somente quando o slice realmente muda.

```go
func (t *TagInput) Tags() []string
```

Tags retorna uma cópia das tags aceitas na ordem de exibição.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput monta uma entrada de tags e retorna seu controlador. Parent e Flex posicionam a raiz; o próprio campo cresce à medida que os chips passam para linhas adicionais.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput` com qualquer um dos nomes acima.
