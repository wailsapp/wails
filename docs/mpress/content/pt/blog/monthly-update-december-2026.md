---
title: "Atualização mensal: dezembro de 2026"
description: "As versões minor passam a ter cadência quinzenal, a UI renderizada por GPU está em testes e o Wails v2 entra em modo de manutenção."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
sourcePath: "blog/monthly-update-december-2026.md"
---

Boas-vindas à primeira atualização mensal do Wails. Todo mês, vamos compartilhar o que mudou na forma como lançamos o Wails, no que estamos trabalhando e qualquer coisa para a qual você deva se planejar.

## As versões minor estão passando para uma cadência quinzenal

Quando lançamos o v3.0.0, planejávamos lançar uma nova versão minor toda semana. Na prática, isso não aconteceu: o v3.1.0 saiu em 1 de novembro, e não houve outra versão minor desde então.

Um mês é muito tempo de espera por uma versão que não seja nightly. Correções e recursos vêm chegando às nightlies, mas, se você fixa suas dependências em versões estáveis, ainda não teve acesso a eles.

Por isso, estamos mudando a cadência. **As versões minor agora serão lançadas a cada duas semanas.** Conseguimos manter um cronograma quinzenal, e ele ainda faz as mudanças chegarem até você muito antes do que vinham chegando.

Nada mais muda:

- As **nightlies** continuam como antes, para quem quiser as mudanças mais recentes assim que forem integradas.
- Os **hotfixes** continuam sendo lançados como versões de patch quando algo urgente precisa ser corrigido.
- **`@latest`** continua resolvendo para a versão estável mais recente, e ainda recomendamos fixar uma versão exata em produção.

Consulte a [política de lançamentos](/contributing/release-policy/) para entender como funcionam versões, tags e canais.

## A UI renderizada por GPU está em testes

Estamos trabalhando em uma UI renderizada por GPU para o Wails, e ela já está em testes. Os primeiros resultados são promissores. Compartilharemos mais quando ela estiver pronta para você experimentar.

## O Wails v2 está em modo de manutenção

Quando lançamos o v3.0.0, dissemos que o v2 não seria descontinuado e continuaria recebendo atualizações críticas. Veja exatamente o que isso significa daqui em diante:

- **Nenhum recurso novo.** Não vamos adicionar recursos ao v2, e novos pull requests de recursos não serão aceitos. Novos recursos devem ir para o v3. Pull requests de recursos abertos antes do lançamento do v3.0.0, em 26 de outubro de 2026, ainda serão revisados para o v2.
- **Correções de bugs até 28 de fevereiro de 2027.** Continuaremos corrigindo bugs e aceitando pull requests de correção de bugs para o v2 até o fim de fevereiro de 2027.
- **As atualizações de segurança continuam.** Continuaremos lançando correções de segurança para o v2.

Se você ainda usa o v2, agora é um bom momento para planejar sua migração. O [guia de migração v3](/migration/v2-to-v3/) aborda as mudanças, e você pode tirar dúvidas no [Discord](https://discord.gg/JDdSxwjhGf) ou no [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Obrigado por desenvolver com o Wails. Até o mês que vem!
