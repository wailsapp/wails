---
title: "Painel lateral"
description: "Um painel lateral desliza para dentro a partir de uma das bordas da janela para uma tarefa secundária, como configurações, enquanto a página permanece atrás dele. Ele é modal e pode ser fechado com a tecla Escape, pelo botão de fechar ou com um clique fora dele."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="Um painel lateral aberto na borda direita, com o título Configurações, uma descrição, um campo de entrada para o nome de exibição, um interruptor de Notificações por e-mail ativado e um botão Salvar alterações, sobre uma janela escurecida" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="Um painel lateral aberto na borda direita, com o título Configurações, uma descrição, um campo de entrada para o nome de exibição, um interruptor de Notificações por e-mail ativado e um botão Salvar alterações, sobre uma janela escurecida" width="475" height="475">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet é um painel que desliza para dentro a partir de uma borda da janela. Seus filhos comuns são empilhados abaixo do título e da descrição, com um espaçamento de 16px, e podem ser rolados quando são mais altos do que o espaço disponível. Se o último filho for uma linha de botões, ou for o filho indicado por FooterID, ele será o rodapé na parte inferior. Defina uma área de rolagem como Options.ContentID para organizar o conteúdo por conta própria ou posicione os filhos com Bounds para colocá-los com exatidão.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions controla um painel modal ancorado à área de visualização. O valor padrão de Side é right. Extent é uma largura opcional (left/right) ou altura opcional (top/bottom); o valor zero usa a largura lateral responsiva do shadcn ou a altura do conteúdo do painel horizontal. FooterID indica opcionalmente um filho direto do tipo FlexKind. Seus filhos são organizados verticalmente com um espaçamento de 8px, e o rodapé permanece a 16px das bordas do painel. Text e Content fornecem o título e a descrição; omita-os para usar filhos de cabeçalho personalizados. As coordenadas dos filhos comuns começam no interior da borda única.

### SheetSide

```go
type SheetSide string
```

SheetSide é a borda da área de visualização à qual um painel lateral se prende.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay exibe uma caixa de diálogo ou um popover, emite OpenChange e coloca o foco no primeiro filho habilitado. Ao fechar, o foco anterior é restaurado. As caixas de diálogo mantêm o foco do teclado dentro delas.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay fecha uma sobreposição e quaisquer sobreposições ou seletores aninhados sem ativar um controle abaixo dela.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet` com qualquer um dos nomes acima.
