---
title: "FluidUI"
description: "Crie um aplicativo desktop nativo em Go sem frontend web: um único arquivo Go, renderizado pela GPU, que um agente de IA consegue ver."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Um painel de vendas renderizado pelo FluidUI: blocos de estatísticas, um gráfico de linhas, um gráfico de rosca, um gráfico de barras e uma tabela de pedidos recentes, no tema escuro" expand}

*O exemplo `demo-dashboard`, renderizado pela GPU. `wails3 init -n dashboard -t demo-dashboard` cria um para você.*

@note{type="caution" title="Experimental"}
O FluidUI é um experimento opcional. Ele permanece desativado até você [ativá-lo](#ative-o-fluidui), e suas APIs e formatos de arquivo podem mudar entre versões.

@end

O FluidUI permite criar um aplicativo desktop nativo em Go sem frontend web. Você escreve toda a interface manualmente em um único arquivo Go, a GPU a renderiza, e um agente de IA pode fazer o mesmo e ver o que criou.

**Este guia leva cerca de 15 minutos.** Você instalará o kit de ferramentas, criará um aplicativo, lerá seu código linha por linha, escreverá um aplicativo de notas em um único arquivo, mudará sua aparência, permitirá que um agente o veja e fará a compilação. Views, os mesmos widgets descritos em arquivos simples, e o [Constructor](/experimental/constructor/), o editor visual para elas, são opcionais e têm uma página própria.

## Requisitos

Você precisa do [Go 1.26](https://go.dev/dl/) ou posterior e do Git. O Go baixa sozinho qualquer conjunto de ferramentas mais recente de que precisar. O renderizador, uma versão modificada do Ebitengine, e o mecanismo de composição de texto fazem parte do kit de ferramentas, portanto não há mais nada para instalar ou preparar. Se o Go não estiver instalado, `wails3` informará isso e onde obtê-lo. Instale-o, abra um novo terminal e execute o comando novamente.

### Requisitos do sistema

Outros requisitos do sistema:

@tabs{sync-key="platform"}
[macOS]
As Ferramentas de Linha de Comando do Xcode:

```sh
xcode-select --install
```

[Windows]
Nada mais. Nenhum compilador C.

[Linux]
Um compilador C, `pkg-config` e os pacotes de desenvolvimento do GTK 4 e do WebKitGTK 6.0. No Ubuntu ou Debian:

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor` lista esses pacotes para sua distribuição.

As janelas renderizadas pela GPU precisam do GTK 4, portanto `wails3` recusa `-tags gtk3` nesses projetos.

@end

`wails3 build`, `wails3 dev` e o Constructor compilam seus projetos com cgo no macOS e no Linux, como fazem com um projeto web, e sem cgo no Windows. A compilação para outro sistema funciona como em um projeto web: no macOS ou Linux, com Docker ou Podman; no Windows, somente para Windows, pois os contêineres não são executados nele. A guia **Ferramentas** do Constructor informa o que está faltando.

Um `go build` simples também funciona.

Para compilar sem cgo, sem compilador C nem pacotes de desenvolvimento, defina `CGO_ENABLED: "0"` em cada destino macOS e Linux no `wails.yaml`. As compilações para celulares sempre usam cgo, portanto essa opção deve ser definida nos destinos desktop, e não na compilação inteira:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Esses destinos passam a usar o backend somente em Go, que permite compilá-los e empacotá-los em qualquer outro sistema, inclusive no Windows, sem contêiner. Um destino omitido continua usando cgo. Um projeto que importe um pacote escrito com cgo não pode ser compilado dessa forma.

### Celulares e tablets

Para também executar em um celular ou tablet, o que é opcional, você precisa do Xcode em um Mac ou do Android SDK, NDK e um JDK. Consulte [Celulares e tablets](/experimental/fluidui/mobile/).

### Verifique sua configuração

`wails3 doctor` mostra o que foi encontrado. Execute-o dentro de um projeto FluidUI: ele marcará o npm, usado apenas por projetos web, como desnecessário e não o considerará ao determinar se o ambiente está pronto. Se executado em outro local, ele também solicitará o npm.

### Máquinas sem GPU

As visualizações são renderizadas pela GPU. Em uma máquina virtual Windows ou Linux sem GPU, execute isto em cada terminal que você usar; caso contrário, o aplicativo se recusará a iniciar e informará o motivo. O macOS não tem renderizador por software e, portanto, precisa de uma GPU.

@tabs{sync-key="platform"}
[Windows]
No PowerShell:

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


Quando seu aplicativo se recusa a iniciar, o Console do Constructor oferece a mesma opção como um botão; um aplicativo compilado e iniciado pela área de trabalho a oferece em uma caixa de diálogo. Consulte [Compilar e empacotar](/experimental/fluidui/build/).

## Ative o FluidUI

O FluidUI é um experimento, portanto `wails3` o mantém desativado até você solicitar sua ativação. Instale `wails3` da maneira habitual:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Para aderir ao experimento, crie um projeto a partir de um modelo do FluidUI:

```sh
wails3 init -n myapp -t fluid-starter
```

O `wails.yaml` do projeto indica que ele é um projeto FluidUI (`native: true`); portanto, nessa pasta, `wails3 build`, `wails3 dev`, `wails3 edit` e `wails3 constructor` funcionam sem nenhuma outra configuração. Um aplicativo compilado com FluidUI é executado em qualquer computador, sem configuração alguma.

`wails3 constructor` funciona em qualquer lugar, sem nada para configurar. Para ver os modelos do FluidUI em `wails3 init -l`, defina `WAILS_EXP_FLUIDUI`. No Bash ou Zsh:

```sh
export WAILS_EXP_FLUIDUI=1
```

No PowerShell do Windows:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

Definir essa variável como `0` ou `false` desativa o FluidUI, tanto nos projetos quanto para `wails3 mcp`.
`wails3 constructor` é a exceção: ele sempre ativa o FluidUI. Sem um projeto FluidUI ou essa configuração, nada muda nos seus projetos existentes nem no seu fluxo de trabalho.

Os projetos FluidUI são compilados com o [Wake](/experimental/yaml-builds/), o mesmo sistema de compilação opcional, e `wails3` o ativa automaticamente para esses projetos. Você não deve definir `WAILS_EXP_USE_WAKE` por conta própria.

### Verifique seu PATH

Se o Wails já estiver instalado, verifique qual `wails3` é executado. Uma versão mais antiga que apareça antes no seu `PATH` não reconhece `constructor` nem `edit` e não informa isso: ela exibe a ajuda e encerra como se não houvesse nenhum problema. Coloque a pasta bin do Go primeiro e verifique:

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
No PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

Se `wails3` não for encontrado ou não for a versão que você acabou de instalar, a linha `PATH` não foi aplicada a este terminal. `which -a wails3` (`where.exe wails3` no PowerShell) lista todas as cópias na ordem em que são testadas.

## Crie um aplicativo

Crie um projeto:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### A primeira execução

Na primeira vez, `wails3 init` resolve os módulos Go, e a primeira compilação compila o kit de ferramentas; por isso, o processo leva um ou dois minutos. Em seguida, uma janela é aberta e pergunta quem é você. Digite um nome e pressione **Saudar**. Deixe o aplicativo em execução para a próxima página.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="O aplicativo inicial: um título que pergunta quem é você, um campo de nome e um botão Saudar" expand}

### Arquivos do projeto

Estes são os arquivos com os quais você trabalhará:

| Arquivo | O que é |
| --- | --- |
| `main.go` | O aplicativo inteiro |
| `AGENTS.md` | Instruções para agentes de IA que trabalham no projeto |
| `wails.yaml`, `build/` | Como o projeto é compilado e empacotado, e as imagens que ele usa |

### Opções do projeto

O projeto tem um repositório Git e um primeiro commit. Adicione `--no-git` para omiti-los e `--look australis` para começar com a outra aparência. `wails3 init -l` lista as demais opções. Sem `-t`, `wails3 init` cria o frontend web habitual do Wails ou usa o modelo salvo nos padrões do Wails.

### Comece com um layout

Esses modelos também são `main.go`, cada um com uma estrutura comum de aplicativo já organizada e pronta para ser preenchida. Use um deles no lugar de `fluid-starter`, como em `wails3 init -n hello -t fluid-sidebar`:

| Modelo | O que é |
| --- | --- |
| `fluid-sidebar` | Uma janela padrão: uma barra lateral de páginas sobre o plano de fundo fosco do sistema, ao lado de uma área de conteúdo sólida |
| `fluid-tray` | Um aplicativo na bandeja do sistema ou, no macOS, na barra de menus, cujo ícone abre um pequeno painel |
| `fluid-navbar` | Uma barra de navegação na parte superior, acima de uma barra lateral de páginas e da página escolhida |
| `fluid-list-detail` | Uma lista ao lado dos detalhes do item selecionado, com um divisor que você pode arrastar |
| `fluid-wizard` | Um assistente de configuração: etapas, uma barra de progresso e os botões Voltar e Avançar |
| `fluid-launcher` | Um inicializador de comandos sem moldura, semelhante ao Spotlight, que reaparece por meio de um atalho global |

O README de cada projeto explica onde cada elemento fica e o que alterar primeiro.

## O guia

Leia-o na ordem: cada página se baseia na anterior.

1. [Início rápido](/experimental/fluidui/first-app/)
2. [Criar um aplicativo de notas](/experimental/fluidui/notes-app/)
3. [Janelas](/experimental/fluidui/windows/)
4. [Temas e aparências](/experimental/fluidui/themes/)
5. [Capturas de tela e agentes de IA](/experimental/fluidui/agents/)
6. [Compilar e empacotar](/experimental/fluidui/build/)
7. [Celulares e tablets](/experimental/fluidui/mobile/)
8. [Referência de comandos](/experimental/fluidui/reference/) e [componentes](/experimental/fluidui/reference/components/)
9. [Limitações conhecidas](/experimental/fluidui/what-to-expect/)

Três guias vão além do tutorial: [Planos de fundo](/experimental/fluidui/backgrounds/), sobre a cor, o gradiente ou a imagem por trás de qualquer elemento; [Movimento](/experimental/fluidui/motion/), sobre como fazê-lo se mover; e a [Galeria de componentes](/experimental/fluidui/components/), um projeto que contém todos os componentes.

Próximo: [Início rápido](/experimental/fluidui/first-app/).

## Conte-nos o que você descobrir

O FluidUI é um experimento, por isso queremos saber como foi sua experiência. Publique na [categoria Experiments do GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Diga o que você tentou fazer, o que aconteceu e qual é a sua plataforma. Capturas de tela ajudam. Queremos saber especialmente em que ponto este guia deixou de funcionar e o que você tentou criar, mas não conseguiu.
