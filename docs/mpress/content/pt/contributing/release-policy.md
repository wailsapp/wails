---
title: "Política de lançamentos"
description: "Como o Wails v3 numera seus lançamentos nightly e quinzenais, como os mantenedores os publicam e por que os usuários devem fixar versões."
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## O modelo em uma tabela

O Wails v3 faz lançamentos com base em um **cronograma, não em funcionalidades**. Após a versão de referência `v3.0.0`:

| Lançamento | Tag | Periodicidade | Lançamento no GitHub | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| Nightly | `v3.<next>.0-nightly.<YYYYMMDD>` (data UTC; `.N` é acrescentado se houver uma nova execução no mesmo dia) | automatizado, diário, somente quando PRs mesclados no intervalo de versão testado geram notas visíveis para o usuário | pré-lançamento, **não** marcado como Latest | mesma versão sem `v`, dist-tag `nightly` |
| Quinzenal | `v3.<next>.0` | automatizado, a cada dois domingos 20:00 Australia/Sydney **(dia não confirmado)** | lançamento normal, marcado como Latest | mesma versão, dist-tag `latest` |
| Correção emergencial | `v3.<current>.<N>`, `N > 0` | raro, manual | versão normal, Latest | mesma versão, dist-tag `latest` |
| Principal | `v4.0.0` | somente para alterações incompatíveis | lançamento normal | `latest` |

`<next>` é a maior versão minor **lançada** de v3 mais um. Uma nightly é uma prévia do **próximo lançamento quinzenal** e, por isso, sua base é a tag de lançamento mais alta (pré-lançamentos são ignorados): após um hotfix `v3.1.1`, a próxima nightly continua sendo `v3.2.0-nightly.*`. Ela precisa ter uma versão maior porque um pré-lançamento é ordenado abaixo do seu próprio lançamento: `v3.0.0-nightly.<date>` seria ordenado antes de `v3.0.0`.

**Um incremento da versão minor não é um marco de funcionalidades.** `v3.4.0` é "o lançamento quinzenal depois de `v3.3.0`". Para saber o que mudou, leia as notas de lançamento, não o número da versão.

A política é escolhida pelo **formato** da versão: um sufixo `-nightly.` indica um nightly; qualquer outro sufixo (`-alpha`, `-beta`, `-rc`) indica uma compilação legada anterior à GA; a ausência de sufixo indica um lançamento.

### Versões sincronizadas

A CLI, o módulo Go e o pacote npm `@wailsio/runtime` usam a **mesma versão**, obtida de `v3/internal/version/version.txt` (`3.2.0-nightly.20261102` no npm para a tag `v3.2.0-nightly.20261102`). Os projetos criados com `wails3 init` fixam `@wailsio/runtime` na própria versão da CLI; as compilações de desenvolvimento da CLI usam `latest` como alternativa.

## Exemplo prático

| Data | Evento | Tag | `go install ...@latest` é resolvido como |
| --- | --- | --- | --- |
| dom., 25 de out. | GA, lançamento manual | `v3.0.0` | `v3.0.0` |
| seg., 26 – sáb., 31 de out. | nightlies | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| dom., 1 de nov., às 20:00 no horário de Sydney | versão minor | `v3.1.0` | `v3.1.0` |
| seg., 2 de nov. | nightly (prévia do próximo lançamento quinzenal) | `v3.2.0-nightly.20261102` | `v3.1.0` |
| qua., 4 de nov. | correção emergencial, manual, a partir de um branch de lançamento | `v3.1.1` | `v3.1.1` |
| dom., 6 de dez., 20:00 Sydney | quinzenal (a primeira em `FORTNIGHTLY_ANCHOR_SYDNEY`) | `v3.2.0` | `v3.2.0` |
| dom., 13 de dez. | semana de folga: sem lançamento quinzenal; as builds noturnas continuam | | `v3.2.0` |
| dom., 20 de dez., 20:00 Sydney | quinzenal | `v3.3.0` | `v3.3.0` |

Um lançamento quinzenal é sempre ordenado acima de todas as nightlies com o mesmo número, e uma nightly nunca se torna `@latest`.

## O que os usuários executam

