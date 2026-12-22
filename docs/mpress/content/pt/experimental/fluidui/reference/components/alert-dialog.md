---
title: "Caixa de diálogo de alerta"
description: "Uma caixa de diálogo de alerta pede ao usuário que confirme uma ação que não pode ser desfeita. Ela é modal, ignora cliques fora dela e, quando CancelID identifica seu botão Cancelar, coloca o foco nesse botão para que pressionar Enter nunca confirme a ação por acidente."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="Uma caixa de diálogo de alerta aberta perguntando “Excluir este projeto?”, com um aviso de que a ação não pode ser desfeita e os botões Cancelar e Excluir, sobre uma janela escurecida com um botão Excluir projeto" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="Uma caixa de diálogo de alerta aberta perguntando “Excluir este projeto?”, com um aviso de que a ação não pode ser desfeita e os botões Cancelar e Excluir, sobre uma janela escurecida com um botão Excluir projeto" width="840" height="324">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite um.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog é uma confirmação composta por título, descrição e botões. Sem um FooterID, uma única linha é o rodapé, assim como uma última linha de botões; botões sem linha recebem uma. Consulte AlertDialog.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions configura um modal de confirmação. CancelID identifica o descendente habilitado que recebe o foco inicial, independentemente da ordem de inserção. Sem um controle de cancelamento disponível, o próprio modal recebe o foco. Os botões podem usar CloseTarget para fechá-lo. Pressionar o ponteiro fora do modal nunca o fecha. FooterID pode, opcionalmente, identificar um filho direto do tipo FlexKind; sua disposição responsiva corresponde à de AlertDialogFooter. Small usa a variante compacta e centralizada de 320 px do shadcn.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay exibe uma caixa de diálogo ou um popover, emite OpenChange e coloca o foco no primeiro filho habilitado. Ao fechar, restaura o foco anterior. As caixas de diálogo mantêm o foco do teclado dentro delas.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay fecha uma sobreposição e todas as sobreposições ou seletores aninhados sem ativar um controle abaixo dela.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog` com qualquer um dos nomes acima.
