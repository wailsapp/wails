---
title: "Caixa de diálogo"
description: "Uma caixa de diálogo é uma janela sobre o aplicativo que mantém o foco até ser fechada. Um botão a abre ao defini-la como seu Trigger, e a tecla Escape, o botão de fechar ou um botão que a defina como seu CloseTarget a fecha. Pressionar fora dela também a fecha, a menos que StayOpen esteja definido."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="Uma caixa de diálogo aberta intitulada Editar perfil, com uma descrição, um campo de texto e um botão Concluir, sobre uma janela escurecida com o botão Abrir caixa de diálogo que a abriu" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="Uma caixa de diálogo aberta intitulada Editar perfil, com uma descrição, um campo de texto e um botão Concluir, sobre uma janela escurecida com o botão Abrir caixa de diálogo que a abriu" width="840" height="319">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite um.

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog é centralizado na área de exibição. Seus filhos comuns formam uma pilha vertical de conteúdo com um espaçamento de 16px. ContentID seleciona um contêiner de conteúdo personalizado; FooterID mantém um rodapé nomeado fora dessa pilha e, quando não há um, o último filho, se for uma linha de botões, é o rodapé. ManualPosition usa os filhos e Bounds conforme fornecidos.

A caixa de diálogo tem a altura combinada de seu título, conteúdo e rodapé, limitada à altura da janela menos uma margem de 16px. Acima desse limite, o conteúdo rola dentro de uma área de rolagem ID::scroll, que se torna Options.ContentID, enquanto o título e o rodapé permanecem fixos. Se Height for definido na caixa de diálogo, ele determinará a altura em vez disso.

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions usa o posicionamento centralizado e relativo à área de exibição do shadcn. A largura padrão é limitada a 512px a partir do ponto de quebra de 640px e, abaixo dele, deixa margens laterais de 16px. Height engloba o cabeçalho, os filhos e o filho flexível opcional FooterID. ContentID pode nomear um filho direto flexível ou de área de rolagem; ele preenche o espaço entre o cabeçalho e o rodapé com preenchimento lateral de 24px e espaçamentos de 16px. Uma área de rolagem sem um Height próprio assume a altura de seu conteúdo, e a caixa de diálogo cresce com ela até a altura da janela menos margens de 16px; acima desse limite, a área de rolagem rola, enquanto o cabeçalho e o rodapé permanecem fixos. A altura definida por Height, MinHeight, MaxHeight ou Bounds na caixa de diálogo determina a altura em vez disso. Enquanto ela está aberta, uma alteração na altura do conteúdo faz com que transicione suavemente para o novo tamanho em torno do centro. As coordenadas dos filhos começam dentro da borda, assim como em painéis laterais e caixas de diálogo de alerta. ManualPosition mantém os Bounds fornecidos e as coordenadas relativas ao ancestral.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay exibe uma caixa de diálogo ou um popover, emite OpenChange e atribui o foco ao primeiro filho habilitado. Ao fechar, o foco anterior é restaurado. As caixas de diálogo retêm o foco do teclado.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog` com qualquer um dos nomes acima.
