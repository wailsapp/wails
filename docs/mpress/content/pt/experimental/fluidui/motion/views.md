---
title: "Movimento em views"
description: "Adicione entrada, saída, passagem do ponteiro, predefinições, efeitos e estados de transformação às views JSON do FluidUI"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

Um arquivo de view pode fazer, sem Go, quase tudo o que este guia descreve. Qualquer nó pode ter uma chave `motion`, que se transforma nos mesmos `MotionSpec`, transição de componente e estados de transformação disponíveis em Go, nos mesmos widgets. Assim como o restante do arquivo, ela é recarregada enquanto o aplicativo está em execução.

## Entrada e saída

`enter` define como um nó entra em exibição, e `exit`, como ele sai. Cada um nomeia qualquer uma das animações 97 em `preset`, com seus próprios `duration` e `delay` em segundos:

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`exit` é reproduzida quando um binding `visible` oculta o nó; ao exibi-lo, a animação de entrada é reproduzida novamente.

Se um tempo for omitido, `transition` o fornecerá; caso contrário, será usado o tempo da própria predefinição, se ela também não especificar nada. Uma saída só aguarda se `exit.delay` assim determinar.

Em vez de uma predefinição, `enter` pode definir de onde o nó parte, e `exit`, onde ele termina. A animação ocorre entre esse valor e a forma como o nó está disposto no layout:

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`, `tap` e `focus` são aplicados enquanto seus valores forem verdadeiros.

Estas propriedades podem ser animadas: `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`, `rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale` e `sepia`.

Um arquivo também pode especificar `"preset": "fadeInUp"` e `"exitPreset": "fadeOutDown"` ao lado de `enter` e `exit`. Essa é a forma antiga de escrever a mesma coisa. Ela ainda funciona, e o Constructor a move na próxima edição.

## Transição

`transition` recebe `duration` e `delay` em segundos, `ease` e `repeat`, em que -1 continua indefinidamente. Ela define a duração do que `enter` e `exit` omitirem, além da passagem do ponteiro, do pressionamento, dos efeitos e dos estados. Para uma mola, use somente `spring`: `default`, `gentle`, `wobbly`, `stiff`, `slow`, `snappy` ou `molasses`.

`ease` é um dos seguintes: `linear`, `easeIn`, `easeOut`, `easeInOut`, `sineOut`, `sineInOut`, `cubicOut`, `cubicInOut`, `expoOut`, `circOut`, `backOut`, `elasticOut` ou `bounceOut`. Um efeito ou estado se move com `linear`, `easeOut` ou `easeInOut`, ou com uma mola.

## Efeitos

`effect` é uma [transição de componente](/experimental/fluidui/motion/transitions/), reproduzida quando um binding `visible` muda, enquanto o nó mantém sua posição no layout. Ela pode ser `fade`, `slide`, `scale`, `blur`, `wipe`, `iris`, `dissolve`, `pixelate`, `ripple` ou `none`:

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

Um shader personalizado só está disponível em Go, em `fluidui.TransitionShader`. Ele é um programa, e `wails3 edit check` não tem uma GPU para compilá-lo; além disso, qualquer recurso capaz de gravar um arquivo pode escrever um arquivo de view.

## Estados

`states` nomeia as aparências de um nó, e `state` define em qual delas ele começa. Um binding `state` seleciona uma, e a mudança é uma [transformação](/experimental/fluidui/motion/morphing/). O `style` de um estado contém o que difere do próprio nó, usando as mesmas propriedades de estilo do restante do arquivo; `parts` faz o mesmo para os nós dentro dele:

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="Uma view se transformando entre dois estados" expand}

Adicione `Look fluidui.Property[string]` ao tipo Go que implementa a view; defini-lo como `large` executa a transformação. Um valor vazio representa o estado inicial. Dentro de um arquivo de componente, um estado só pode redefinir o estilo da própria raiz do componente, pois os nós internos são renomeados sempre que ele é usado.

## Páginas e cenas

Um nó `pages` exibe um de seus filhos por vez, como as telas de um aplicativo. Seu binding `value` nomeia a página a ser exibida pelo ID ou nome. Assim, um grupo de alternância ou os itens de nível superior de um menu de navegação vinculados à mesma propriedade alternam entre as páginas. `motion.scene` é uma [transição de cena](/experimental/fluidui/motion/scenes/): ela define o que as páginas fazem e como nós correspondentes em duas páginas voam de uma para a outra:

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

Os pares são sugeridos com base no arquivo, nunca no que os nós especificam: primeiro, dois nós com o mesmo `motion.sceneKey`; depois, duas instâncias do mesmo componente do projeto; por fim, dois componentes iguais do catálogo, na mesma posição entre os componentes do mesmo tipo em cada página. Neste caso, os títulos formam um par por serem o primeiro de cada página, assim como os cartões. Títulos, cartões, imagens, avatares, estatísticas, gráficos, tabelas, listas, barras de progresso, selos e ícones formam pares conforme a posição; elementos de layout e texto corrido não. Um nó dentro de um par acompanha esse par.

O arquivo mantém apenas o que altera a sugestão. Um vínculo com `"off": true` exclui um par; um vínculo entre dois nós que não formariam um par o adiciona. Um vínculo também pode especificar `fit` (`stretch`, `width` ou `position`), `fade` (`through` ou `across` para atravessar toda a cena; por padrão, o texto atravessa), `delay` e `transition`. Uma parte dá ao nó uma entrada própria: `effect`, `delay` e `transition`, com `distance`, `angle`, `scale` e `blur` como em um efeito. `effect` na cena é um dos seguintes: `fade`, `slide`, `scale`, `blur` ou `none`; `noMorph` omite as sugestões.

No Constructor, selecione o nó de páginas e abra **Movimento** para visualizar e alterar todas essas configurações e reproduzi-las na tela de desenho.

## Verificação

`wails3 edit check` valida o movimento como faz com o restante do arquivo e informa o que está errado e o que talvez você quisesse especificar:

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` mostra o que `motion` aceita, em `motion`: suas chaves, propriedades e predefinições, além das entradas e saídas comuns, curvas de aceleração, molas e efeitos. A ferramenta `wails_view_catalog` em `wails3 mcp` fornece as mesmas informações aos agentes, e `wails_view_check` faz a validação.

A tela do Constructor mostra um nó em repouso, para que o movimento não atrapalhe a edição, e mantém a chave `motion` ao salvar. O Inspector inclui uma guia Motion, com Enter e Exit, e a opção Play mostra ambos na tela sem alterar o arquivo. `wails3 shot` e `wails_view_shot` mostram onde o movimento termina. A redução de movimento funciona da mesma forma que [em Go](/experimental/fluidui/motion/#reduced-motion).

`wails3 edit eject` grava o movimento como Go, na forma de `WithMotion` e `WithAnimationPreset`, e um nó de páginas como `fluidui.Pages`, com os pares da cena escritos explicitamente. Os estados de transformação precisam de código Go que especifique o que muda; portanto, ele deixa um `TODO` que os nomeia.

As views podem animar filtros como `blur` e `brightness` e têm um efeito `wipe`, descrito acima. Alguns recursos estão disponíveis apenas em Go: movimento de texto, `WithWipe`, variantes, arrastar, linhas do tempo, partículas, vidro e shaders. Um nó `go-element` pode inserir qualquer um deles em uma view: consulte o guia de views no `AGENTS.md` do seu projeto.

A seguir: [Capturas de tela e agentes de IA](/experimental/fluidui/agents/).
