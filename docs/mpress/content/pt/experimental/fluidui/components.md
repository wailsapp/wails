---
title: "Galeria de componentes"
description: "Crie um projeto com uma galeria interativa de componentes do FluidUI, incluindo botões, gráficos, um mapa e um visualizador de PDF, e copie o código Go de qualquer um deles."
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

Um modelo apresenta muitos dos componentes, todos funcionais. Crie um projeto a partir dele:

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## Explore a galeria

@carousel{label="A galeria de componentes"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="A galeria de componentes: uma barra lateral com seções e uma caixa de pesquisa acima dela, além de um painel com blocos de estatísticas, gráficos, um calendário e uma tabela de tarefas" expand}

**Painel.** A barra lateral lista cada seção. Digite em **Encontrar um componente** para restringir a lista e selecione uma seção para acessá-la.
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="Botões em quatro variantes, um botão de confirmação ao manter pressionado, grupos de avatares, uma comparação de imagens com divisor, campos de entrada, um campo de tags, seletores de data e hora, controles deslizantes e um seletor giratório" expand}

**Controles.** Botões, um botão que só confirma ao ser mantido pressionado, avatares, uma comparação de imagens, campos de entrada, tags, data e hora, controles deslizantes e um seletor giratório.
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="Um gráfico de barras da atividade semanal por região, um gráfico de rosca com um total e um mapa de árvore do armazenamento do espaço de trabalho" expand}

**Gráficos.** Barras, uma rosca e um mapa de árvore, com efeitos ao passar o ponteiro, seleção e legendas.
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="Uma grade de dados com 800 arquivos, colunas redimensionáveis e paginação, uma grade de pixels que forma um coração e um editor de rich text com sua barra de ferramentas" expand}

**Grade de dados e rich text.** Ordenação, redimensionamento, reordenação e paginação, uma grade de pixels e rich text editável.
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="Um grafo de relacionamentos, um criador de fluxos de trabalho com nós conectados e um minimapa, uma grade virtual de cartões e uma grade editável" expand}

**Grafos e grades.** Um grafo de relacionamentos, um criador de fluxos de trabalho, uma grade virtual com 1,200 cartões e uma grade com células editáveis.
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="Um inspetor com caixa de pesquisa, barra de caminho, estrutura de tópicos, lista de propriedades e modelo de caixa, acima de um espaço de trabalho encaixável" expand}

**Inspetores e encaixe.** Pesquisa, uma estrutura de tópicos, uma lista de propriedades e um modelo de caixa, seguidos de painéis que podem ser separados ao arrastá-los e depois reencaixados.
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="Um terminal com cores ANSI, botões de ícone e controles de alternância, um iniciador de caixas de diálogo, notificações em três tons, progresso e uma pilha de cartões" expand}

**Terminal e feedback.** Um terminal, ferramentas de ícones, caixas de diálogo, notificações, progresso e uma pilha de cartões.
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="Notificações, progresso, uma pilha de cartões, amostras de tipografia e uma conversa com mensagens, uma linha de atividade e um editor de mensagens" expand}

**Conversa.** Mensagens com avatares e atividade, além de um editor para escrever a próxima mensagem.
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="A seção do mapa: uma caixa de pesquisa de cidade acima dos blocos do OpenStreetMap de Sydney, com um marcador na cidade e botões de zoom" expand}

**Mapa.** Ele carrega blocos do OpenStreetMap conforme você o movimenta, e a caixa de pesquisa encontra uma cidade.
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="O visualizador de PDF exibindo o folheto This is Wales: miniaturas de páginas em orientação retrato à esquerda, numeradas abaixo, e a capa ao lado com zoom de 173%, sob os controles de página e zoom" expand}

**Visualizador de PDF.** Ele lê e renderiza um documento em Go, com miniaturas das páginas e controles de página e zoom.
@end

### Alterne entre os temas claro e escuro

O seletor no cabeçalho alterna entre os temas claro e escuro, e a janela acompanha a configuração do seu ambiente de trabalho. Depois que você usa o seletor, a escolha permanece até a próxima alteração da configuração do ambiente de trabalho.

## O que está incluído

- Controles: botões, um botão que só confirma ao ser mantido pressionado, controles de alternância, controles deslizantes, um seletor giratório, campos de entrada, tags, data e hora, cor, menus e menus de contexto.
- Dados: grades de dados com ordenação, redimensionamento, reordenação e paginação, incluindo uma com células editáveis; uma grade virtual de
  1,200 cartões; uma árvore; uma lista de propriedades; e uma estrutura de tópicos.
- Gráficos: barras, uma rosca e um mapa de árvore, uma curva de tons e um grafo de relacionamentos.
- Documentos: rich text editável, Markdown, um diff unificado, um terminal e um visualizador de PDF.
- Layout: painéis encaixáveis que podem ser separados ao arrastá-los e depois reencaixados, um layout em grade, pilhas de cartões e caixas de diálogo.
- Conversa: mensagens com avatares e atividade, além de um editor para escrever a próxima mensagem.
- Mídia: uma comparação de imagens com controle deslizante, avatares e ícones.

## Encontre o código

`main.go` abre a janela. Todo o conteúdo dela pertence ao pacote `gallery`, criado apenas com `github.com/wailsapp/wails/v3/pkg/fluidui` e nenhum outro recurso do Wails. Cada seção é um método de `Demo` que retorna sua parte da janela. Para ver como uma delas é criada, encontre seu método, como `func (d *Demo) maps()` em `gallery/maps.go`, e copie o que precisar para seu próprio projeto.

A galeria usa os próprios widgets do toolkit em toda a interface; portanto, qualquer widget exibido aqui pode ser usado por você. `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` e elementos semelhantes descrevem cada um deles.

A seguir: [Componentes](/experimental/fluidui/reference/components/), uma página para cada um, com sua imagem, um exemplo e sua API.
