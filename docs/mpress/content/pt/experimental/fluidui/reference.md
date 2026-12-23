---
title: "Referência de comandos"
description: "Todos os comandos wails3 para projetos FluidUI e como atualizar."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Comandos

| Comando | O que faz |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Cria um projeto em Go, como em [Criar uma aplicação](/experimental/fluidui/#create-an-application). Adicione `--look australis` para usar o outro visual ou `--no-git` para não incluir o repositório |
| `wails3 init -n <name> -t fluid-sidebar` | Cria um projeto a partir de um layout: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` ou `fluid-launcher`, como em [Começar com um layout](#comear-com-um-layout) |
| `wails3 init -n <name> -t fluid-motion` | Cria o tour de movimento, um `main.go` que contém todos os tipos de animação |
| `wails3 init -n <name> -t fluid-components` | Crie a galeria de componentes: [uma galeria de componentes](/experimental/fluidui/components/) em Go, executada ao vivo, da qual você pode copiar |
| `wails3 init -n <name> -t demo-notes` | Cria um exemplo: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` ou `demo-settings`. Cada um inclui dados de exemplo e um README que indica o que observar |
| `wails3 init -l --json` | Lista os modelos em JSON |
| `wails3 docs` | Abre a documentação do Wails em um navegador, no guia da primeira aplicação |
| `wails3 dev` | Executa com recarregamento automático, como o comando Run. Uma execução por projeto. Uma recompilação mantém o estado da aplicação; `--fresh` não mantém nada, e `n` seguido de Enter reinicia uma vez sem preservar nada: consulte [Manter o estado após uma recompilação](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Compila a aplicação |
| `wails3 package` | Cria um `.app`, um instalador ou pacotes Linux |
| `wails3 shot` | Renderiza a primeira janela em `shot.png` sem exibir nenhuma janela: uma janela real fora da tela captura a imagem na escala do monitor, no dispositivo gráfico disponível. `--out`, `--dark`, `--width` e `--height` são opcionais, e `--view <file>` renderiza uma visualização sem executar o projeto |
| `wails3 mcp` | Executa o servidor MCP do projeto: ferramentas 34, incluindo as ferramentas de visualização e as ferramentas `wails_data_*`, que fazem o mesmo que `wails3 edit data` |

Os comandos para visualizações e para o Constructor estão em [Comandos do Constructor](/experimental/constructor/commands/).

## Começar com um layout

Esses modelos também são um `main.go`, cada um com uma estrutura comum de aplicação já organizada e pronta para ser preenchida. Use um deles no lugar de `fluid-starter`, como em `wails3 init -n hello -t fluid-sidebar`:

| Modelo | O que é |
| --- | --- |
| `fluid-sidebar` | Uma janela padrão: uma barra lateral com páginas sobre o plano de fundo fosco do sistema, ao lado de uma área de conteúdo sólida |
| `fluid-tray` | Uma aplicação na bandeja do sistema ou na barra de menus do macOS, cujo ícone abre um pequeno painel |
| `fluid-navbar` | Uma barra de navegação na parte superior, acima de uma barra lateral com páginas e da página escolhida |
| `fluid-list-detail` | Uma lista ao lado dos detalhes do item selecionado, com um divisor que você pode arrastar |
| `fluid-wizard` | Um assistente de configuração: etapas, uma barra de progresso, Voltar e Avançar |
| `fluid-launcher` | Um iniciador de comandos sem moldura, ao estilo do Spotlight, que um atalho global reabre |

@carousel{label="Os modelos de layout, como são criados pelo wails3 init"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="Um novo projeto fluid-sidebar: uma barra lateral com o nome do projeto e as opções Início, Projetos e Configurações, ao lado da página Início"}

**`fluid-sidebar`.** Uma barra lateral com páginas ao lado da página escolhida.
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="O painel fluid-tray: o nome do projeto, há quanto tempo ele está em execução, controles de alternância Em execução e Notificações e a opção Sair"}

**`fluid-tray`.** O pequeno painel aberto pelo ícone da bandeja.
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="Um novo projeto fluid-navbar: uma barra superior com pesquisa, Ajuda e um avatar, acima de uma barra lateral com páginas e de uma Visão geral com três números"}

**`fluid-navbar`.** Uma barra de navegação no topo, acima de uma barra lateral e da página.
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="Um novo projeto fluid-list-detail: uma lista de contatos à esquerda e os detalhes do contato escolhido à direita, com um divisor entre eles"}

**`fluid-list-detail`.** Uma lista ao lado do item escolhido, com um divisor que pode ser arrastado.
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="A primeira etapa de um novo projeto fluid-wizard: Etapa 1 de 4, com uma barra de progresso, uma página de Boas-vindas e os botões Voltar e Avançar"}

**`fluid-wizard`.** Etapas com uma barra de progresso, Voltar e Avançar.
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="A janela fluid-launcher: um campo de pesquisa acima de uma lista de comandos e uma dica de que Ctrl+Shift+Space a reabre"}

**`fluid-launcher`.** Um inicializador de comandos que pode ser reaberto por um atalho global.
@end

O README de cada projeto explica onde cada item está e o que alterar primeiro.

## Atualizar o FluidUI

Para atualizar, execute `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` novamente. O renderizador acompanha a versão, assim como o restante do kit de ferramentas.

A seguir: [Estado após uma recompilação](/experimental/fluidui/rebuild-state/).
