---
title: "Recursos experimentais"
description: "Um espaço para experimentos em andamento no Wails v3 — o que são, por que existem e como enviar feedback."
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="Aqui há experimentos"}
Tudo nesta seção é, por definição, um experimento. A maioria dos recursos aqui exige ativação explícita e vem desativada por padrão, e todos eles podem mudar de forma, ser renomeados ou ser totalmente removidos entre versões. Não baseie nada essencial neles sem estar preparado para mudanças frequentes.

@end

## O que significa "Experimental"

O Wails disponibiliza experimentos abertamente. Um experimento é uma ideia que consideramos promissora o bastante para colocar cedo em suas mãos — mas com a qual ainda não nos comprometemos totalmente. Estamos publicando-a *porque* queremos aprender com o uso real antes de decidir se ela se tornará uma parte permanente e com suporte do Wails.

Isso significa que algumas coisas se aplicam a tudo nesta seção:

- **Exige ativação explícita.** Os experimentos nunca alteram o comportamento padrão de `wails3`. Você os ativa deliberadamente (geralmente com uma variável de ambiente ou uma flag de compilação) e, quando estão desativados, nada muda no seu fluxo de trabalho existente. Para ativar o FluidUI, crie um projeto com um template do FluidUI ou use `WAILS_EXP_FLUIDUI=1`. O Constructor é a exceção: `wails3 constructor` funciona sem nenhum dos dois, e executá-lo constitui a ativação. Consulte [Ativação](/experimental/fluidui/#turn-it-on).
- **Pode não sobreviver.** Alguns experimentos evoluem para recursos estáveis. Outros são reformulados a ponto de se tornarem irreconhecíveis ou são abandonados. Preferimos testar ideias publicamente e aprender rápido a lançar apenas aquilo sobre o qual já temos certeza.
- **A API não está congelada.** Nomes, flags, valores padrão e comportamentos podem mudar entre versões enquanto um experimento toma forma. As notas de versão destacarão as mudanças, mas não espere as garantias de estabilidade oferecidas pelos recursos estáveis.

## Queremos seu feedback

Esta é a parte importante. A continuidade dos experimentos depende do retorno das pessoas que realmente os utilizam. Se você testar um deles, queremos mesmo saber:

- Funcionou no seu projeto? Em que pontos falhou?
- Foi mais rápido, mais claro ou mais agradável — ou não valeu a pena mudar?
- O que seria necessário para você usá-lo por padrão?

O feedback mais útil é concreto: o que você executou, o que esperava e o que realmente aconteceu. Cada experimento tem sua própria discussão na categoria **Experimentos** do GitHub Discussions.

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="Discussões sobre experimentos" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="Encontre a discussão do experimento que você está usando e conte como foi, o que quebrou ou o que está faltando."}
@end

## Experimentos atuais

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="Crie uma aplicação desktop nativa em Go sem frontend web. A interface fica em um único arquivo Go, é renderizada pela GPU e pode ser vista e controlada por um agente de IA."}
@linkcard{title="Constructor" href="/experimental/constructor/" description="Organize as views visualmente, conecte-as ao Go e compile e empacote a aplicação com o toolkit FluidUI."}
@linkcard{title="Wake" href="/experimental/wake/" description="Experimente o sistema de compilação nativo baseado em YAML: crie e configure um projeto em um único assistente, compile-o e empacote-o ou analise uma migração unidirecional a partir de Taskfiles."}
@linkcard{title="Compilações sem CGO" href="/experimental/purego/" description="Compile aplicações para macOS e Linux com CGO_ENABLED=0: sem toolchain C e com compilação cruzada sem Docker. Ativado com WAILS_PUREGO=1 ou com a build tag purego."}
@end
