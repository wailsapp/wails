---
title: "Compilar, empacotar e assinar"
description: "Dê um nome ao aplicativo, escolha o que o Package cria para cada sistema, assine-o e acompanhe a compilação no Pipeline, a partir do estágio Deploy do Constructor."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

O estágio **Implantar** transforma seu projeto em algo que pode ser entregue a alguém. O painel à esquerda informa o nome do aplicativo e o que deve ser gerado. **Compilar** e **Empacotar** ficam na parte inferior, e o **Pipeline** à direita acompanha cada etapa durante a execução.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: à esquerda, a identidade do aplicativo e o que o Package cria, com Build e Package na parte inferior; à direita, o Pipeline, desde as visualizações, passando pela compilação, até cada pacote Linux" expand}

## Dê um nome

Na parte superior do painel Deploy fica a identidade do aplicativo: **Nome do produto**, **Empresa**, **ID do aplicativo**, **Versão** e, em **Detalhes**, uma **Descrição**. Cada item é salvo em `wails.yaml`, sob `project:`, quando você sai do campo. Renomear o produto também renomeia qualquer janela cujo título seja o nome anterior.

O ícone é uma única imagem para todos os sistemas: um PNG ou JPEG quadrado, de preferência com 1024 × 1024, armazenado como `build/appicon.png`. Pressione **Alterar…** para escolher outro. Uma imagem que não seja quadrada é recusada, e uma imagem pequena é aceita com um aviso de que ficará sem nitidez.

## Build e Package

- **Build** é `wails3 build`: cria o aplicativo para este computador, sem empacotá-lo.
- **Package** é `wails3 package`: cria o aplicativo e os pacotes escolhidos em **O Package cria**.

O Console mostra a saída dessas operações, e seu cabeçalho exibe "Compilado" ou "Empacotado" quando elas terminam, com **Mostrar** para exibir o resultado no gerenciador de arquivos e **Abrir aplicativo compilado** para iniciá-lo. Se algo falhar, o cabeçalho informará o motivo, a etapa que falhou ficará vermelha no Pipeline e as etapas posteriores exibirão "Bloqueado".

## Escolha o que o Package cria

**O Package cria** lista o que este computador pode criar. O próprio aplicativo é sempre criado. Cada pacote tem um seletor, e o botão **>** ao lado abre suas configurações.

@tabs{sync-key="platform"}
[macOS]
- **Imagem de disco** (`.dmg`), a janela da qual alguém arrasta seu aplicativo para Aplicativos. Ativada por padrão.

[Windows]
- **Instalador** (`.exe`), um instalador NSIS. Ativado por padrão. O instalador padrão é criado em Go; portanto, o próprio NSIS só é necessário para usar um script próprio, definições ou um idioma diferente do inglês.
- **MSIX**.

[Linux]
- **Debian e Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) e **Void** (`.xbps`), que solicitam GTK e WebKitGTK ao sistema.
- **AppImage**, que inclui essas dependências. Ativado por padrão.

@end

Suas escolhas são salvas em `wails.yaml`, como `formats:` em cada sistema. Quando a ferramenta de um pacote está ausente, um botão de aviso, como **Requer NSIS**, aparece ao lado do seletor correspondente.

A seção **Outros destinos**, abaixo, lista os demais sistemas e quantos pacotes cada um cria. Escolha um deles para definir o que será criado e empacotar para esse sistema a partir daqui, quando este computador for capaz de fazer isso. **Ferramentas** informa o que é necessário para compilar para outro sistema, como Docker ou Podman.

## Assine

Ative **Assinar** para assinar o que o Package cria, permitindo que seja aberto no computador de outra pessoa sem um aviso. Ao lado, uma observação informa o alcance da assinatura, como "Assinado e autenticado em cartório" ou "Não assinado". Para assinar, primeiro é preciso configurar algo:

@tabs{sync-key="platform"}
[macOS]
Uma **Identidade de assinatura** ou um **Arquivo de certificado** (`.p12`), em **Assinatura** nas configurações do macOS. Sem nenhum dos dois, o aplicativo é assinado ad hoc, apenas para este Mac. Com um **Perfil do Keychain** de `xcrun notarytool store-credentials`, ou uma chave de API do App Store Connect, seu ID e o ID do emissor, o Package também autentica o aplicativo em cartório.

