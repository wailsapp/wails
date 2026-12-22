---
title: "Seus próprios componentes"
description: "Reutilize partes de uma interface FluidUI escrevendo funções Go que retornam um elemento."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

Um componente próprio é uma função Go que retorna um `fluidui.Element`. Não há nada para registrar nem gerar.

## Uma função que retorna um elemento

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

Os parâmetros são o que varia de um uso para outro. `caption` é um texto fixo. `value` é um `fluidui.Ref`, como também é um `fluidui.Property`, portanto o número o acompanha quando muda. `Grow(1).Basis(fluidui.Px(0))` atribui aos blocos de uma linha [larguras iguais](/experimental/fluidui/layout/#growing-and-shrinking).

A função retorna um elemento comum, portanto quem a chama pode continuar encadeando chamadas, como em `statTile("Visits", visits).Width(fluidui.Px(200))`. Quando houver muitos parâmetros, use uma struct.

Chame a função sempre que quiser uma instância. Um `Element` só pode aparecer uma vez em uma janela, portanto não o mantenha em uma variável para usá-lo duas vezes.

## Estado

O local onde você cria uma propriedade determina quem a compartilha.

- **Passada como argumento**, como `value` acima: ela pertence ao chamador, que pode lê-la e alterá-la. Use essa opção quando algo fora do componente precisar do valor.
- **Criada dentro** da função: cada chamada recebe a sua própria, e nenhum outro código consegue acessá-la. Use essa opção para um estado que diga respeito apenas ao próprio componente.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

A função de conteúdo da janela é executada uma vez, portanto `tally` não é chamada novamente quando a contagem muda, e a contagem não é redefinida.

## O programa completo

Um bloco usado três vezes e dois contadores:

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## IDs em um componente

Um componente não precisa ter IDs próprios, portanto você pode usá-lo quantas vezes quiser. Uma janela identifica cada widget por sua posição.

Atribua um ID a um widget somente quando algo precisar encontrá-lo: seu código, um agente de IA, um teste ou outro elemento por meio de `Trigger`, `CloseTarget` ou `For`. Um ID é único dentro de uma janela, portanto nunca escreva um ID fixo em uma função que você chama duas vezes. Receba-o como parâmetro:

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

Para identificar o componente inteiro, chame `ID` no valor retornado pela função.

## Controlando um widget posteriormente

Alguns widgets que armazenam dados, como uma tabela ou um toaster, têm um controlador. `Into` o armazena em uma variável, e você pode retornar algo que o utilize:

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

Coloque o elemento na árvore e chame a função a partir de um manipulador como `OnClick`, que é executado na thread da interface. `Into` causa um panic quando usado em um widget sem controlador.

## Desenhando algo por conta própria

A maioria dos componentes é criada com outros widgets. Quando você precisar de uma forma que nenhum deles desenha, `fluidui.NewCustom` recebe uma função que a desenha:

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b` é o espaço que o layout atribuiu ao elemento, portanto desenhe a partir de `b.X` e `b.Y`. Um elemento personalizado não tem tamanho próprio, portanto atribua um tamanho a ele. Obtenha as cores de `r.Theme` para que ele acompanhe os temas claro e escuro. `Renderer` é público, mas [ainda não é estável](/experimental/fluidui/what-to-expect/), portanto espere ter de alterar o código de desenho.

## Pontos de extensão avançados

Estes três são públicos e servem para os casos que as opções acima não abrangem. Os que desenham usam `Renderer`, que pode mudar.

**Um elemento personalizado.** `fluidui.NewCustomElement` recebe um tipo definido por você com os métodos `Measure`, `Layout` e `Paint`, para que possa solicitar seu próprio tamanho. Ele também pode implementar interfaces opcionais para receber entradas do ponteiro e do teclado, atualizar-se com o tempo e ser notificado quando for removido. Crie um valor desse tipo para cada elemento. Um elemento que recebe foco também deve se descrever para leitores de tela por meio de `CustomElementOptions`. Consulte `go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`.

**Uma superfície incorporada.** `fluidui.NewEmbeddedSurface` hospeda outro renderizador dentro de um layout FluidUI. Você fornece callbacks para desenhar e receber entradas do ponteiro, da roda do mouse, do teclado e de texto, enquanto a FluidUI gerencia a posição, o recorte e o foco. Os callbacks são executados na thread da interface.

**Uma web view do sistema.** `fluidui.NewSystemWebView` posiciona o navegador do sistema operacional no layout, exibindo um `URL` ou algum `HTML`, mas não ambos. O JavaScript permanece desativado, a menos que você o habilite, e a página não tem acesso a nenhum dos seus serviços ou arquivos. Ela é desenhada separadamente dos outros widgets, portanto efeitos de vidro e de filtro não se aplicam a ela, e fica oculta enquanto estiver girada, translúcida ou com um filtro aplicado. Ela ainda não é exibida em celulares.

Próximo: [Janelas](/experimental/fluidui/windows/).
