---
title: "Início rápido"
description: "Crie o aplicativo fluid-starter, uma parte de cada vez: um aplicativo Wails, uma janela FluidUI, um layout, estado e uma ação."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Se você já escreveu um aplicativo Wails, conhece quase tudo isso. A FluidUI muda o que fica dentro da janela, não o aplicativo ao redor dela. Esta página cria o aplicativo `fluid-starter` uma parte de cada vez e explica o que cada linha faz.

`wails3 init -n hello -t fluid-starter` fornece o `main.go` concluído. Para acompanhar, esvazie `main` e adicione cada parte conforme avançar na leitura.

## O aplicativo

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` e `app.Run` são iguais aos de qualquer aplicativo Wails. Menus, caixas de diálogo, serviços e eventos funcionam como sempre.
- `Assets` não está definido. Uma janela FluidUI desenha os próprios widgets, portanto não há um frontend web para servir.
- A linha `Mac` solicita que o macOS encerre o aplicativo quando a última janela for fechada. O Windows e o Linux já fazem isso de qualquer maneira.

## Uma janela

Antes de `app.Run`, solicite uma janela:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` substitui `NewWithOptions`. Suas opções são as mesmas que você conhece de `WebviewWindowOptions`, exceto aquelas que só fazem sentido para uma página web.
- `Content` substitui `URL`. É uma função que retorna o que a janela exibe. `window.Content` a executa uma vez para cada janela, antes do primeiro quadro.
- `fluidui.Text` é um elemento: um único widget, neste caso uma linha de texto.

Execute `wails3 dev`, e a janela será aberta exibindo a pergunta.

## Um layout

Substitua `Text` por uma coluna com três widgets:

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- Cada construtor recebe o que o widget exibe e retorna um `Element`.
- Os métodos de um elemento definem sua aparência e seu comportamento e retornam o próprio elemento, permitindo encadeá-los. `FontSize` e `Weight` estilizam o texto, `Placeholder` é a dica do campo vazio, e `Fluid` faz o campo ocupar toda a largura da coluna.
- O layout usa flexbox. `FlexColumn` empilha seus filhos, `Padding` os mantém afastados das bordas, e `Gap` adiciona espaço entre eles.

Salve, e `wails3 dev` recompilará o aplicativo com o campo e o botão.

## Estado

O campo ainda não faz nada. No início de `main`, crie duas propriedades:

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

Em seguida, vincule o título e o campo a elas:

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- Uma `fluidui.Property` armazena um valor, e tudo que estiver vinculado a ela acompanha esse valor. É seguro usá-la em qualquer goroutine. Seu estado permanece no Go: não há bindings gerados nem JavaScript para manter sincronizado.
- `BindText` é unidirecional: quando `greeting` muda, o título também muda. O texto próprio do título agora está vazio, pois a propriedade fornece esse texto.
- `BindValue` é bidirecional: digitar altera `name`, e definir `name` altera o campo.

## Uma ação

Dê uma função ao botão:

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do` executa sua função quando o botão é pressionado. Ela é executada fora da thread da interface, uma ação por vez e na ordem em que ocorreram, portanto pode ser lenta sem travar a janela.
- Definir uma propriedade atualiza tudo que estiver vinculado a ela, seja a partir de uma ação ou de qualquer outro lugar.
- Um erro retornado por você é exibido ao usuário.

Digite um nome e pressione **Saudar**.

## O arquivo completo

Este é o `main.go` como `wails3 init` o cria. A função que cria o conteúdo tem um nome, `hello`, e é passada para `window.Content`:

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="O aplicativo inicial após digitar Ada Lovelace e pressionar Saudar: o título exibe Olá, Ada Lovelace" expand}

## Altere e recompile

Digite seu nome, altere `"Greet"` para `"Say hello"` e salve. `wails3 dev` recompila e reinicia o aplicativo, e seu nome continua no campo: a compilação que estava em execução transfere seu estado para a que a substitui. Se o código não compilar, o erro aparecerá no terminal, e o aplicativo permanecerá aberto até você corrigi-lo.

Seu nome reapareceu porque o vínculo do campo atribuiu um nome à sua propriedade, e uma propriedade nomeada é preservada. Para nomear uma propriedade que não está vinculada a nada, use `Named`, como em `fluidui.NewProperty(0).Named("count")`, e ela também reaparecerá. Altere no código o valor inicial de uma propriedade, como `""` em `fluidui.NewProperty("")`, e o novo valor será exibido no lugar do anterior. Para iniciar sem preservar nada, digite `n` e pressione Enter no terminal de `wails3 dev`. [Preservar o estado entre recompilações](/experimental/fluidui/rebuild-state/) contém o restante.

## Atribua um ID a um elemento

Nada neste aplicativo tem um ID, nem precisa de um. Uma janela identifica cada widget por sua posição, como `@flex1/input1` para o primeiro campo da primeira coluna. Atribua um ID a um elemento com `ID` quando algo precisar encontrá-lo novamente:

- seu código, por meio de `Focus`, `Lookup`, `ScrollTo` e dos outros métodos de `UI`;
- outro elemento: `Trigger`, `CloseTarget` e `For` identificam o que abrem, fecham ou rotulam;
- um agente de IA ou um teste, que interage com widgets pelo ID;
- uma recompilação, quando você move o elemento. A posição de um campo muda se você adicionar outro campo acima dele, e seu texto só reaparece se ele tiver um ID.

Declare IDs como constantes para que um erro de digitação cause uma falha de compilação, em vez de não encontrar nada:

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

Um ID é exclusivo em sua janela e não pode estar vazio nem começar com `@`.

## Descubra o que mais está disponível

Pergunte ao Go:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

A seguir: [Tutorial: um aplicativo de anotações](/tutorials/05-notes-fluidui/) ou, se preferir conhecer os conceitos primeiro, [Como o FluidUI funciona](/experimental/fluidui/how-it-works/).
