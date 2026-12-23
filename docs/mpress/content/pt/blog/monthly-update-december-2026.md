---
title: "Atualização mensal: dezembro de 2026"
description: "As versões menores passam a ter cadência quinzenal, a UI renderizada pela GPU está em testes e o Wails v2 entra em modo de manutenção."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="O logotipo do Wails com um gorro de Papai Noel, entre uma cabana de inverno coberta de neve com um boneco de neve e uma praia australiana ao pôr do sol com um churrasco." expand}

Boas-vindas à primeira atualização mensal do Wails. Todo mês, vamos compartilhar o que mudou na forma como lançamos o Wails, no que estamos trabalhando e qualquer coisa para a qual você deva se planejar.

## As versões menores passam a ter cadência quinzenal

Quando lançamos o v3.0.0, planejávamos publicar uma nova versão menor toda semana. Na prática, isso não aconteceu: o v3.1.0 saiu em 1 de novembro e não houve outra versão menor desde então.

Um mês é muito tempo de espera por uma versão que não seja nightly. Correções e recursos vêm entrando nas nightlies, mas, se você fixa suas dependências em versões estáveis, ainda não os recebeu.

Por isso, estamos mudando a cadência. **As versões menores passarão a ser lançadas a cada duas semanas.** Conseguimos manter um cronograma quinzenal, e ele ainda faz as mudanças chegarem até você muito antes do que vinham chegando.

Nada mais muda:

- As **nightlies** continuam como antes, para quem quer as mudanças mais recentes assim que elas entram.
- Os **hotfixes** continuam sendo lançados como versões de patch quando algo urgente precisa de correção.
- **`@latest`** continua apontando para a versão estável mais recente, e ainda recomendamos fixar uma versão exata em produção.

Consulte a [política de lançamentos](/contributing/release-policy/) para entender como funcionam versões, tags e canais.

## A UI renderizada pela GPU está em testes

Estamos desenvolvendo um kit de ferramentas de UI renderizado pela GPU para o Wails, e um pequeno grupo de testadores iniciais já está experimentando. Até agora, os resultados são bons.

Com ele, você cria um aplicativo desktop nativo inteiramente em Go, sem frontend web. Você escreve a interface em Go, e a GPU a desenha dentro de uma janela do Wails. Seus serviços, eventos e o restante do Wails funcionam como hoje.

Veja o `wails3 setup` reconstruído com o kit de ferramentas. Ele tem as mesmas etapas, textos e comportamento do assistente web, desenhados nativamente:

@image{light="/assets/screenshots/fluidui/setup-welcome-light.png" dark="/assets/screenshots/fluidui/setup-welcome-dark.png" alt="A etapa Welcome do assistente de configuração do wails3 desenhada pelo kit de ferramentas de UI para GPU, com o logotipo do Wails, um botão Let's Start e uma barra lateral que lista as sete etapas da configuração." expand}

*A API é tão flexível que você pode deixar seus apps de GPU exatamente iguais aos seus apps web.*

### Feito com Go

- **Sem compilador C no Windows nem no Linux.** Os aplicativos são compilados com CGO desativado. As chamadas às APIs gráficas da plataforma passam pelo purego, e o shaping de texto é feito em Go.
- **Gráficos nativos em cada plataforma.** Metal no macOS, Direct3D 11 no Windows e OpenGL via GTK 4 no Linux. Nenhuma webview é criada para uma janela de GPU.
- **O Go controla a interface.** Layout, entrada e animação são executados em Go. A GPU desenha formas, sombras, recortes e transparência, e somente as partes da janela que mudam são redesenhadas.

### O que há no kit de ferramentas

- **Componentes.** Adaptações de todas as 64 famílias de componentes do catálogo shadcn/ui, de botões e formulários a gráficos, tabelas de dados, barras laterais e gavetas. Os temas claro e escuro vêm por padrão.
- **Layout.** Mecanismos de layout flexbox e grid, com formulários responsivos e alinhamento pela linha de base do texto.
- **Conteúdo rico.** Edição de texto, realce de sintaxe, 1,866 ícones Lucide, mapas, canvas de fluxos de trabalho, reprodução de vídeo e um visualizador de PDF.
- **Movimento.** Animações de mola, keyframes, linhas do tempo, animação guiada por gestos e 97 predefinições de animação prontas para uso.
- **Janelas nativas.** As barras laterais translúcidas usam vidro fosco no macOS e Mica no Windows 11. No Linux, o ambiente de desktop aplica desfoque a elas quando o compositor oferece suporte.

### As ferramentas ao redor

- **Modelos.** Seis layouts de aplicativo como ponto de partida: uma barra lateral translúcida, um aplicativo de bandeja, uma barra de navegação sobre uma barra lateral, uma lista ao lado dos detalhes de cada item, uma configuração passo a passo e um lançador de comandos.
- **Inspetor ao vivo.** Selecione qualquer elemento em um app em execução para ver o layout dele, onde ele foi criado no seu código e problemas comuns de acessibilidade, e edite as propriedades dele ao vivo.
- **Estado preservado entre recompilações.** Salve um arquivo Go em `wails3 dev` e o app recompilado abre com os mesmos valores, a mesma aba, a mesma posição de rolagem e o mesmo cursor.
- **Capturas de tela sem janela.** `wails3 shot` desenha um aplicativo diretamente em uma imagem. As capturas de tela do assistente de configuração acima foram feitas da mesma forma.
- **Feito para agentes de IA.** Os agentes podem criar um projeto, adicionar componentes, fazer capturas de tela e controlar o app com entrada virtual de mouse e teclado via MCP.
- **Portabilidade de apps existentes.** Uma skill do Claude Code porta um frontend web do Wails v3 (React, Vue, Svelte ou JavaScript puro) para uma janela nativa. Seus serviços Go permanecem como estão.

Ainda é uma prévia inicial. Os formatos de arquivo podem mudar, e o suporte a celulares e tablets está em estágio inicial. Compartilharemos mais novidades quando estiver pronto para você experimentar.

## O Wails v2 está em modo de manutenção

Quando lançamos o v3.0.0, dissemos que o v2 não deixaria de existir e continuaria recebendo atualizações críticas. Veja exatamente o que isso significa a partir de agora:

- **Sem novos recursos.** Não adicionaremos recursos ao v2, e novos pull requests de recursos não serão aceitos. Novos recursos devem ir para o v3. Pull requests de recursos abertos antes do lançamento do v3.0.0, em 26 de outubro de 2026, ainda serão revisados para o v2.
- **Correções de bugs até 26 de abril de 2027.** Continuaremos corrigindo bugs e aceitando pull requests de correção de bugs para o v2 durante seis meses após o lançamento do v3.0.0, até 26 de abril de 2027.
- **As atualizações de segurança continuam.** Continuaremos publicando correções de segurança para o v2.

Se você ainda usa o v2, agora é um bom momento para planejar sua migração. O [guia de migração v3](/migration/v2-to-v3/) aborda as mudanças, e você pode tirar dúvidas no [Discord](https://discord.gg/JDdSxwjhGf) ou no [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Obrigado por desenvolver com o Wails. Até o mês que vem!

Feliz Natal a todos que celebram!
