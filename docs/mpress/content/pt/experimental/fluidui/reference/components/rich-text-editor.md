---
title: "Editor de rich text"
description: "Um editor de rich text edita texto formatado com títulos, negrito, itálico, listas e links. O documento é um valor simples que pode ser salvo como Markdown ou HTML e relata todas as alterações."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="Um editor exibindo notas de versão com um título, um parágrafo com palavras em negrito e itálico e uma lista com marcadores, com uma contagem de caracteres abaixo" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="Um editor exibindo notas de versão com um título, um parágrafo com palavras em negrito e itálico e uma lista com marcadores, com uma contagem de caracteres abaixo" width="828" height="361">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo de valor.

```go
func richTextEditorExample() fluidui.Element {
	status := fluidui.NewText("Edit the note, or select text to format it", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRichTextEditor(fluidui.RichTextEditorOptions{
			Document: fluidui.ParseRichTextMarkdown("# Release notes\n\nVersion **2.4** is out. It adds *offline mode* and fixes the sync bug.\n\n- Faster start-up\n- Dark theme for the editor\n- Fewer crashes on resume\n"),
			Label:    "Release notes",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(190)},
			OnChange: func(d fluidui.RichTextDocument) {
				status.Widget.Text = fmt.Sprintf("%d characters", d.TextLength())
			},
		}),
		status)
}
```

## API

### NewRichTextEditor

```go
func NewRichTextEditor(options RichTextEditorOptions) Element
```

NewRichTextEditor é um documento editável dentro de uma área de rolagem nativa. Options.ID é substituído por id. Use Into para acessar seu \*RichTextEditor.

### RichTextEditorOptions

```go
type RichTextEditorOptions struct {
	ID, Parent        string
	Document          RichTextDocument
	Bounds            Rect
	Flex              *FlexStyle
	Placeholder       string
	Label             string
	Description       string
	OnChange          func(RichTextDocument)
	ReadOnly          bool
	OnLink            func(string)
	ResolveAttachment func(RichTextAttachment) *Bitmap
}
```

RichTextEditorOptions configura um documento de rich text editável. Document é copiado e normalizado; OnChange recebe uma cópia independente após cada alteração de conteúdo ou formatação. Label fornece o nome acessível.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument é o valor serializável editado por um RichTextEditor. Cada trecho de texto pertence a exatamente um bloco; os blocos são separados por uma quebra de linha lógica. Os spans adjacentes com marcas iguais são mesclados por Normalized.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown reutiliza o analisador nativo de Markdown. As tabelas se tornam parágrafos com tabulações; os outros blocos compatíveis mantêm a estrutura do documento.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor monta um documento editável dentro de uma área de rolagem nativa.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor é um documento editável nativo com marcas inline e blocos de parágrafo ou lista. Chame Focus antes de enviar texto ou entradas de teclado. Os métodos de ponteiro, teclado e barra de ferramentas compartilham um único histórico de desfazer, que registra tanto o texto quanto a formatação.

#### Métodos

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks retorna as marcas que serão aplicadas ao texto digitado em seguida.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes retorna o estilo que será aplicado ao novo texto na seleção atual.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo informa se há uma etapa disponível para refazer.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo informa se há uma etapa disponível para desfazer.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document retorna uma cópia independente do documento atual.

```go
func (e *RichTextEditor) Focus() error
```

Focus move o foco do teclado para o documento editável.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format aplica uma alteração de estilo à seleção ou ao texto digitado posteriormente. O callback é executado para os caracteres selecionados. Ele não deve modificar o editor.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs altera todos os parágrafos abrangidos pela seleção em uma única etapa de desfazer.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment insere um objeto selecionável. ResolveAttachment fornece seus pixels.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText retorna o texto do documento com quebras de linha entre os blocos.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo reaplica a próxima edição desfeita.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection insere texto simples com o estilo de digitação atual em uma única etapa de desfazer.

```go
func (e *RichTextEditor) Root() *Widget
```

Root retorna o widget da área de rolagem do editor.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText retorna o texto selecionado na ordem do documento.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection retorna a âncora e o cursor ativo como deslocamentos em runas. As quebras de linha entre blocos contam como um deslocamento.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind aplica um tipo estrutural de bloco a todos os blocos selecionados ou ao bloco do cursor quando a seleção está recolhida.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument substitui o documento e redefine o histórico de desfazer. A seleção é limitada ao novo texto.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink define um link da Web ou de e-mail. Esquemas não seguros são rejeitados mesmo quando um host fornece OnLink.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList converte os blocos selecionados em itens de lista com marcadores ou numerados.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph converte os blocos selecionados em parágrafos.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection define a âncora e o cursor sem alterar o conteúdo.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold aplica ou remove o negrito na seleção ou alterna as marcas do próximo caractere digitado quando a seleção está recolhida.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode aplica ou remove código inline.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic aplica ou remove o itálico.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark aplica uma marca a uma seleção não vazia. Quando todos os caracteres selecionados já possuem essa marca, ela é removida. Uma seleção recolhida afeta apenas o texto digitado posteriormente.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo restaura o conteúdo, a formatação e a seleção anteriores.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor` com qualquer um dos nomes acima.
