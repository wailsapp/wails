---
title: "Visualização de diferenças"
description: "Uma visualização de diferenças mostra, linha por linha, o que mudou entre dois textos, com números das linhas antigas e novas, marcadores de adição e subtração e linhas sombreadas. As linhas adicionadas e removidas mantêm as cores de sintaxe."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Uma comparação unificada de uma função Go, em que uma linha é removida em vermelho e duas linhas são adicionadas em verde, com números de linha à esquerda" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Uma comparação unificada de uma função Go, em que uma linha é removida em vermelho e duas linhas são adicionadas em verde, com números de linha à esquerda" width="828" height="319">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView é uma comparação unificada com números de linha e marcadores +/-. Options.ID é substituído por id. Use Into para acessar seu \*DiffView.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText calcula as diferenças entre linhas sem normalizar as terminações de linha. Pode ser executado em uma goroutine de trabalho. O cancelamento do contexto limita a fase de correspondência; para grandes entradas sem correspondência, usa uma substituição completa em vez de realizar trabalho quadrático.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView exibe uma comparação unificada entre linhas, com números de linha de antes e depois, marcadores +/- e sombreamento de linhas adaptado ao tema. Seu documento usa a rolagem e a renderização da área de visualização de TextView. Calcule as diferenças fora da thread com CompareText.

#### Métodos

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount conta blocos contíguos de alterações. ScrollToChange usa indexação a partir de zero.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff copia os dados recebidos e redefine a rolagem. Um tipo de linha malformado mantém o documento anterior intacto. O texto de uma linha de diferenças deve conter, no máximo, uma linha do código-fonte.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView` com qualquer um dos nomes acima.
