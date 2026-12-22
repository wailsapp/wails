---
title: "Eventos e ações"
description: "Responda a cliques, alterações e teclas, execute trabalhos lentos fora da thread da interface e informe erros."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Há duas maneiras de responder ao usuário. Um manipulador como `OnClick` é executado imediatamente na thread da interface. Uma ação fornecida a `Do` aguarda sua vez e é executada fora dela.

| | Executado em | Use para |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | a thread da interface | alterações rápidas: definir uma propriedade, abrir algo |
| `Do`, `DoWith` | a fila de ações da janela | trabalho que pode bloquear: salvar um arquivo, chamar um serviço |

A thread da interface desenha a janela e processa as entradas. Um manipulador que a bloqueia congela a janela.

## Manipuladores

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` recebe um `func()`.
- `OnChange` é executado sempre que um valor muda. Ele recebe um `func(string)`, `func(bool)` ou `func(float64)`, conforme o controle. Abas recebem um `func(string)`, e um acordeão recebe um `func([]string)`. Uma função de qualquer outro tipo causa panic na maioria dos controles.
- `OnCommit` é executado quando a edição termina: ao pressionar Enter em um campo de uma linha ou ao soltar um controle deslizante.
- Alguns elementos têm manipuladores próprios, como `OnScroll`, `OnOpenChange` e `OnFileDrop`. Uma lista tem `OnRow`. `OnFileDrop` e `OnRow` são executados na fila de ações.

Um manipulador é executado **antes** de os vínculos gravarem o novo valor. Em `OnChange`, use o argumento. Uma propriedade vinculada ao mesmo controle ainda contém o valor antigo. Uma ação é executada depois da gravação e, portanto, lê o novo valor.

## Ações

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` executa sua função quando o controle é usado: ao clicar em um botão, pressionar Enter em um campo de uma linha, soltar um controle deslizante ou alterar uma caixa de seleção, um interruptor, uma lista de seleção e similares. Um elemento que não oferece nenhuma ação, como uma linha de texto, causa um erro.

- Cada janela tem uma fila. As ações são executadas uma por vez, na ordem em que ocorreram. Uma ação lenta não congela a janela, mas as ações que vêm depois aguardam.
- Uma ação que ainda estiver em execução após 10 segundos exibirá uma notificação temporária "Ainda trabalhando". A ação continuará sendo executada.
- Quando há 256 ações aguardando, novas ações são recusadas.

Uma ação lê os valores quando é executada, possivelmente depois que o usuário já digitou outra coisa. `DoWith` recebe o valor que existia quando o botão foi pressionado:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Voltar à interface

Para alterar o que aparece na tela a partir de uma ação ou de qualquer goroutine, defina uma propriedade. Os vínculos cuidam do restante.

Para algo que não pode ser expresso por uma propriedade, como mover o foco, use `Post`. Ele executa uma função na thread da interface e pode ser chamado por qualquer goroutine:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` retorna `false` depois que a janela é fechada.

### Acessar a janela pelo seu código

`ui` é o `*fluidui.UI` da janela. `window.WithView` o fornece a você antes que a janela seja exibida:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Cada janela tem o seu próprio; portanto, dê a cada janela sua própria variável.

## Erros

Retorne um erro de uma ação, e o usuário verá uma notificação temporária intitulada "Isso não funcionou" com o texto do erro. As ações posteriores ainda serão executadas. Uma ação que causa panic é informada da mesma maneira.

Para tratar as falhas por conta própria, defina `OnActionError` e retorne `true` para indicar que você avisou o usuário. Retorne `false` para manter a notificação temporária. Defina-o antes que a janela seja exibida:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Ele pode ser executado em qualquer goroutine; portanto, nele, apenas defina propriedades ou use `Post`. Ele também recebe o aviso após 10 segundos: `errors.Is(failure, fluidui.ErrActionStalled)` indica qual é o caso.

Manipuladores como `OnClick` não retornam nada. Exiba suas falhas por meio de uma propriedade.

Um trabalho que não seja uma ação, como uma goroutine própria, pode informar seus erros da mesma maneira com `ReportError`, que pode ser chamado com segurança por qualquer goroutine. `ui` é a interface da janela, obtida em [Acessar a janela pelo seu código](#acessar-a-janela-pelo-seu-cdigo):

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Atalhos de teclado

Para criar um atalho que execute seu próprio código, adicione `KeyBindings` às opções da janela:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

Um vínculo de tecla é executado em sua própria goroutine, não na thread da interface. `Enqueue` coloca o trabalho na mesma fila que `Do` e deve ser chamado na thread da interface, daí o uso de `Post`. `app.KeyBinding` e aceleradores de menu também funcionam. Uma tecla digitada em um campo é deixada para o campo processar.

`UI.OnKey` recebe as teclas na thread da interface, antes dos vínculos de tecla da janela. Retorne `true` quando tiver processado uma delas. Defina-o em `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Um menu ou uma caixa de diálogo aberta recebe a tecla primeiro, assim como um widget em foco que saiba processá-la. Retornar `true` para uma tecla como Enter ou Backspace impede que o campo em foco a receba.

