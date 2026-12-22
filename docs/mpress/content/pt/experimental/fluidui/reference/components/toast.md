---
title: "Toast"
description: "Um toast é uma mensagem breve que aparece em um canto da janela e desaparece sozinha. Adicione um NewToaster à janela e, em seguida, inclua toasts nele por meio do seu código, com uma ação opcional, como Desfazer."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="Uma janela com os botões Salvar e Falhar e, no canto inferior direito, dois cartões de toast: Alterações salvas, com os botões Desfazer e Dispensar, e Não foi possível salvar, em vermelho" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="Uma janela com os botões Salvar e Falhar e, no canto inferior direito, dois cartões de toast: Alterações salvas, com os botões Desfazer e Dispensar, e Não foi possível salvar, em vermelho" width="554" height="383">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite esse valor.

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster exibe notificações em um canto da janela. Coloque-o diretamente na raiz, por último, para que os toasts sejam desenhados acima dos elementos irmãos: ali, ele não ocupa espaço. Options.ID é substituído por id. Use Into para acessar seu \*Toaster e, em seguida, chame Add.

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### Métodos

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add coloca uma notificação real na fila e retorna seu ID estável. A contagem dos tempos limite é pausada enquanto o ponteiro está sobre a notificação ou ela está com o foco do teclado. O tempo das entradas na fila só avança quando elas estão visíveis.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear mantém os toasts em um canto inferior, a esta distância acima do rodapé da janela, para deixar livre uma barra que o aplicativo tenha colocado ali. O valor zero libera novamente a área do rodapé.

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster` com qualquer um dos nomes acima.
