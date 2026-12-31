---
title: "Terminal"
description: "Um terminal exibe a saída de um programa de linha de comando, com cores, movimentação do cursor e histórico de rolagem, e envia as teclas pressionadas pelo usuário ao seu código. Ele não inicia um processo: você o conecta a um pseudoterminal próprio."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="Um botão Executar testes acima de um terminal com um prompt verde, o comando go test, uma linha de pacote aprovado, uma linha com FAIL em vermelho e um novo prompt" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="Um botão Executar testes acima de um terminal com um prompt verde, o comando go test, uma linha de pacote aprovado, uma linha com FAIL em vermelho e um novo prompt" width="408" height="399">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func terminalExample() fluidui.Element {
	var term *fluidui.Terminal
	run := func() {
		// A terminal takes the bytes a program prints, escape codes included.
		// Write only works once the terminal is on screen, so do it from an event.
		_ = term.Clear()
		_, _ = term.Write([]byte("\x1b[32m$\x1b[0m go test ./...\r\n" +
			"ok    app/config  0.012s\r\n" +
			"\x1b[31mFAIL\x1b[0m  app/server  0.140s\r\n" +
			"\x1b[32m$\x1b[0m "))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Run tests", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: run}).ID("run"),
		fluidui.NewTerminal(fluidui.TerminalOptions{
			Columns: 44,
			Rows:    5,
			// Connect OnInput to your own process or PTY.
			OnInput: func(keys string) { _, _ = term.Write([]byte(keys)) },
		}).Into(&term))
}
```

## API

### NewTerminal

```go
func NewTerminal(options TerminalOptions) Element
```

NewTerminal é um terminal com rolagem. Seu \*Terminal, acessado com Into, implementa io.Writer e aceita sequências de escape ANSI divididas entre operações de escrita. Options.ID é substituído por id.

### TerminalOptions

```go
type TerminalOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    int
	Rows       int
	Scrollback int
	FontSize   float64
	// PauseFollow keeps the current scroll position when new output arrives.
	// By default output follows the newest line.
	PauseFollow bool
	// OnInput receives typed characters and terminal key sequences when the
	// terminal is focused. Connect it to the input side of an application-owned
	// PTY or process session.
	OnInput func(string)
	// OnLocalEchoChanged tells the PTY owner whether typed characters should be
	// echoed locally. Apply the value to the PTY's echo setting so SRM mode 12
	// does not display each input character twice.
	OnLocalEchoChanged func(enabled bool)
	// OnResponse receives replies to terminal capability and cursor-position
	// queries from the connected application.
	OnResponse func(string)
	// OnResize is called when a terminal control sequence changes the cell
	// geometry, such as DEC private mode 3 (80/132-column mode). Applications
	// connected to a PTY should apply the reported size to the PTY.
	OnResize func(columns, rows int)
	// Answerback is sent to the host when it transmits ENQ (Ctrl-E). The
	// default is empty, matching terminals without a configured answerback.
	Answerback string
	// OnTitle receives window-title changes requested with OSC 0 or OSC 2.
	OnTitle func(string)
	// OnLink receives a URI when the user clicks text marked with OSC 8. The
	// application decides whether and how to open the URI.
	OnLink func(string)
	// Theme overrides the inherited UI palette. The value is copied.
	Theme *TerminalTheme
}
```

TerminalOptions configura um terminal nativo com rolagem. O componente renderiza a saída gravada por Terminal.Write; ele não inicia um processo nem gerencia um PTY. Chame Resize quando a geometria do PTY conectado mudar.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal adiciona um terminal com rolagem à UI retida. O componente retornado implementa io.Writer e pode receber fragmentos arbitrários, inclusive sequências de escape ANSI divididas entre chamadas sucessivas a Write.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal é um componente de terminal ANSI retido. Chame Write e SendInput a partir da goroutine da UI. Sua tela, a posição do cursor e o deslocamento de rolagem são preservados após redesenhos e mudanças no tema ativo.

#### Métodos

```go
func (t *Terminal) Clear() error
```

Clear esvazia o histórico de rolagem e move o cursor para a posição inicial sem alterar seu estilo SGR, reproduzindo a sequência comum de terminal CSI 2J + home.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection copia as células selecionadas do terminal para a área de transferência do sistema host. Retorna false quando não há uma seleção não vazia ou quando não há suporte à área de transferência.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize altera a geometria de células do terminal, preservando o texto visível. O número de colunas e linhas deve ser positivo e permanecer dentro do limite de memória do componente.

```go
func (t *Terminal) Root() *Widget
```

Root retorna o widget da área de rolagem do terminal para composição e consulta.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput grava bytes no manipulador de entrada da aplicação. É útil para encaminhar conteúdo colado, relatórios do mouse ou outras entradas que não sejam eventos de tecla.

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste encaminha o texto colado usando marcadores de colagem delimitada quando a aplicação conectada habilitou esse modo do terminal.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput controla se a saída recebida mantém a visualização no final.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme substitui a paleta personalizada. Passe nil para herdar o tema ativo da UI. O valor fornecido é copiado; portanto, alterações posteriores feitas pelo chamador não afetam o terminal.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write processa texto UTF-8 e sequências de controle ANSI. ISO-2022 ESC %@ e ESC % G alternam a codificação de entrada entre ISO-8859-1 e UTF-8. A renderização SGR aceita cores padrão e brilhantes, 256 cores e truecolor para primeiro plano e plano de fundo, além de negrito, esmaecido, itálico, sublinhado, inverso e tachado. Sequências de movimentação do cursor, apagamento de linha ou tela, inserção, exclusão e rolagem atualizam o buffer.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage insere uma imagem na posição atual da saída e reserva linhas do histórico de rolagem para ela, de modo que o texto subsequente continue abaixo da imagem.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal` com qualquer nome acima.