## Eventos do Wails

Uma janela FluidUI não precisa de eventos para alterar o que exibe: uma propriedade faz isso. Os eventos do Wails continuam disponíveis para o que acontece fora da janela, como em qualquer aplicação Wails. `app.Event.On` recebe um evento personalizado de um serviço, de outra janela ou de uma página Web, e `OnWindowEvent` recebe os eventos da própria janela, como o de foco:

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

Um callback é executado em sua própria goroutine, não na thread da interface; portanto, defina nele uma propriedade, como neste exemplo, ou use `Post`. Para avisar outros componentes, chame `app.Event.Emit("name", data)` em uma ação ou em um manipulador. Uma janela Web na mesma aplicação também recebe o evento: consulte [Janelas Web e FluidUI juntas](/experimental/fluidui/windows/#web-and-fluidui-windows-together).

## Trabalho demorado, progresso e cancelamento

Um `fluidui.Job` executa um trabalho demorado como uma ação que pode ser cancelada e mostra quanto já foi concluído. `job.Run` cria a ação para `Do`. Seu trabalho recebe um `context.Context` que `job.Cancel` encerra e uma função que define `job.Progress`, de 0 a 1. `job.Running` é verdadeiro enquanto o trabalho está em execução. Vincule ambos.

O botão que cancela deve usar `OnClick`. Uma ação aguardaria na fila atrás do trabalho que deveria interromper. Um trabalho interrompido por cancelamento, ao retornar o erro do contexto, não é uma falha; portanto, nenhuma notificação temporária é exibida.

Este programa simula a exportação de um arquivo. Marque a caixa primeiro para ver a operação falhar.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- O trabalho é executado fora da thread da interface, portanto pode aguardar enquanto a janela continua responsiva.
- `job.Running` habilita **Cancelar** durante a execução, e `idle` desabilita **Exportar**.
- O trabalho aguarda com `select`, portanto detecta imediatamente um cancelamento, em vez de apenas após a próxima etapa.
- O erro retornado se transforma em uma notificação temporária. Um cancelamento, não.

Um trabalho é uma ação; portanto, as ações posteriores da janela aguardam enquanto ele é executado e, após dez segundos, uma notificação temporária "Ainda trabalhando" informa essa situação. É por isso que `idle` desabilita **Exportar**: um segundo pressionamento aguardaria na fila e exportaria novamente após a conclusão do primeiro. Fechar a janela não cancela o trabalho: chame `job.Cancel` quando a janela for fechada, caso ele deva ser interrompido.

Um trabalho que não deva atrasar outras ações pode ser colocado em uma goroutine própria, iniciada por `OnClick`. Informe os erros com `ReportError`, como acima.

Próximo: [Listas, formulários e dados](/experimental/fluidui/notes-app/)
