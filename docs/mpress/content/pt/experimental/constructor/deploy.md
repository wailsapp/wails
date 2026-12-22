---
title: "Compilar, empacotar e assinar"
description: "Dê um nome ao aplicativo, escolha o que o recurso Empacotar criará para cada sistema, assine-o e acompanhe a compilação no Pipeline, a partir do estágio Implantar do Constructor."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

O estágio **Implantar** transforma seu projeto em algo que pode ser entregue a alguém. O painel à esquerda mostra o nome do aplicativo e o que será criado. **Compilar** e **Empacotar** ficam na parte inferior, e o **Pipeline** à direita acompanha cada etapa durante a execução.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Implantar: à esquerda, a identidade do aplicativo e o que Empacotar cria, com Compilar e Empacotar na parte inferior; à direita, o Pipeline, desde as visualizações, passando pela compilação, até cada pacote Linux" expand}

## Dê um nome

A parte superior do painel Implantar contém a identidade do aplicativo: **Nome do produto**, **Empresa**, **ID do aplicativo**, **Versão** e, em **Detalhes**, uma **Descrição**. Cada valor é salvo em `wails.yaml`, sob `project:`, quando você sai do campo. Renomear o produto também renomeia qualquer janela cujo título era o nome anterior.

O ícone é uma única imagem para todos os sistemas: um PNG ou JPEG quadrado, preferencialmente com 1024 × 1024, armazenado como `build/appicon.png`. Pressione **Alterar…** para escolher outro. Imagens que não sejam quadradas são recusadas; imagens pequenas são aceitas com um aviso de que ficarão pouco nítidas.

## Compilar e Empacotar

- **Compilar** corresponde a `wails3 build`: o aplicativo para este computador, sem empacotá-lo.
- **Empacotar** corresponde a `wails3 package`: o aplicativo e os pacotes selecionados em **Empacotar cria**.

O Console mostra a saída dessas operações e, ao término, seu cabeçalho exibe "Compilado" ou "Empacotado", com **Mostrar** para exibir o resultado no gerenciador de arquivos e **Abrir aplicativo compilado** para iniciá-lo. Se algo falhar, o cabeçalho informa o motivo, a etapa com falha fica vermelha no Pipeline e as etapas posteriores exibem "Bloqueada".

## Escolha o que Empacotar cria

**Empacotar cria** lista o que este computador pode criar. O próprio aplicativo é sempre criado. Cada pacote tem um seletor, e o **>** ao lado abre suas configurações.

@tabs{sync-key="platform"}
[macOS]
- **Imagem de disco** (`.dmg`), a janela da qual o usuário arrasta seu aplicativo para Aplicativos. Ativada por padrão.

[Windows]
- **Instalador** (`.exe`), um instalador NSIS. Ativado por padrão. O instalador padrão é feito em Go; portanto, o próprio NSIS só é necessário para usar um script personalizado, definições ou um idioma diferente do inglês.
- **MSIX**.

[Linux]
- **Debian e Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) e **Void** (`.xbps`), que obtêm GTK e WebKitGTK do sistema.
- **AppImage**, que inclui essas dependências. Ativado por padrão.

@end

Suas escolhas são salvas em `wails.yaml`, como `formats:` em cada sistema. Quando falta a ferramenta de um pacote, um botão de aviso, como **Requer NSIS**, aparece ao lado do seletor.

A seção **Outros destinos**, abaixo, lista os demais sistemas e quantos pacotes cada um cria. Selecione um para definir o que ele cria e empacotar para esse sistema a partir daqui, quando este computador puder fazê-lo. **Ferramentas** informa o que é necessário para compilar para outro sistema, como Docker ou Podman.

## Assine

Ative **Assinar** para assinar o que Empacotar cria, permitindo que seja aberto no computador de outra pessoa sem aviso. Ao lado, uma observação informa o alcance da assinatura, como "Assinado e notarizado" ou "Não assinado". Para assinar, primeiro é necessário configurar algo:

@tabs{sync-key="platform"}
[macOS]
Uma **Identidade de assinatura** ou um **Arquivo de certificado** (`.p12`), em **Assinatura** nas configurações do macOS. Sem um deles, o aplicativo é assinado ad hoc somente para este Mac. Com um **Perfil das Chaves** de `xcrun notarytool store-credentials`, ou uma chave da API do App Store Connect, seu ID e o ID do emissor, Empacotar também o notariza.

[Windows]
Um **Arquivo de certificado** (`.pfx`) ou uma **Impressão digital do certificado**, em **Assinatura** nas configurações do Windows. Uma impressão digital requer o SignTool. O **Servidor de carimbo de data/hora** é `http://timestamp.digicert.com`, a menos que você defina outro.

[Linux]
Um **Arquivo de chave PGP**, em **Assinatura** nas configurações do Linux. Nada assina um AppImage ou um pacote Void; portanto, desative-os para assinar os demais.

@end

Assinar grava um perfil chamado `signed` em `wails.yaml` e, quando a opção está ativada, Empacotar corresponde a `wails3 build signed`. Se `wails.yaml` já tiver um perfil com esse nome que não tenha sido gravado por Assinar, renomeie-o primeiro.

## Configurações de cada sistema

