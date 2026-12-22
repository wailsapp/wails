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
| `wails3 init -n <name> -t fluid-components` | Cria a galeria de componentes: [todos os componentes](/experimental/fluidui/components/) em execução, implementados em Go, para você copiar |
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

O README de cada projeto explica onde cada item está e o que alterar primeiro.

## Atualizar o FluidUI

Para atualizar, execute `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` novamente. O renderizador acompanha a versão, assim como o restante do kit de ferramentas.

A seguir: [Estado após uma recompilação](/experimental/fluidui/rebuild-state/).
