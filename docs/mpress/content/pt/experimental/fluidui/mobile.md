---
title: "Celulares e tablets"
description: "Execute um aplicativo FluidUI no iOS e no Android usando o mesmo main.go: veja o que é necessário, como executá-lo e compilá-lo e o que funciona em um celular."
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

O mesmo `main.go` é executado em um iPhone, iPad ou dispositivo Android. No iOS, a janela é renderizada
com Metal e, no Android, com OpenGL ES. Nada no seu código é específico de uma plataforma. A primeira
janela aberta com `app.Window.NewFluidUIWindow` ocupa toda a tela, e os widgets respondem ao toque,
além de mouse e teclado. Um layout criado para uma janela ampla talvez precise reorganizar os elementos em um celular:
o [tutorial de notas](/tutorials/05-notes-fluidui/) mostra como fazer isso nas últimas etapas.

@carousel{label="A galeria de componentes no Android"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="A galeria de componentes em dois celulares Android: um mostra o painel com blocos de estatísticas e um cartão de perfil; o outro mostra a seção de gráficos, ambos abaixo do logotipo do Wails e de um seletor de seção" expand}

**Celular.** Em uma tela estreita, a barra lateral da galeria se transforma em um seletor na parte superior, e cada seção ocupa toda a largura.
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="A galeria de componentes em um tablet Android na orientação paisagem: a barra lateral de seções à esquerda e o painel ao lado" expand}

**Tablet.** Um tablet tem espaço para o mesmo layout da versão para desktop. Ambos seguem a configuração de tema claro ou escuro do sistema.
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="A galeria de componentes no Android Emulator: o painel pode ser rolado, o tema escuro está ativado e o seletor abre os gráficos" width="540" height="1212"}

@note{type="caution" title="Novo"}
O suporte a celulares e tablets é mais recente que o suporte a desktop. A digitação e a instalação foram testadas em um iPhone, e o restante, no Simulador do iOS e no Emulador do Android; nada foi executado em um dispositivo Android até o momento. Consulte [Limitações conhecidas](/experimental/fluidui/what-to-expect/) para saber o que comprovadamente não funciona.
@end

## O que é necessário

| Plataforma | Também é necessário |
| --- | --- |
| iOS e iPadOS | Um Mac com o Xcode completo, não apenas suas ferramentas de linha de comando |
| Android | O SDK do Android com platform-tools, uma plataforma do SDK (API 36), build-tools e o NDK (r29); um JDK, como o OpenJDK 21, para o Gradle; e `ANDROID_HOME` definido como o caminho do SDK |

### Ferramentas do Android

`wails3 doctor` lista os SDKs do iOS e as ferramentas do Android que consegue detectar. Para instalar os componentes do Android com as ferramentas de linha de comando e criar um emulador:

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

Em um computador Intel ou AMD, use `x86_64` no lugar de `arm64-v8a` para o emulador.

## Executar

No seu projeto:

```sh
# The iOS Simulator
wails3 run --target ios/arm64
# A connected iPhone or iPad, by its identifier
wails3 run --target ios/arm64 --destination device --device <udid>
# A connected Android device, or the Android Emulator on a Mac with Apple silicon
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Cada comando compila, instala e inicia o aplicativo e, no Android, exibe seu log. `--device` seleciona um dispositivo ou simulador específico e é necessário para um iPhone ou iPad; no Android, `--emulator` indica o dispositivo virtual que deve ser iniciado. `wails3 dev` aceita o mesmo `--target`.

Um aplicativo que armazena dados com `data` ou com o serviço SQLite é encerrado imediatamente no Android Emulator em um PC, que executa o Android x86_64: o SQLite usado por eles faz chamadas de sistema que o Android x86_64 proíbe. Até que isso seja corrigido no projeto upstream, primeiro execute `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` e `go mod tidy` no projeto. Os telefones e o emulador arm64 não são afetados.

O Android Emulator precisa renderizar usando a GPU do computador. Um emulador que renderiza por software, com o SwiftShader, como acontece quando não há uma GPU disponível, é recusado: o aplicativo abre e fecha imediatamente, e o log informa `hardware GPU required`. Em um telefone, ainda não há uma configuração que permita a renderização por software; portanto, inicie o emulador com a GPU:
`emulator -avd <name> -gpu host`.

## Compilar

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name` e `binary_name` são os nomes definidos em `project` no arquivo `wails.yaml`.

### Assinatura e lojas