| Objetivo | Comando |
| --- | --- |
| Lançamento mais recente (quinzenal ou hotfix) | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` ou `wails3 update cli` |
| **Reproduzível (recomendado)** | fixe uma tag exata: `v3.1.0` em `go.mod`, na CI e na documentação |
| Um nightly | sua tag exata (`@v3.2.0-nightly.20261102`), `wails3 update cli -nightly` |
| Compilação mais recente de qualquer tipo | `wails3 update cli -pre` |
| Pacote npm do runtime | `@wailsio/runtime` (`latest` = quinzenal/hotfix, `nightly` = nightly) |

Por que isso funciona: o Go resolve `@latest` como a tag mais alta **sem um sufixo de pré-lançamento** e só considera pré-lançamentos quando não existe nenhum lançamento. A caixa de seleção "pre-release" do GitHub não é visível para o proxy do Go; portanto, os nightlies usam um sufixo de pré-lançamento semver em vez de depender dela. Sempre fixe a versão em produção.

## Branches

| Branch | Finalidade |
| --- | --- |
| `master` | Desenvolvimento e nightlies. |
| `releases/**` | Branches de curta duração para lançamentos avulsos: a GA `v3.0.0` e correções emergenciais. Exigem a mesma CI que `master`. |

Os lançamentos quinzenais são gerados a partir de `master`, mas **não a partir do commit mais recente do branch**: o workflow escolhe o commit mais recente desde o lançamento quinzenal anterior em que todas as verificações obrigatórias (`v3 Build Results`, `Run Go Tests`, `Bundled runtime matches source`) passaram e cria a tag exatamente nesse commit. Se nenhum estiver verde, nada é lançado. As nightlies são geradas a partir de `master` e apenas emitem um aviso quando o HEAD não está verde.

## Como preparar um lançamento

Os direitos de lançamento são restritos ao líder do projeto (consulte o documento de governança). Colaboradores nunca criam tags nem publicam; eles descrevem as alterações visíveis para o usuário nos títulos dos PRs ou em uma seção de descrição `## Release notes`. A automação de lançamento gera notas com base nos PRs mesclados no intervalo exato de commits testado; `v3/UNRELEASED_CHANGELOG.md` foi removido.

Tudo é executado a partir de **Nightly + Fortnightly Release v3** (`.github/workflows/nightly-release-v3.yml`):

- **Nightly (automático)** às 15:00 UTC. É ignorado quando o changelog ainda não lançado está vazio.
- **Quinzenal (automático)** às 20:00, horário de Sydney, a cada dois domingos. O cron do GitHub funciona somente em UTC e não consegue expressar "semana sim, semana não"; por isso, dois crons (09:00 e 10:00 UTC) são executados todo domingo, e um job de verificação só prossegue quando forem 20:00 em Sydney (considerando o horário de verão), em um domingo que caia um número inteiro de quinzenas após `FORTNIGHTLY_ANCHOR_SYDNEY` (6 de dezembro de 2026). O release quinzenal passa pelo gate de release, seleciona o commit verde mais recente, incrementa a versão minor e cria a tag nesse commit sem alterar o changelog. Em seguida, atualiza apenas os campos de versão em `master` (`version.txt` e as versões dos pacotes de runtime), de modo que as atualizações de dependências e de lockfile mescladas depois do commit selecionado são preservadas. O npm publica a partir da tag, não a partir de `master`.
- **Manual.** Execute o fluxo de trabalho com `channel`, `dry_run` (ativado por padrão) e, opcionalmente, `release_version`. Uma simulação imprime a versão, o tipo, os sinalizadores do GitHub, a dist-tag do npm e as notas sem alterar o GitHub nem o npm.
- **GA ou hotfix.** Defina `release_version` (`v3.0.0`, `v3.1.1`). Um hotfix para uma linha mais antiga também pode definir `ref: releases/...`; o commit de lançamento correspondente é trazido de volta para `master` por cherry-pick.
- **`release_version` a partir de `master`.** Defina também `channel: fortnightly`. A versão determina o tipo de release e suas flags do GitHub e do npm, mas o canal determina como o release é publicado: `fortnightly` cria a tag no commit testado e depois sincroniza os campos de versão com `master`; `nightly`, o padrão, primeiro envia por push um commit de incremento de versão para `master` e cria a tag nesse commit.

Simulação local: `cd v3/tasks/release && go run release.go --dry-run --channel fortnightly`; `go run release.go --print-policy v3.2.0-nightly.20261102` mostra as flags derivadas.

### Mecanismos de proteção

- Uma versão automática deve ser estritamente maior (na ordem semver, pré-lançamento < lançamento) que todas as tags existentes; caso contrário, a ferramenta se recusa a prosseguir.
- Apenas um trabalho de lançamento por vez (grupo de simultaneidade compartilhado).
- A publicação no npm é acionada pela **tag** do lançamento e compila o commit marcado.
- Uma simulação (dry run) para antes de qualquer commit, push ou tag, portanto não tem como mostrar se os pushes de uma execução real serão aceitos.

**Pushes para `master`.** A branch `master` só aceita alterações por meio da fila de merge, portanto todo push que o workflow faz para ela é rejeitado:

- Em `nightly`, o push vem antes da tag, portanto a execução falha depois do CI sem que nenhuma tag tenha sido criada. Isso também se aplica ao nightly automático.
- Em `fortnightly`, o push é a última etapa, depois da tag e do release no GitHub. Em vez disso, incorpore a sincronização de versão por meio de um pull request: execute os comandos da etapa "Sync release commit back to master" do workflow em um branch criado a partir de `master` e faça o commit com a mensagem `chore(v3): sync version to vX.Y.0`.

Até que o workflow consiga atualizar `master` por meio da fila de merge, nenhuma versão nightly poderá ser publicada, seja automática ou manual. Uma release manual a partir de `master` que defina `release_version` deve usar `channel: fortnightly`. Sem `release_version`, `fortnightly` incrementa a versão minor por conta própria; portanto, não use esse recurso como substituto de uma nightly.

## Controle de lançamento

O **lançamento quinzenal** (nunca a nightly) se recusa a criar a tag enquanto existir qualquer um destes itens:

1. issues ou pull requests abertos com o rótulo `P0` ou `release-blocker`;
2. issues abertas com o rótulo `regression` criadas desde o último lançamento quinzenal;
3. alertas abertos do Dependabot de severidade crítica ou alta, alertas abertos de verificação de código de severidade crítica ou alta e qualquer alerta aberto de verificação de segredos, **somente para código distribuído**. Alertas localizados exclusivamente em `v2/internal/staticanalysis/test/` (artefatos de teste de análise estática), `v3/examples/`, `v2/examples/`, `website/`, `docs/`, `.github/` ou em qualquer diretório `examples/` são ignorados (`SHIPPED_ALERT_IGNORE` em `v3/tasks/releasegate/main.go`, **o responsável deve revisar**);
4. avisos de segurança do repositório que ainda estejam em `triage`.

**Quem pode definir um bloqueador.** Um rótulo só é considerado se o evento `labeled` mais recente correspondente (sem um `unlabeled` posterior) tiver sido realizado por um membro da equipe `wailsapp/maintainers` ou por um colaborador com permissão `maintain`/`admin`. O mesmo rótulo aplicado por qualquer outra pessoa é ignorado e registrado, de modo que pessoas externas não possam bloquear nem desbloquear um lançamento. O rótulo `high-priority` aplicado automaticamente **não** é usado deliberadamente. Contas de bot, como `taliesin-ai`, passam pela lista de permissões se tiverem `maintain`; isso é intencional, e o agente de triagem pode aplicar rótulos de bloqueio com evidências.

**Comportamento em caso de falha.** O gate falha em modo **fechado**: se uma API de alertas ou a lista de permissões não puder ser lida, a release quinzenal é interrompida. Em caso de falha, ele não cria nenhuma tag, grava a lista (com links) no resumo do job e, quando a variável de repositório `FORTNIGHTLY_STATUS_ISSUE` está definida, atualiza um comentário na issue única "Fortnightly release status".

**Configuração que o proprietário precisa fazer no GitHub** (nada é criado automaticamente): crie os rótulos `P0`, `release-blocker` e `regression`; crie a issue "Fortnightly release status" e defina `FORTNIGHTLY_STATUS_ISSUE` com o número dela; conceda a `WAILS_REPO_TOKEN` acesso de leitura a Issues, Pull requests, Administration (permissão de colaborador), Dependabot alerts, Code scanning alerts, Secret scanning alerts, Repository security advisories e Members da organização, além de acesso de escrita em Issues para o comentário de status. O `GITHUB_TOKEN` padrão não consegue ler esses dados.

**Substituição.** `override_reason` (entrada de workflow-dispatch) ignora o controle. O motivo, o autor da ação e todos os bloqueios ignorados são registrados no resumo e na issue de status. Somente o líder de lançamento deve usá-la. O GitHub não pode restringir uma entrada a uma única pessoa; portanto, execute o trabalho de lançamento em um ambiente com revisores obrigatórios (recomendado), para que uma substituição exija aprovação explícita.

## Conteúdo relacionado

- [Testes e integração contínua](/contributing/testing-ci/)
- [Triagem para mantenedores](/contributing/maintainer-triage/)
