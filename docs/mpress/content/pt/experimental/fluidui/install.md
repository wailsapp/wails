---
title: "Instalação"
description: "Instale o Go e o wails3, ative o FluidUI e verifique se seu computador pode executá-lo no macOS, Windows ou Linux."
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

Esta página prepara seu computador. Ao final, `wails3` poderá criar e executar um projeto FluidUI.

## O que você precisa

Você precisa do [Go 1.26](https://go.dev/dl/) ou posterior e do Git. O renderizador e o mecanismo de composição de texto fazem parte do kit de ferramentas, portanto não é necessário baixar mais nada para eles.

Seu sistema também precisa do seguinte:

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

Em outra distribuição, após a instalação do `wails3`, o comando `wails3 doctor` lista esses pacotes.

As janelas do FluidUI precisam do GTK 4, portanto o `wails3` recusa `-tags gtk3` em projetos FluidUI.

@end

Para também executar em um celular ou tablet, o que é opcional, consulte [Celulares e tablets](/experimental/fluidui/mobile/) para saber do que mais você precisa.

## Instale o Go e o wails3

Instale o [Go](https://go.dev/dl/), abra um novo terminal e verifique a instalação:

```sh
go version
```

Em seguida, instale o comando `wails3`:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

O Go o coloca na pasta `bin` do seu `GOPATH`. Essa pasta deve estar no seu `PATH`. Se o terminal não encontrar `wails3`, consulte [Verifique seu PATH](#verifique-seu-path).

## Ative o FluidUI

O FluidUI é experimental, portanto `wails3` não o disponibiliza até que você solicite. Criar um projeto a partir de um modelo do FluidUI equivale a fazer essa solicitação:

```sh
wails3 init -n myapp -t fluid-starter
```

O arquivo `wails.yaml` do projeto indica que ele é um projeto FluidUI (`native: true`), portanto você não precisa configurar mais nada nessa pasta. O aplicativo que você compilar será executado em um computador sem qualquer configuração.

Para também ver os modelos do FluidUI em `wails3 init -l`, defina `WAILS_EXP_FLUIDUI`:

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
No PowerShell:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` e `wails3 mcp` ativam o FluidUI por conta própria. Definir a variável como `0` ou `false` desativa o FluidUI tanto nos projetos FluidUI quanto para `wails3 mcp`. A exceção é `wails3 constructor`: ele sempre o ativa. Seus projetos web não são alterados.

Os projetos FluidUI são compilados com o [Wake](/experimental/yaml-builds/), um sistema de compilação opcional. `wails3` o ativa para esses projetos, portanto você não precisa definir `WAILS_EXP_USE_WAKE` por conta própria.

## Verifique sua configuração

Agora que `wails3` está instalado, peça que ele informe o que encontra:

```sh
wails3 doctor
```

Dentro de um projeto FluidUI, ele marca como desnecessário o npm, que somente projetos web usam. Quando executado em outro local, ele também solicita o npm. O FluidUI não precisa dele.

## Máquinas sem GPU

O FluidUI renderiza com a GPU. Em uma máquina virtual Windows ou Linux sem GPU, ative a renderização por software em todos os terminais que você usar. Sem ela, o aplicativo se recusa a iniciar e informa o motivo. O macOS não tem renderizador por software, portanto precisa de uma GPU.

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

Quando seu aplicativo se recusa a iniciar, o Console do Constructor oferece a mesma opção em um botão; quando um aplicativo compilado é iniciado pela área de trabalho, ele a oferece em uma caixa de diálogo. Consulte [Compilar e empacotar](/experimental/fluidui/build/).

## Verifique seu PATH

Se o Wails já estava instalado, verifique qual `wails3` é executado. Uma versão mais antiga que apareça antes no seu `PATH` não reconhece `constructor` nem `edit` e não informa isso: ela exibe a ajuda e encerra como se nada estivesse errado. Coloque primeiro a pasta `bin` do Go e verifique:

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

Se `wails3` não for encontrado ou não for o que você acabou de instalar, a linha `PATH` não foi aplicada a este terminal. `which -a wails3` (`where.exe wails3` no PowerShell) lista todas as cópias na ordem em que são testadas.

## Cgo e compilação cruzada

Você pode ignorar esta seção até querer compilar para outro sistema.

No macOS e Linux, `wails3 build`, `wails3 dev` e o Constructor compilam seu projeto com cgo, assim como fazem com um projeto web; no Windows, compilam sem ele. Um simples `go build` também funciona. A compilação para outro sistema funciona como em um projeto web: no macOS ou Linux, com Docker ou Podman; no Windows, somente para Windows, pois os contêineres não são executados nele. A guia **Ferramentas** do Constructor informa o que está faltando.

Para compilar sem cgo e sem compilador C nem pacotes de desenvolvimento, defina `CGO_ENABLED: "0"` em cada destino macOS e Linux no `wails.yaml`. Celulares sempre são compilados com cgo, portanto essa configuração deve ser aplicada aos destinos de desktop, e não à compilação inteira:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Esses destinos passam a usar o backend escrito somente em Go, que permite compilá-los e empacotá-los a partir de qualquer outro sistema, inclusive Windows, sem um contêiner. Um destino omitido continua usando cgo. Um projeto que importe um pacote escrito com cgo não pode ser compilado dessa forma.

Próximo: [Início rápido](/experimental/fluidui/first-app/).
