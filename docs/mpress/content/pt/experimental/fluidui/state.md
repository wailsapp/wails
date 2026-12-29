---
title: "Estado e vinculação"
description: "Propriedades, valores derivados e vinculações: como uma janela do FluidUI se mantém atualizada."
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

A função fornecida a `window.Content` é executada uma vez para cada janela, antes do primeiro quadro. O FluidUI não a executa novamente quando algo muda. Em vez disso, você vincula um widget a um valor e, quando o valor muda, a vinculação altera o widget no próprio lugar.

Portanto, um valor lido durante a construção da árvore permanece como estava. `fluidui.Text(name.Get())` mostra o nome como ele estava quando a janela foi aberta. `fluidui.Text("").BindText(name)` acompanha as alterações.

## Propriedade

Uma `fluidui.Property` contém um valor de qualquer tipo:

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set` armazena o valor e notifica quem o estiver observando. Definir um valor igual ao atual não faz nada.
- É seguro usá-la em qualquer goroutine. Uma vinculação leva a alteração até a thread da interface para você.
- Um slice é copiado por `NewProperty`, `Set` e `Get`. Alterar seu slice posteriormente não altera a propriedade.
- A cópia é superficial. Um mapa, um ponteiro e tudo para o qual os itens de um slice apontam são compartilhados com a propriedade.

`Get` seguido de `Set` são duas etapas. Se duas goroutines adicionarem um a um contador dessa maneira, uma das adições poderá ser perdida. `Update` realiza a leitura e a gravação em uma única etapa, com segurança em qualquer goroutine:

```go
count.Update(func(n int) int { return n + 1 })
```

A função é executada enquanto a propriedade está bloqueada; portanto, mantenha-a rápida e não use a mesma propriedade dentro dela.

### Observar uma propriedade

`Watch` chama sua função após cada alteração. Ele retorna uma função que interrompe a observação:

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- Ela não é chamada para o valor que a propriedade tem quando você começa a observá-la.
- Ela é executada na goroutine que chamou `Set`. Quando um controle gravou o valor, essa é a thread da interface. Mantenha a execução rápida e não manipule widgets a partir dela.
- Se várias goroutines definirem a propriedade, as chamadas poderão chegar fora de ordem. Chame `Get` quando precisar do valor mais recente.

Para exibir um valor na tela, você não precisa de `Watch`. Vincule-o.

## Ref

`fluidui.Ref[T]` é qualquer coisa que possa ser vinculada:

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

Uma `*fluidui.Property` é a opção usual. O que `Computed`, `Mapped`, `FieldOf` e `Lens` retornam também é uma `Ref`, assim como uma `fluidui.Nav`. Você pode criar sua própria implementação, como um valor mantido em um banco de dados. Seu `Set` não deve notificar os observadores sobre um valor igual.

## Valores derivados

`fluidui.Computed` calcula um valor a partir de outro. `Computed2` faz o mesmo a partir de dois:

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- O resultado é uma `Ref` que você pode ler, mas não gravar. Seu `Set` não faz nada.
- Enquanto algo estiver vinculado a ele ou o estiver observando, o valor será recalculado sempre que uma fonte mudar e só será propagado se for diferente. Quando nada o estiver observando, o valor será calculado quando você chamar `Get`.
- A função é executada na goroutine que definir a fonte ou solicitar o valor. Ela deve apenas realizar o cálculo. Não defina uma propriedade nem manipule um widget dentro dela.

## Exibir um valor como outro tipo

`fluidui.Mapped` apresenta uma `Ref` como outro tipo, nos dois sentidos, sem manter uma cópia. É assim que seu próprio tipo chega a um controle:

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

Vincule `choice` a uma `Select`; ao escolher uma opção, `mode` será definida. Passe `nil` como último argumento para obter um valor somente leitura.

Para editar um campo de uma struct, use `fluidui.FieldOf`. `fluidui.Lens` faz o mesmo quando não é possível obter o endereço do campo: você fornece uma função que lê a parte e outra que retorna o valor inteiro com essa parte alterada.

## Vincular a elementos

Cada um destes é um método de um elemento. Ele recebe uma `Ref` do tipo indicado.

| Método | Valor | Elementos | Direção |
| --- | --- | --- | --- |
| `BindText` | `string` | texto e tipografia, rótulo, emblema, botão, botão de alternância, tecla do teclado, alerta, botão suspenso, área de texto, visualização de texto, visualização de Markdown | exibe |
| `BindValue` | `string` | campo de entrada, área de texto, campo de prompt, seleção, grupo de opções, grupo de botões de alternância, abas, caixa de combinação, comando, entrada OTP, paginação, trilha de navegação, visualização em árvore, barra lateral, seletor de data, calendário, seletor de hora, sanfona | nos dois sentidos |
| `BindValue` | `string` | menu suspenso, menu de contexto | grava cada seleção |
| `BindChecked` | `bool` | caixa de seleção, interruptor, botão de alternância | nos dois sentidos |
| `BindNumber` | `float64` | controle deslizante, carrossel | nos dois sentidos |
| `BindNumber` | `float64` de 0 a 1 | barra de progresso | exibe |
| `BindItems` | `[]string` | seleção, menu suspenso, menu de contexto, caixa de combinação, comando | exibe |
| `BindItems` | `[]string` | entrada de tags | nos dois sentidos |
| `BindOptions` | `[]fluidui.SelectOption` | seleção, menu suspenso, menu de contexto | exibe |
| `BindEnabled` | `bool` | qualquer elemento | exibe |
| `BindVisible` | `bool` | qualquer elemento; uma caixa de diálogo ou outra sobreposição abre e fecha | exibe |
| `BindOpen` | `bool` | caixa de diálogo, caixa de diálogo de alerta, painel, gaveta, popover, cartão ao passar o cursor, elemento recolhível, sanfona | nos dois sentidos |
| `BindTitle` | `string` | caixa de diálogo, caixa de diálogo de alerta, painel, popover, cartão exibido ao passar o cursor (um drawer obtém seu título de `DrawerOptions`) | exibe |
| `BindDescription` | `string` | caixa de diálogo, caixa de diálogo de alerta, painel, popover, cartão exibido ao passar o cursor | exibe |
| `BindError` | `string` | campo de entrada, área de texto, seletor de data ou seletor de hora que esteja em um formulário; um valor vazio o limpa | exibe |
| `BindImage` | `string`, uma fonte de imagem | imagem, avatar | exibe |
| `BindMorphState` | `string` | um elemento com estados de transformação | exibe |
| `BindMotionVariant` | `string` | um elemento com `WithMotion`; chame-o após `WithMotion` | exibe |

- Uma data é `YYYY-MM-DD` e uma hora é `HH:MM:SS`. Várias datas, opções de alternância ou seções de sanfona formam uma única string, separada por vírgulas.
- Um campo de texto com foco mantém o que o usuário está digitando. Ele recebe um novo valor ao perder o foco ou na próxima edição.
- Vincular algo que um elemento não pode exibir é um erro, e a janela não é aberta.
- Um seletor de cores não é um elemento. Ele tem seu próprio método `BindValue`.

## Vincular após a abertura da janela

`fluidui.Bind` conecta um widget que já está em uma janela. Ele precisa do `*fluidui.UI` da janela, do ID do widget, de uma `Ref` e de uma `Target` que indique o que alterar. Chame-o na thread da interface:

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

Ela retorna uma função que desfaz a vinculação e um erro quando o ID é desconhecido ou o widget não consegue exibir o destino. [Eventos e ações](/experimental/fluidui/events/#reach-the-window-from-your-code) mostra como obter `ui`.

## Formulários

Para editar uma struct, vincule cada controle a um `fluidui.FieldOf` de uma propriedade e coloque-os em um `fluidui.FormOf`, que valida e envia o valor inteiro. Consulte [Listas, formulários e dados](/experimental/fluidui/notes-app/).

## Nomes e segredos

`Named` preserva o valor de uma propriedade durante uma reconstrução em `wails3 dev`, e `MarkSecret` impede que ele apareça nas gravações de desenvolvimento. Consulte [Preservar o estado durante uma reconstrução](/experimental/fluidui/rebuild-state/).

## Um programa completo

Pressione o botão para contar. Desmarque a caixa para ocultar a contagem.

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count` e `show` são o estado. `label` é derivado de `count`, portanto nada precisa manter os dois sincronizados.
- O botão altera apenas `count`. O texto acompanha a alteração.
- A caixa de seleção grava em `show` quando é pressionada, e `BindVisible` oculta ou exibe o texto.
- `NewLabel` com `For` faz com que as palavras façam parte da caixa de seleção: pressioná-las marca a caixa.

## Erros comuns

- **Ler um valor durante a construção da árvore.** `.Disabled(busy.Get())` é decidido uma única vez. Use `BindEnabled` com um `Ref`.
- **Alterar o que `Get` retornou e parar por aí.** A propriedade não foi notificada. Chame `Set`.
- **Alterar no próprio local um mapa ou uma struct referenciada por ponteiro e, em seguida, chamar `Set` com esse valor.** A propriedade já contém esse mapa ou ponteiro, portanto os dois são iguais e ninguém é notificado. O mesmo vale para um slice de ponteiros. Em vez disso, crie um novo valor:

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **Executar uma operação lenta em `Watch` ou em uma função `Computed`.** Elas são executadas na goroutine que chamou `Set`, que pode ser a thread da interface do usuário, fazendo a janela congelar.

Próximo: [Eventos e ações](/experimental/fluidui/events/)