[Windows]
Um **Arquivo de certificado** (`.pfx`) ou uma **Impressão digital do certificado**, em **Assinatura** nas configurações do Windows. Uma impressão digital requer o SignTool. O **Servidor de carimbo de data/hora** é `http://timestamp.digicert.com`, a menos que você configure outro.

[Linux]
Um **Arquivo de chave PGP**, em **Assinatura** nas configurações do Linux. AppImages e pacotes Void não são assinados; portanto, desative-os para assinar os demais.

@end

A opção Assinar grava um perfil chamado `signed` em `wails.yaml` e, quando ela está ativada, Package é `wails3 build signed`. Se `wails.yaml` já tiver um perfil com esse nome que não tenha sido gravado pela opção Assinar, renomeie-o primeiro.

## Configurações de cada sistema

O botão **>** ao lado de um pacote, ou um sistema em **Outros destinos**, abre suas configurações no painel **Destinos**, que substitui o Pipeline e o Console até ser fechado. Suas abas são **macOS**, **Windows**, **Linux**, **Padrões** e **Ferramentas**.

@tabs{sync-key="platform"}
[macOS]
- **Aplicativo**: o **macOS mínimo**.
- **Imagem de disco**: **Criar design da imagem de disco…** abre um editor para a janela. Arraste os ícones para posicioná-los e escolha um tamanho e uma cor, um gradiente ou uma imagem de fundo. As alterações são salvas em `build/darwin/dmg.json` à medida que você as faz.
- **Assinatura** e **Autenticação em cartório**, descritas acima.

[Windows]
- **Instalador**: **Instalar para** todos ou somente para a pessoa que estiver instalando, o **Idioma**, os **Atalhos**, a **Compactação**, a **Pasta de instalação**, um **Arquivo de licença** e, para um aplicativo com uma visualização Web, se o **WebView2** deve ser instalado quando estiver ausente. Um **Script do instalador** próprio substitui o padrão.
- **MSIX**: o **Publicador**, que deve corresponder ao assunto do certificado, e o **Manifesto**.
- **Assinatura**, descrita acima.

[Linux]
- **Todos os pacotes**: o **Mantenedor**, como `Name <email>`.
- As **Dependências** de cada pacote e a **Seção** de um `.deb`.
- **AppImage**: suas **Categorias**, **GTK** 3 ou 4, **Informações de atualização** e um
  **Arquivo de soma de verificação**.
- **Assinatura**, acima.

@end

Uma configuração vem de `wails.yaml` do projeto ou, caso contrário, dos seus próprios padrões ou dos valores
integrados, e o rótulo indica a origem. Repouse o ponteiro sobre uma configuração para defini-la neste
projeto, voltar ao padrão ou **Salvar como seu padrão para todos os projetos**. A guia
**Padrões** lista os seus, que são armazenados em `~/.config/wails/defaults.yaml` em todos os
sistemas ou em `$XDG_CONFIG_HOME` quando essa opção está definida.

## Ferramentas

A guia **Ferramentas** mostra o que está instalado neste computador. Go é a única ferramenta obrigatória:
as demais são necessárias apenas para os pacotes e destinos que as mencionam, como NSIS, Docker
ou Podman, Xcode ou SignTool. Uma ferramenta ausente exibe **Como instalar**, com o comando para
o seu sistema, e **Verificar novamente** faz uma nova verificação depois da instalação.

## O pipeline

O **Pipeline** apresenta as etapas de Build and Package antes da execução, com base no plano
do [Wake](/experimental/wake/), o sistema de build: as visualizações, os ícones, a compilação,
a assinatura e cada pacote. Durante a execução, cada etapa se ilumina e depois mostra quanto tempo levou
ou "Atualizado" quando nada mudou. Clique em uma etapa concluída para ver o que ela gerou ou em uma
etapa com falha para ver o motivo no Console. Arraste para navegar pelo diagrama. Use a roda do mouse, o gesto de pinça ou
Ctrl e rolagem para ajustar o zoom.

Um projeto criado antes do Wake é compilado com um Taskfile. Sua etapa Deploy funciona, mas algumas configurações ficam esmaecidas, e Sign exibe "Somente Wake". `wails3 migrate` ainda não migra esse tipo de projeto; portanto, para migrá-lo para o Wake, crie um novo projeto com `wails3 init` e copie seus `main.go`, `views/` e imagens, conforme descrito em [Limitações conhecidas](/experimental/fluidui/what-to-expect/).

Próximo: [Configurações e tutoriais](/experimental/constructor/settings/).
