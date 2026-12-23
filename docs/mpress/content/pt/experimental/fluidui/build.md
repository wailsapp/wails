---
title: "Compilar e empacotar"
description: "Compile e empacote um aplicativo para seu computador e execute-o em uma máquina sem GPU."
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

Execute:

```sh
wails3 build
```

O aplicativo está em `bin/`. Ele não precisa de nenhum outro arquivo e não monitora alterações.

## Empacotar o aplicativo

Para entregá-lo a alguém, execute:

```sh
wails3 package
```

Isso cria um `.app` e um `.dmg` no macOS, o `.exe` e um instalador no Windows, e o programa com pacotes `.deb`, `.rpm`, Arch e AppImage no Linux, todos em `bin/`. O `.app` e o `.dmg` recebem o nome de produto do projeto. Se este computador não puder criar um pacote, ele será ignorado com a indicação do motivo, e os demais ainda serão criados. O instalador é feito em Go; ele só precisa do NSIS se o projeto exigir algo que apenas o NSIS oferece, como um script de instalação próprio. Um AppImage só pode ser criado no Linux.

### Escolher os formatos de pacote

Seu código, suas visualizações, imagens e temas são compilados no aplicativo, portanto não há arquivos para escolher. O que você pode escolher é o formato usado para empacotá-lo, em `wails.yaml`:

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

Remova um formato e `wails3 package` não o criará. O `.app`, o `.exe` e o programa são sempre criados. Cada computador lê sua própria lista.

## Celulares e tablets

O mesmo projeto pode ser compilado para iOS e Android: `wails3 build --targets ios/arm64` cria `bin/<product_name>-ios.app` para o Simulador do iOS, e `wails3 build --targets android/arm64` cria um AAB para o Google Play. Os requisitos de cada um e as instruções para executá-los e assiná-los estão em [Celulares e tablets](/experimental/fluidui/mobile/).

## Ícones e compilação

`build/appicon.png` é o ícone do aplicativo em todas as plataformas: substitua-o, e o próximo `wails3 package` usará o novo ícone. O ideal é que seja quadrado, com 1024 × 1024. A janela da imagem de disco exibe `build/darwin/dmg-background.png`, com 540 × 380, que inicialmente é a imagem do Wails; portanto, substitua-a também antes de entregar o aplicativo a alguém.

### Planos de compilação do Wake

Um projeto nativo é compilado com o Wake, o mecanismo de compilação do Wails, e só precisa de `project.native: true` em `wails.yaml` para isso. `wails3 build --plan` mostra o que uma compilação faria sem executá-la, e o conteúdo gerado por uma compilação é mantido em `.wails/`, que não faz parte do Git.

## Em uma máquina sem GPU

Um aplicativo compilado se recusa a usar um renderizador por software, a menos que alguém autorize seu uso. Ele grava imediatamente o motivo em stderr, onde quer que stderr esteja direcionado, e encerra com o status 1. `WAILS_FLUIDUI_SOFTWARE=1` permite executá-lo dessa forma uma vez.

### A caixa de diálogo de renderização por software

Quando iniciado por um gerenciador de arquivos, onde nada pode ler stderr, ele também pergunta em uma caixa de diálogo: **Usar renderização por software** o inicia novamente, e essa escolha fica armazenada para este aplicativo em `Wails/software-rendering`, na sua pasta de configuração do usuário. Exclua o arquivo nesse local para que a pergunta seja exibida novamente. A escolha apenas permite que ele aceite um dispositivo de software. Se o computador tiver uma GPU, ele usará a GPU. A caixa de diálogo não é exibida quando stderr é um terminal, um pipe ou um arquivo, quando `CI` ou `SSH_CONNECTION` está definido ou quando não há uma tela; SIGTERM ou SIGINT encerra um aplicativo que esteja aguardando. No Windows, um aplicativo compilado executado pelo PowerShell mostra o motivo depois do prompt, e o PowerShell não detecta seu status de saída. O macOS não oferece um renderizador por software.

A seguir: [Celulares e tablets](/experimental/fluidui/mobile/).