Um dispositivo, a App Store e o Google Play exigem assinatura: adicione uma identidade de assinatura e um perfil de provisionamento em `signing`, no bloco `ios` de `wails.yaml`, e um keystore em `signing`, no bloco `android`. `wails3 package --targets android/arm64 --formats aab` cria um `.aab`, e `wails3 sign --targets android/arm64 --formats aab` o assina para o Google Play. O envio para qualquer uma das lojas fica por sua conta.

Um iPhone, iPad ou a App Store exige um `.ipa`, que é compilado para um dispositivo, não para o Simulador. Adicione um perfil para ele a `wails.yaml`:

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

Com a assinatura do iOS configurada conforme descrito acima, `wails3 package --profile appstore` cria um `bin/<binary_name>.ipa` assinado. Isso exige um Mac.

## Em um celular

### Tela e toque

- **A tela:** a primeira janela do FluidUI ocupa toda a tela. Seu conteúdo permanece dentro da área segura, longe do recorte, da barra de status e da barra de navegação, e o espaço ao redor usa a cor da página.
- **Toque:** tocar, arrastar e rolar funcionam como em qualquer tela sensível ao toque. Um campo recebe foco quando o dedo é levantado, e arrastar sobre ele rola o conteúdo.

### Texto e teclados

- **Texto:** um campo em foco é editado com os controles nativos da plataforma, sobre o texto desenhado pelo toolkit: o cursor de inserção, a seleção e suas alças, a lupa, o menu de edição e o teclado com suas sugestões são os do iOS ou do Android. O campo permanece acima do teclado. Campos para códigos de uso único, horários e rich text continuam usando a edição própria do toolkit.
- **Teclados, mouses e trackpads:** um teclado físico controla o conteúdo, inclusive com as setas e os atalhos. Um trackpad ou mouse move um ponteiro, fazendo com que os elementos exibam seus estados ao passar o ponteiro, e permite rolar como em um desktop.

### Área de transferência e configurações do sistema

- **Copiar e colar** usam a área de transferência do sistema, com os formatos avançados copiados pelo toolkit. Antes que um aplicativo cole algo copiado por outro, o iOS solicita a permissão da pessoa, como faz com todos os aplicativos.
- **A barra de status** usa o estilo escuro ou claro de acordo com a cor da página, a menos que o aplicativo defina seu estilo.
- **Configurações:** o conteúdo acompanha, à medida que mudam, o tema claro ou escuro, o tamanho do texto, a redução de movimento, o contraste mais alto, o idioma e a região e, no Android, o relógio de 24 horas e a cor de destaque do sistema.

### Acessibilidade e arquivos

- **VoiceOver e TalkBack** leem o conteúdo — textos, campos, botões, controles de alternância, controles deslizantes e áreas de rolagem — com seus estados, na ordem de leitura, e verbalizam seus anúncios.
- **Arquivos soltos**, como os provenientes do app Arquivos em um iPad ou do outro lado de uma tela dividida no Android, são copiados para a pasta do próprio aplicativo e fornecidos ao conteúdo como arquivos soltos.

### Ciclo de vida e limitações

- **Entrar e sair:** nada é desenhado enquanto o aplicativo está em segundo plano, e ele retoma do ponto em que estava. No Android, Voltar envia o aplicativo para segundo plano, assim como Início. Um aplicativo iOS não é encerrado.
- **Nada acontece** com o tamanho e a posição da janela, barras de título, cursores e menus, e apenas a primeira janela é exibida. Uma web view do sistema dentro de uma janela do FluidUI ainda não é exibida.
- **Nenhum servidor de agentes no iOS:** `WAILS_FLUIDUI_MCP` não é disponibilizado por um aplicativo iOS, portanto um agente não pode inspecioná-lo nem controlá-lo. Use-o no desktop com o mesmo `main.go`.

## Compartilhar um único main.go com a versão para desktop

Em um celular, `runtime.GOOS` é `"ios"` ou `"android"`. Um arquivo que deve ser compilado apenas para Mac precisa de `//go:build darwin && !ios`, porque `ios` conta como `darwin`; um arquivo destinado apenas a um desktop Linux precisa de `//go:build linux && !android`, porque `android` conta como `linux`.

### Caixas de diálogo e pastas

Uma caixa de diálogo para salvar arquivo retorna um erro em ambas as plataformas, e o Android não permite escolher uma pasta. Em vez disso, grave no armazenamento do próprio aplicativo e ofereça a opção de compartilhar o que foi criado.

Próximo: [Galeria de componentes](/experimental/fluidui/components/).