O **>** ao lado de um pacote, ou um sistema em **Outros destinos**, abre suas configurações no painel **Destinos**, que substitui o Pipeline e o Console até ser fechado. Suas abas são **macOS**, **Windows**, **Linux**, **Padrões** e **Ferramentas**.

@tabs{sync-key="platform"}
[macOS]
- **Aplicativo**: a **Versão mínima do macOS**.
- **Imagem de disco**: **Criar design da imagem de disco…** abre um editor para a janela. Arraste os ícones para posicioná-los e escolha um tamanho, uma cor de fundo, um gradiente ou uma imagem. As alterações são salvas em `build/darwin/dmg.json` à medida que você as faz.
- **Assinatura** e **Notarização**, descritas acima.

[Windows]
- **Instalador**: **Instalar para** todos ou apenas para a pessoa que está instalando, o **Idioma**, os **Atalhos**, a **Compactação**, a **Pasta de instalação**, um **Arquivo de licença** e, para um aplicativo com uma web view, se o **WebView2** deve ser instalado quando estiver ausente. Um **Script do instalador** personalizado substitui o padrão.
- **MSIX**: o **Publicador**, que deve corresponder ao titular do certificado, e o **Manifesto**.
- **Assinatura**, descrita acima.

[Linux]
- **Todos os pacotes**: o **Mantenedor**, como `Name <email>`.
- As **Dependências** de cada pacote e a **Seção** de um `.deb`.
- **AppImage**: suas **Categorias**, **GTK** 3 ou 4, **Informações de atualização** e um
  **Arquivo de soma de verificação**.
- **Assinatura**, acima.

@end

Uma configuração vem do `wails.yaml` do projeto; caso contrário, dos seus próprios padrões; ou, na falta deles,
dos valores integrados. O rótulo indica a origem. Mantenha o ponteiro sobre uma configuração para defini-la neste
projeto, voltar ao padrão ou **Salvar como seu padrão para todos os projetos**. A guia
**Padrões** lista os seus, que ficam armazenados em `~/.config/wails/defaults.yaml` em todos os
sistemas ou em `$XDG_CONFIG_HOME` quando essa opção está definida.

## Celulares e tablets

**Outros destinos** também lista iOS e Android. Escolha um deles e, se o projeto ainda não for compilado
para esse destino, **Adicionar iOS** ou **Adicionar Android** o adicionará. Isso grava apenas o destino em
`wails.yaml`: suas views e seu código Go permanecem como estão, e o Wake cria o projeto para celular
em `.wails` a cada compilação. Um projeto compilado com um Taskfile precisa primeiro migrar para
o Wake.

- **iOS** é compilado em um Mac com Xcode. No Windows ou Linux, você ainda pode adicioná-lo e configurá-lo
  e depois compilá-lo em um Mac. **Compilar para o simulador** cria um aplicativo para o Simulador do iOS e
  não exige uma conta Apple. **Empacotar para iOS** cria um `.ipa` para um dispositivo ou para a App Store
  e exige uma **Identidade de assinatura** e um **Perfil de provisionamento**.
- **Android** exige Java, o Android SDK e o Android NDK, e a guia **Ferramentas** mostra como instalar cada um. **Empacotar para Android** cria um pacote
  não assinado, que o Play Console recusa. **Empacotar e assinar** cria um pacote assinado
  e exige um **Keystore**, um **Alias da chave** e uma **Variável de senha**: o nome de uma
  variável de ambiente que contém a senha, definida antes de iniciar o Constructor.

A página de um celular informa qualquer ferramenta ausente, e o que cada compilação produz aparece no Pipeline.
[Celulares e tablets](/experimental/fluidui/mobile/) aborda as ferramentas e a execução em um
simulador, emulador ou dispositivo.

## Ferramentas

A guia **Ferramentas** informa o que está instalado neste computador. Go é a única ferramenta obrigatória:
as demais são necessárias apenas para os pacotes e destinos que as mencionam, como NSIS, Docker
ou Podman, Xcode ou SignTool. Uma ferramenta ausente apresenta **Como instalar**, com o comando para
seu sistema, e **Verificar novamente** faz uma nova verificação após a instalação.

## O Pipeline

O **Pipeline** representa as etapas de Compilar e Empacotar antes da execução, com base no plano
do [Wake](/experimental/wake/), o sistema de compilação: as views, os ícones, a compilação,
a assinatura e cada pacote. Durante a execução, cada etapa se acende e depois mostra quanto tempo levou
ou exibe "Atualizado" quando nada mudou. Clique em uma etapa concluída para ver o que ela produziu ou em uma
etapa com falha para consultar o motivo no Console. Arraste para navegar pelo Pipeline. Use a roda do mouse, o gesto de pinça ou
Ctrl+rolagem para aplicar zoom.

Um projeto criado antes do Wake é compilado com um Taskfile. Sua etapa Deploy funciona, mas algumas
configurações ficam esmaecidas, e Assinar exibe "Somente Wake". `wails3 migrate` ainda não migra automaticamente esse tipo de
projeto. Portanto, para migrá-lo para o Wake, crie um novo projeto com `wails3 init` e copie para ele
seus `main.go`, `views/` e imagens, conforme descrito em [Limitações conhecidas](/experimental/fluidui/what-to-expect/).

Próximo: [Configurações e tutoriais](/experimental/constructor/settings/).
