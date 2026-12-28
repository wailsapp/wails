---
title: "Como o FluidUI funciona"
description: "O modelo mental: elementos, a função de conteúdo, estado e bindings, IDs, threads e o que é preservado em uma recompilação."
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

Esta página explica os conceitos por trás de uma aplicação FluidUI. Ela não é um conjunto de etapas. Leia-a depois do [Início rápido](/experimental/fluidui/first-app/), quando quiser entender por que o código tem essa estrutura.

## Uma janela é uma árvore de elementos

Você descreve uma janela como uma árvore. Cada nó é um `fluidui.Element`, criado por meio da chamada de uma função:

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

Um método de um elemento, como `Padding` ou `Variant`, configura alguma característica dele e o retorna, permitindo encadear chamadas. O layout usa flexbox: consulte [Layout](/experimental/fluidui/layout/).

Um componente próprio é uma função que retorna um elemento. Consulte [Seus próprios componentes](/experimental/fluidui/components-in-go/).

## Duas maneiras de criar um elemento

Muitos widgets têm um nome curto e um nome `New`.

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- O **nome curto** recebe o que o widget exibe; você adiciona o restante com métodos encadeados. Os guias usam esse estilo.
- O nome **`New`** recebe uma struct de propriedades ou opções. As [páginas de componentes](/experimental/fluidui/reference/components/) usam esse estilo, e alguns widgets maiores, como `NewDataTable`, estão disponíveis apenas nessa forma.

Ambas as formas retornam um `Element`, aceitam os mesmos métodos e podem ser combinadas em uma única árvore.

## A função de conteúdo é executada uma vez

`window.Content` recebe uma função que retorna a árvore. O FluidUI a chama **uma vez para cada janela**, quando a janela é aberta. Ela não é uma função de renderização: alterar um valor não faz com que seja chamada novamente, e nada compara uma árvore antiga com uma nova.

O que a função retorna se transforma em widgets reais, que permanecem. Cada um mantém o próprio estado, como o texto de um campo ou a posição de rolagem de uma lista. Para mudar o que a janela exibe, altere um valor ao qual um widget esteja vinculado. Os métodos de um elemento servem para construí-lo; portanto, chame-os antes que a janela receba o elemento.

Uma lista é um dos lugares em que seu código volta a ser executado. `fluidui.List` chama sua função de linha para cada linha que entra em exibição ou é alterada. Consulte [Listas, formulários e dados](/experimental/fluidui/notes-app/).

## O estado fica nas propriedades

Um `fluidui.Property` armazena um valor. Um **binding** conecta uma propriedade a um aspecto de um widget: quando a propriedade muda, esse widget é atualizado no lugar.

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

Crie as propriedades fora da função de conteúdo ou dentro dela, caso apenas aquela janela as utilize. Uma propriedade vinculada a duas janelas representa um único valor; portanto, ambas acompanham suas alterações.

`Set` não faz nada quando o novo valor é igual ao anterior. Portanto, não altere aquilo para o qual um ponteiro ou mapa aponta e depois chame `Set` novamente: nenhuma alteração será notificada. Crie uma cópia modificada e passe-a a `Set`. Um slice obtido de `Get` é uma cópia do slice; assim, você pode acrescentar itens a ele e passar o resultado a `Set`.

[Estado e binding](/experimental/fluidui/state/) aborda os outros bindings e os valores calculados a partir de outros valores.

## IDs

A maioria dos elementos não precisa de ID. O FluidUI identifica cada widget pela posição que ocupa na árvore. Atribua um ID a um elemento com `.ID(...)` quando algo precisar encontrá-lo novamente: seu código, outro elemento (como um botão que abre uma caixa de diálogo), um teste ou um agente de IA.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

Os IDs são exclusivos dentro de uma janela.

## Ações e threads

Uma janela tem uma **thread da interface**, que desenha a interface e processa as entradas. Há duas maneiras de responder a um widget, e elas são executadas em lugares diferentes.

| O que você escreve | Onde é executado | Para que usar |
| --- | --- | --- |
| `OnClick`, `OnChange` | Na thread da interface | Trabalho rápido, como definir uma propriedade ou mover o foco |
| `Do`, `DoWith` | Fora da thread da interface, uma ação por vez para cada janela, na ordem | Qualquer operação que possa ser lenta ou falhar: arquivos, rede ou banco de dados |

Um `OnClick` lento congela a janela. Uma ação lenta não a congela, embora as ações posteriores tenham de esperar. Um erro retornado por uma ação é exibido ao usuário.

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith` fornece à sua função o valor que existia quando o botão foi pressionado. Aqui, `save` é um `func(string) error`.

É seguro definir uma propriedade a partir de qualquer goroutine; portanto, uma ação ou uma goroutine criada por você pode simplesmente chamar `Set`. As chamadas na própria janela, como `Focus`, devem ocorrer na thread da interface. De qualquer outro lugar, encaminhe-as para `Post`, como mostra a próxima seção. Consulte [Eventos e ações](/experimental/fluidui/events/).

## Element, Widget e UI

Três nomes aparecem na API. Na maioria das vezes, você só precisa do primeiro.

- Um **`Element`** descreve o que deve ser criado. Você constrói a árvore com esses objetos.
- Um **`Widget`** é o controle ativo por trás de um elemento. Ele é público, mas não é estável; portanto, prefira bindings.
- Uma **`UI`** é o conjunto de widgets ativos de uma janela. Use-a para atuar sobre um widget por meio do ID ou para encaminhar trabalho à thread da interface.

`window.WithView` fornece a `UI` de uma janela quando ela é aberta:

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

Mais tarde, a partir de uma ação:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## Quando você recompila

Com `wails3 dev`, salvar um arquivo Go compila um novo programa e o reinicia. A função de conteúdo volta a ser executada no novo programa. Antes de o programa antigo parar, ele transfere seu estado: propriedades nomeadas e o que foi digitado, selecionado e rolado. Vincular uma propriedade atribui um nome a ela. Consulte [Preservar o estado entre recompilações](/experimental/fluidui/rebuild-state/) para saber o que é restaurado e o que não é.

## Se você vem do React, Flutter ou SwiftUI

O código parece familiar — uma árvore construída por funções —, mas se comporta de maneira diferente.

| O que você talvez espere | No FluidUI |
| --- | --- |
| Uma função de renderização, `build` ou `body`, que volta a ser executada quando o estado muda | A função de conteúdo é executada uma vez para cada janela |
| O framework compara as árvores e atualiza o que é diferente | Um binding atualiza seu widget diretamente |
| Estado declarado dentro de um componente | Um `Property` é um valor Go comum: mantenha-o onde preferir e passe-o ao componente |
| Valores derivados recalculados durante uma renderização | `fluidui.Computed` acompanha os valores dos quais faz a leitura |
| Exibir algo com um `if` na árvore | Construa o elemento e mostre-o ou oculte-o com `BindVisible` |

Um `if` ou um loop na função de conteúdo ainda funciona. Ele determina o estado inicial da janela e não volta a ser executado.

Próximo: [Layout](/experimental/fluidui/layout/).
