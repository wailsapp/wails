---
title: "Manter o estado após uma recompilação"
description: "O que o wails3 dev transfere da compilação em execução para a que a substitui, o que ele deixa de fora e como iniciar sem manter nada."
slug: "experimental/fluidui/rebuild-state"
sourcePath: "experimental/fluidui/rebuild-state.md"
---

Quando você salva um arquivo Go, `wails3 dev` recompila a aplicação e inicia a nova compilação.
Antes de a antiga parar, ela transfere seu estado para a nova. A nova janela é aberta com
os valores que você inseriu, a aba em que estava, a posição da rolagem e a posição do cursor
de texto.

Isso acontece apenas com `wails3 dev` e com **Run** do Constructor, que o utiliza. Salvar um
arquivo de visualização não causa nenhuma recompilação, portanto nada é perdido nesse caso: consulte
[Arquivos de visualização](/experimental/constructor/views/). Uma aplicação compilada não mantém nada.

## Experimente

Inicie a aplicação inicial com `wails3 dev`, digite seu nome no campo e
pressione **Saudar**. Depois, altere `"Greet"` para `"Say hello"` em `main.go` e salve. A
aplicação reinicia com seu nome ainda no campo e a saudação ainda visível,
e o terminal exibe:

```text
[backend] Kept 2 values and 2 widget states across the rebuild
```

Os dois valores são o texto do campo e a saudação. Os dois estados dos widgets são o
cursor de texto no campo e o foco, que continua no botão.

## As propriedades são restauradas pelo nome

Uma propriedade é restaurada quando tem um nome. Ela pode receber um nome de duas maneiras.

- **Vinculá-la a um controle atribui um nome a ela** com base no ID do controle e no que o vínculo define.
  `fluidui.Input().ID("name").BindValue(name)` atribui à propriedade o nome `name.value`. Os
  controles da aplicação inicial não têm IDs, portanto recebem nomes de acordo com sua posição: a propriedade
  do campo é `@flex1/input1.value`, e a do cabeçalho é `@flex1/text1.text`. Um nome baseado na posição
  muda quando o controle é movido, por exemplo, quando outro campo é colocado acima dele. Portanto, atribua um
  ID ao controle se o valor dele precisar sobreviver a essa mudança. Uma propriedade vinculada a vários controles
  mantém o primeiro nome.
- **`Named` atribui um nome a uma propriedade que não está vinculada a nada**, como um contador mantido pelo seu código:

```go
count := fluidui.NewProperty(0).Named("count")
```

Uma propriedade sem nome recomeça com o valor fornecido por `main`.

Um `fluidui.Nav`, que mantém a página em que o usuário está e o histórico de navegação para trás e para frente,
é restaurado da mesma forma depois de ser vinculado a um controle.

### Alterar o código

O valor inicial de cada propriedade é o valor atribuído a ela pelo código, como `0` em
`fluidui.NewProperty(0)`. Uma propriedade só é restaurada se seu valor inicial for o mesmo nas
duas compilações.

| O que você altera | Após a recompilação |
| --- | --- |
| Nada relacionado à propriedade | Ela mantém o valor que tinha |
| Seu valor inicial, por exemplo, de `fluidui.NewProperty(0)` para `fluidui.NewProperty(5)` | Ela começa com 5, portanto sua alteração aparece |
| Um campo da struct que ela contém, adicionado ou removido | Em geral, ela começa com o novo valor inicial, pois ele também mudou |
| Seu tipo, por exemplo, de `int` para `string` | Ela começa com seu valor inicial, e o terminal exibe `count: its type changed from int to string, so it started fresh` |
| Você adiciona uma propriedade | Ela começa com seu valor inicial |

## O que você fez na janela é restaurado pelo ID

Cada widget tem um ID: aquele que você atribui com `.ID(...)` ou, caso contrário, um baseado em sua posição na
janela, como `@flex1/input2`. Em cada janela, o que você fez em um widget é
restaurado no widget com o mesmo ID:

- a posição de rolagem de uma área rolável
- qual widget estava com o foco
- o cursor de texto e a seleção em um campo de texto
- o valor de um controle que não está vinculado a nada, se seu valor inicial for o mesmo nas duas
  compilações

| Controle | Seu valor |
| --- | --- |
| Input, Textarea | O texto |
| Checkbox, Switch, Toggle | Marcado ou não |
| Slider | O número |
| Select | A opção escolhida |
| Grupo de botões de opção, paginação | A opção escolhida |
| Abas | A aba exibida |
| Seção recolhível, acordeão | Quais estão abertos |

