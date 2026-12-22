---
title: "Compilações sem CGO (purego)"
description: "Compile aplicativos para macOS e Linux com CGO_ENABLED=0: sem cadeia de ferramentas C e com compilação cruzada sem Docker."
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="Recurso experimental"}
O backend sem CGO é opcional e habilitado pela tag de compilação `purego` (ou `WAILS_PUREGO=1`); ele **não** é o padrão. Sem essa tag, as compilações para macOS e Linux usam o backend cgo exatamente como antes. O comportamento pode mudar entre versões.

@end

## O que é

No macOS e no Linux, o Wails normalmente se comunica com as bibliotecas de interface do sistema (AppKit e WKWebView no macOS; GTK e WebKitGTK no Linux) por meio do cgo. O backend sem CGO faz as mesmas chamadas a partir de Go puro usando [purego](https://github.com/ebitengine/purego), que carrega as bibliotecas do sistema em tempo de execução.

A API pública do aplicativo permanece inalterada. Selecione o backend ao compilar; não é necessário alterar o código do aplicativo. Teste seu aplicativo no sistema de destino antes de distribuí-lo.

O que você ganha:

- **Nenhuma cadeia de ferramentas C para a compilação Go.** A compilação Go não precisa das ferramentas de linha de comando do Xcode, de `gcc` nem dos cabeçalhos de desenvolvimento do Linux. As compilações do frontend ainda precisam das ferramentas JavaScript habituais.
- **Compilação cruzada sem Docker.** Compile um binário para macOS ou Linux em qualquer sistema operacional usando apenas `go build`.

O Windows já é compilado sem cgo e não é afetado.

## Antes de habilitar

Use versões da CLI e do framework que incluam este experimento. Atualizar somente a CLI não adiciona o backend a uma dependência antiga do framework no `go.mod` do seu aplicativo. Para experimentar a versão de desenvolvimento, execute estes comandos no diretório do aplicativo:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

Ambos os comandos acompanham a ramificação móvel `master`. Para compilações reproduzíveis, use o mesmo commit testado para a CLI e o framework. Siga o [guia de instalação](/getting-started/installation/) para configurar a cadeia de ferramentas Go e a CLI.

Os backends experimentais para macOS e Linux são compatíveis com `amd64` e `arm64`. A compilação cruzada cria um executável para o destino solicitado; ela não executa esse arquivo na máquina de compilação. Teste-o no sistema operacional e na arquitetura de destino.

## Como usar

Escolha uma destas formas de selecionar o backend.

### Com a CLI do Wails

Em um projeto gerado com esta versão da CLI, `build`, `package` e `dev` usam o backend experimental quando `WAILS_PUREGO` está habilitado. Em um shell POSIX:

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

No PowerShell:

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

A CLI reconhece `1`, `true`, `on` e `yes`, sem diferenciar maiúsculas de minúsculas e ignorando espaços em branco ao redor. Um valor vazio não habilita este experimento.

Ou passe a tag para um único comando de compilação ou empacotamento:

```sh
wails3 build -tags purego
wails3 package -tags purego
```

Com a tag definida, os Taskfiles padrão atualizados compilam com `CGO_ENABLED=0` usando a cadeia de ferramentas Go do host. Por exemplo, compile um executável Linux ARM64 no macOS ou no Windows:

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

Projetos mais antigos mantêm seus Taskfiles existentes. Compare as tarefas de compilação personalizadas com os modelos atualizados ou use Go diretamente para testar o backend sem alterar essas tarefas. A variável de ambiente seleciona a tag nos comandos da CLI do Wails; ao usar apenas `go build`, é necessário informar a tag explicitamente.

### Diretamente com Go

Primeiro compile o frontend para que todos os recursos referenciados por `go:embed` existam e, em seguida, compile o aplicativo:

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` também funciona: o backend é o mesmo, e o cgo apenas continua disponível para o restante do programa.

Para uma compilação cruzada, defina também `GOOS` e `GOARCH`:

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

No Linux, selecione a pilha GTK3 com `-tags purego,gtk3,production`.

Para voltar ao backend padrão, remova a tag `purego` e desfaça a definição de `WAILS_PUREGO` (`unset WAILS_PUREGO` em um shell POSIX ou `Remove-Item Env:WAILS_PUREGO` no PowerShell). Ao voltar para o backend cgo do macOS ou Linux, remova também qualquer configuração explícita de `CGO_ENABLED=0`.

Se você compilar com `CGO_ENABLED=0`, mas esquecer a tag, a compilação será interrompida com um único erro que informa a correção:

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## Requisitos de tempo de execução

O aplicativo carrega as bibliotecas do sistema ao iniciar; portanto, elas precisam estar instaladas na máquina de destino, assim como em uma compilação com cgo:

| Plataforma | Bibliotecas | Versão mais antiga compatível |
|---|---|---|
| macOS | AppKit, WebKit (parte do sistema operacional) | A mesma do backend cgo |
| Linux (padrão) | GTK 4, WebKitGTK 6.0 | GTK 4.8, WebKitGTK 2.40 (Debian 12) |
| Linux (`gtk3`) | GTK 3, WebKit2GTK 4.1 | GTK 3.24, WebKit2GTK 2.36 (Ubuntu 22.04) |

As funções posteriores a essas versões mínimas são procuradas quando o aplicativo inicia e usadas somente quando estão disponíveis na biblioteca instalada; assim, o mesmo binário é executado tanto em sistemas antigos quanto em novos.

O aplicativo ainda usa bibliotecas de interface nativas e pode vincular dinamicamente bibliotecas do sistema, como a libc do Linux. `CGO_ENABLED=0` não significa que o executável seja totalmente estático. Quando uma biblioteca necessária em tempo de execução estiver ausente, instale a pilha GTK/WebKit correspondente no sistema de destino; instalar cabeçalhos C na máquina de compilação não corrige a ausência de uma biblioteca de tempo de execução.

## Empacotamento e assinatura

O backend elimina da compilação o requisito de uma cadeia de ferramentas C. Cada formato de pacote mantém seus próprios requisitos. Em particular, selecionar `purego` não torna multiplataforma as ferramentas existentes de implantação do AppImage. Consulte [Empacotamento no Linux](/guides/build/linux/).

Aplicativos macOS criados por compilação cruzada ainda precisam da assinatura e notarização adequadas antes da distribuição. Os instaladores do Windows ainda precisam de suas ferramentas de criação de instaladores. Consulte [Empacotamento no macOS](/guides/build/macos/) e [Empacotamento no Windows](/guides/build/windows/). No caso de dependências que usam cgo, `CGO_ENABLED=1` também exige um compilador C e quaisquer cabeçalhos ou bibliotecas necessários para o destino; selecionar o backend do Wails em Go puro não elimina os requisitos dessas dependências.

## Validação

As verificações de bindings gerados e `puregocheck` inspecionam símbolos nativos, proteções para versões opcionais e a cobertura do backend. O fluxo de trabalho de paridade do Linux exercita GTK4 e GTK3 com ambos os backends, incluindo solicitações de recursos, corpos de solicitação binários e despacho nativo; ele também faz a compilação cruzada de destinos Linux ARM64. As verificações de compilação cruzada confirmam que o código é compilado, enquanto as verificações de tempo de execução exercitam as bibliotecas nativas instaladas na máquina de teste.

O [guia de testes do backend](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md) descreve as sondagens de paridade e os testes de entrada de ponta a ponta. Ao relatar um problema, diferencie uma falha de compilação de uma falha de tempo de execução ou de empacotamento.

## Diferenças conhecidas

- **Os atalhos de menu no Linux usam registro no nível do aplicativo.** Evite atribuir atalhos conflitantes a menus diferentes. Remover explicitamente o menu de uma janela com `SetMenu(nil)` também impede que os atalhos do menu removido sejam ativados nessa janela; as outras janelas mantêm seus menus e atalhos.
- **Os painéis para abrir e salvar do macOS** são executados em um processo separado do sistema, assim como ocorre com cgo; os testes verificam se eles abrem e são cancelados corretamente.

Encontrou outra diferença? Conte para nós.

## Feedback

Conte-nos como foi no tópico **Compilações sem CGO**, em [Experimentos](https://github.com/wailsapp/wails/discussions/categories/experiments): informe seu sistema operacional e a versão, como você fez a compilação e o que funcionou ou não. O relato mais útil que podemos receber é um caso de falha acompanhado da saída de `wails3 doctor`.
