---
title: "Juggler"
description: "Uma interface gráfica para agentes de código locais e remotos"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Captura de tela do Juggler](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) é um agente de código com Git, um terminal e pré-visualizações ao vivo ao lado da conversa. Ele roda no seu notebook ou em uma máquina Linux sem tela. É construído com Wails v3 para macOS, Windows e Linux e usa boa parte do que o Wails oferece:

- **Muitas janelas em um só processo.** Cada janela é uma visualização sem moldura de um servidor de agente local ou remoto. O Juggler cuida da geometria delas em vários monitores, além do zoom e da transferência para uma instância única.
- **Integração nativa.** O Juggler usa menus de aplicativo e atalhos de teclado, caixas de diálogo de arquivos, soltar arquivos nativo que pode ser ligado e desligado em tempo de execução, e o atualizador automático.
- **Uma webview sem janela.** O servidor de agente é um aplicativo em segundo plano sem janela, e suas ferramentas rodam em uma webview oculta que continua ativa enquanto está escondida.
- **Testes em webviews do Wails.** A suíte de testes de navegador roda em um conjunto de webviews do Wails fora da tela nas três plataformas.

Recursos de que o Juggler precisava e que o Wails ainda não tinha são oferecidos ao upstream como propostas e pull requests.

[Site](https://juggler.studio) | [Ver no GitHub](https://github.com/juggler-ai/juggler)