### Como um controle é restaurado

Um controle restaurado é definido da mesma forma que uma pessoa o definiria, portanto seu código é notificado:
um manipulador de `OnChange` ou `OnOpenChange` é executado, e uma caixa de pesquisa aplica o filtro novamente. Já um controle
preenchido por um vínculo recebe o valor de sua propriedade, que é restaurada pelo
nome.

### Widgets tardios e nomes de janelas

Um widget adicionado pela janela depois que ela é aberta, como uma linha adicionada por uma lista à medida que seus dados
chegam, recupera seu estado quando a nova compilação o adiciona.

As janelas são diferenciadas primeiro pelo nome e depois pelo título. Duas janelas abertas com o mesmo nome são mantidas
na ordem em que foram abertas, como `Notes` e `Notes (2)`.

## O que nunca é mantido

- Uma propriedade sem nome. Atribua um nome a ela com `Named`.
- Um segredo: uma propriedade vinculada a um campo de senha ou marcada com `MarkSecret`. Um
  campo de senha também não mantém o cursor de texto nem a seleção.
- Um valor calculado, criado com `fluidui.Computed`. Ele é calculado novamente com base no que acompanha.
- Um valor que não volta igual depois de ser serializado como JSON, como um valor que contém
  um ponteiro ou uma função. O estado passa entre as compilações como JSON, na memória, e
  nunca é gravado em disco.
- Duas propriedades com o mesmo nome, como uma propriedade criada separadamente por cada uma de duas janelas e
  vinculada a um controle com o mesmo ID. Nenhuma delas é mantida, e o terminal exibe
  `count: two properties have this name, so neither was kept; give one its own with Named`.
- Qualquer coisa que não seja um valor: arquivos abertos, conexões de rede, goroutines.
- O estado de uma página da Web. O próprio recarregamento do servidor de desenvolvimento do frontend cuida disso.

O terminal informa o que não pôde ser mantido uma vez por sessão, não a cada salvamento.

## Quando um valor não é restaurado

Primeiro, verifique o terminal: tudo o que não pôde ser mantido é informado ali na primeira
vez. Depois, verifique:

1. **A propriedade tem um nome?** Vincule-a a um controle ou chame `Named`.
2. **O valor inicial mudou?** Nesse caso, o novo valor inicial deve ser exibido.
3. **O widget tem o mesmo ID nas duas compilações?** Um ID criado com base em um contador ou em um
   valor aleatório é novo a cada compilação.
4. **É um segredo?** Segredos nunca são restaurados.

### Quando a compilação antiga demora a responder

Quando a compilação que estava em execução não responde em até 1.5 segundos, a nova é iniciada
sem manter nada, e o terminal exibe
`the build that was running did not answer in time (paused in a debugger?), so this one started fresh`.
Isso acontece quando a aplicação está parada em um ponto de interrupção ou ocupada demais para responder.
O Constructor permite que uma aplicação parada em um ponto de interrupção continue a execução antes de recompilá-la, para que seu
estado seja mantido.

### Windows e dispositivos móveis

No Windows, a compilação em execução é interrompida antes que a nova seja iniciada; portanto, seu estado é capturado imediatamente antes da interrupção. Ele é restaurado da mesma forma.

Celulares e tablets não preservam nada: o aplicativo é executado no dispositivo, fora do alcance de `wails3 dev`.

## Iniciar sem preservar nada

| Para | Faça isto |
| --- | --- |
| Reiniciar uma vez sem preservar nada | Digite `n` e pressione Enter no terminal do `wails3 dev` |
| Não preservar nada durante uma sessão inteira | Execute `wails3 dev --fresh` |
| Reiniciar sem preservar nada no Constructor | Pressione **Reiniciar do zero**, ao lado de Parar |

## Ver e alterar valores durante a execução

Os mesmos nomes permitem ver e alterar as propriedades de um aplicativo em execução sem recompilá-lo. O painel **Estado** do Constructor as lista: consulte [O painel Estado](/experimental/constructor/visual-editor/#the-state-panel). Um agente de IA faz o mesmo por meio das ferramentas do aplicativo: consulte [Capturas de tela e agentes de IA](/experimental/fluidui/agents/).

A seguir: [Limitações conhecidas](/experimental/fluidui/what-to-expect/).
