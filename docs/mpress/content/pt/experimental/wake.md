---
title: "Primeiros passos com o Wake"
description: "Crie seu primeiro projeto Wake, siga o assistente de criação de projetos, compile e execute o projeto e migre um projeto existente que usa Taskfile."
slug: "experimental/wake"
sourcePath: "experimental/wake.md"
---

O Wake é o sistema de compilação experimental do Wails. Um `wails.yaml` descreve seu aplicativo, o frontend, as plataformas de destino, os pacotes e as configurações de assinatura. O Wake usa essa configuração para planejar e executar compilações, armazenar em cache o trabalho que não foi alterado e informar os arquivos resultantes.

Neste tutorial, você criará um pequeno aplicativo para desktop, o configurará no navegador, o compilará para seu próprio computador e o executará no modo de desenvolvimento. Comece com um único destino local e uma compilação não assinada. Adicione a compilação cruzada e a distribuição depois que essa primeira compilação funcionar.

Já tem um aplicativo? Vá para [Migrar um projeto existente](#migrar-um-projeto-existente). Para conhecer os campos individuais e os fluxos de trabalho avançados, consulte o [guia de compilação com YAML](/experimental/yaml-builds/) e a [referência do manifesto](/reference/wails-yaml-fields/).

## O que esperar do experimento

@note{type="caution" title="Use um projeto de teste ou uma ramificação separada"}
O Wake é opcional, e sua configuração, seus comandos e seu comportamento podem mudar entre versões de prévia. Ele ainda não oferece as garantias de compatibilidade de um sistema de compilação estável. Mantenha uma revisão do projeto que você saiba que funciona e registre as versões da CLI e do framework que testar. Teste os pacotes nos sistemas de destino antes de distribuí-los.
@end

O Wake e o backend **Pure Go** são opções independentes. Ativar o Wake não ativa automaticamente o Pure Go. Esta lição usa o backend padrão; portanto, as compilações de GUI para macOS e Linux precisam das ferramentas nativas de desenvolvimento habituais.

O assistente verifica os requisitos e salva a configuração. Salvar não é compilar nem comprova que todos os destinos selecionados estejam prontos. Ferramentas ou credenciais ausentes podem ser providenciadas mais tarde, por exemplo, em um host de CI. Combinações inválidas de destino e pacote devem ser corrigidas antes de salvar.

A migração é **unidirecional**. O Wake não executa Taskfiles, não expande modelos do Task nem converte YAML de volta em Taskfiles. Projetos não migrados continuam usando o runtime legado separado do Task. Um `wails.yaml` ativo nunca recorre silenciosamente a ele.

## Antes de começar

Você precisa do Go, do Node.js com npm para o frontend inicial e das [dependências da plataforma](/getting-started/installation/#platform-specific-dependencies) para seu computador. Comece em um diretório no qual queira criar a nova pasta do projeto. Você também precisa de um navegador para usar o assistente.

As telas de criação de projetos do Wake descritas aqui estão na versão mais recente da CLI. Instale-a:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

Verifique se o diretório do executável do Go está em `PATH`; o [guia de instalação](/getting-started/installation/) explica como fazer isso. Mais adiante no tutorial, você fará a dependência Go do aplicativo apontar para a mesma versão. Para obter compilações reproduzíveis, use a mesma versão da CLI e do framework.

### Ative o Wake no terminal

No Bash ou Zsh:

```bash
export WAILS_EXP_USE_WAKE=1
```

No PowerShell:

```powershell
$env:WAILS_EXP_USE_WAKE = '1'
```

Mantenha este terminal aberto durante o restante do tutorial. Defina a variável novamente em qualquer novo terminal ou trabalho de CI que execute comandos do Wake. A **presença** dela ativa o Wake: defini-la como `false` ou como uma string vazia não o desativa. O nome antigo `WAILS_USE_WAKE` é ignorado.

## Crie o aplicativo

Execute o assistente de criação de projetos:

```sh
wails3 init -ui
```

O navegador abre um assistente de projeto. Com o Wake ativado, ele reúne as opções de código-fonte e compilação em um único fluxo. Nada é criado até você clicar no botão final **Criar projeto**. `wails3 setup` é um assistente separado para preferências globais, ferramentas e credenciais de assinatura; ele não configura o perfil do Wake deste projeto.

| Tela | O que escolher neste tutorial | O que acontece em seguida |
| --- | --- | --- |
| **Projeto — Criar um projeto Wails** | Insira `wake-demo` e clique em **Continuar**. | O projeto será criado em uma nova pasta `wake-demo` dentro do diretório exibido. |
| **Framework — Escolher um framework** | Selecione **Vanilla** e clique em **Continuar**. | Você obtém um frontend pequeno sem precisar aprender algo específico de um framework. |
| **Linguagem — Preferência de linguagem** | Selecione **JavaScript** e clique em **Continuar**. | A tela **Bindings**, exclusiva do TypeScript, é ignorada. |
| **Detalhes — Detalhes do projeto** | Use `Wake Demo` como nome do produto, `com.example.wakedemo` como identificador do pacote e `0.1.0` como versão. Clique em **Continuar**. | Seus metadados permanecem no assistente enquanto você escolhe as configurações de compilação. |

Não use **Usar padrões globais** nesta lição: essa opção ignora as escolhas de framework e linguagem. Se você escolher TypeScript em outro projeto, a tela **Bindings** permitirá escolher interfaces ou classes para os bindings de dados Go gerados.

## Escolha as configurações de compilação antes da criação

Continue na mesma janela do navegador. As capturas de tela abaixo mostram este passo a passo no Linux. O destino do host e as ferramentas necessárias serão diferentes no Windows ou no macOS.

### Aplicativo — O que você está criando?

Mantenha **Aplicativo para desktop** e escolha **Backend padrão**. Clique em **Continuar**.

![Tela Aplicativo do assistente de criação de projetos, com Aplicativo para desktop e Backend padrão selecionados.](/assets/screenshots/wake/application.png)

Esta lição cria uma GUI com um frontend web. **Pure Go (experimental)** é uma opção separada. Ela elimina a exigência de um compilador C para a compilação de desktop nas plataformas compatíveis, desde que suas dependências também sejam compiladas sem CGo. Ela não elimina as bibliotecas de runtime do destino nem todas as ferramentas de empacotamento e assinatura.

O backend é uma **configuração para todo o projeto**. Outros perfis que herdam essas configurações também usam o backend selecionado.

### Destinos — Onde o aplicativo deve ser executado?

Mantenha apenas o destino correspondente ao computador que você está usando e clique em **Continuar**. Inicialmente, o assistente seleciona o sistema operacional e a arquitetura do host.

![Tela Destinos com apenas linux/amd64 selecionado para o host usado no tutorial.](/assets/screenshots/wake/targets.png)

Os nomes dos destinos combinam um sistema operacional e uma arquitetura de CPU: por exemplo, `windows/amd64`, `darwin/arm64` para um Mac com Apple Silicon ou `linux/amd64`. `darwin` significa macOS. Selecionar outro destino solicita um executável para essa máquina; isso não torna esse executável compatível com seu computador atual.

Deixe as arquiteturas adicionais, as compilações universais para macOS e os destinos móveis para mais tarde. Você poderá adicioná-los a `wails.yaml` depois da primeira compilação local.

### Pacotes — Escolha os artefatos de lançamento

Deixe desmarcadas as caixas dos formatos de pacote e mantenha **Assinar artefatos de lançamento** desativado. Clique em **Continuar**.

![Tela Pacotes sem formatos adicionais de pacote Linux selecionados e com a assinatura desativada.](/assets/screenshots/wake/packages.png)

Sem formatos adicionais selecionados, o Wake produz a saída padrão do destino:
um executável para desktop ou um pacote de aplicativo macOS para uma GUI do macOS. Isso é
suficiente para verificar o aplicativo localmente. A seleção de formatos adiciona
saídas de distribuição, como DMG, MSIX, NSIS, DEB ou AppImage, quando compatíveis.

A assinatura é opcional para esta primeira compilação local. Uma compilação sem assinatura
bem-sucedida não significa que o aplicativo esteja pronto para distribuição pública. Para um projeto
assinado, configure credenciais reutilizáveis com `wails3 setup` antes da criação ou
configure a assinatura posteriormente em `wails.yaml`. O assistente de criação usa as
credenciais configuradas; ele não altera suas preferências globais de assinatura.

O Wake pode usar arquivos de certificado configurados fora do projeto sem copiar
chaves privadas nem senhas para `wails.yaml`. As configurações explícitas de assinatura do projeto
têm precedência. Siga as orientações de [configuração da assinatura](/getting-started/setup/)
e o [guia de empacotamento e assinatura](/experimental/yaml-builds/#package-and-sign-for-distribution)
antes de preparar uma versão pública. A assinatura para dispositivos móveis é configurada em YAML.

### Ferramentas — Ferramentas para sua compilação

Leia os requisitos das suas seleções. A lista vem do plano de compilação do Wake;
não é uma solicitação para instalar todas as ferramentas em todas as plataformas.

![Tela Ferramentas mostrando os requisitos identificados para a compilação local a partir do código-fonte no Linux.](/assets/screenshots/wake/tools.png)

Para esta lição, você precisará do Go e das ferramentas de frontend, além das ferramentas
de desenvolvimento nativas exigidas pelo backend de GUI padrão do sistema host. O Docker não é
um requisito geral. Uma compilação cruzada com CGo pode exigir um compilador e bibliotecas
do destino ou uma cadeia de ferramentas compatível baseada em contêiner.

Resolva as linhas marcadas como **Não está pronto**, **Requer configuração** ou **Atualização necessária**
antes de tentar a compilação local. Use as instruções exibidas, quando disponíveis,
ou o [guia de instalação da plataforma](/getting-started/installation/) e clique em
**Verificar requisitos novamente**. Se uma instalação tiver alterado o `PATH` do terminal,
reinicie `wails3 init -ui` em um terminal atualizado e repita suas seleções.

O assistente pode criar um projeto válido mesmo quando este computador não tem as ferramentas
ou credenciais de assinatura necessárias. Isso é útil para configurar a CI, mas, neste tutorial,
você precisa de uma compilação que possa ser executada aqui. Configurações inválidas devem ser corrigidas
antes da criação.

### Criar o projeto

Confira suas escolhas: aplicativo para desktop, backend padrão, destino correspondente ao seu sistema host
e assinatura desativada. Em **Ferramentas**, clique em **Criar projeto** e aguarde
**Escolhas do projeto aceitas**. Volte ao terminal e aguarde a CLI
terminar de criar o projeto; a confirmação no navegador apenas aceita suas escolhas.

![Tela de escolhas do projeto aceitas mostrando o caminho planejado do aplicativo e os comandos a serem usados após a criação bem-sucedida.](/assets/screenshots/wake/save.png)

O assistente cria o código-fonte e salva as escolhas de destino, pacote e assinatura
em `profiles.setup`, dentro de `wails.yaml`. Ele também define o tipo do aplicativo,
a habilitação do frontend e o backend de todo o projeto. Você pode fechar o navegador e
voltar ao terminal. Aguarde a conclusão da criação do projeto e execute:

```sh
cd wake-demo
go get github.com/wailsapp/wails/v3@latest
```

Agora você deve ter `main.go`, um módulo Go, um diretório `frontend` e um
`wails.yaml` nativo. O modelo integrado usa o Wake diretamente; não é necessário
migrar esse novo projeto. Um modelo da comunidade pode ter tarefas legadas personalizadas
e, nesse caso, exigir a revisão de migração descrita abaixo.

A tela de conclusão mostra `wails3 build setup` e `wails3 dev`. O nome do perfil
é importante: `wails3 build setup` usa as seleções que você acabou de salvar. O comando
`wails3 build` por si só não seleciona automaticamente o perfil `setup`. O nome do perfil
não significa que você precise executar `wails3 setup`.

## Compile e execute seu primeiro aplicativo

Execute o comando mostrado pelo assistente:

```sh
wails3 build setup
```

A primeira compilação instala as dependências do frontend, gera os bindings e compila
o aplicativo. Compilações posteriores podem reutilizar o trabalho que não mudou. Aguarde a mensagem **compilação
bem-sucedida** e consulte os caminhos de saída exibidos pela CLI. O diretório de saída
padrão é `bin`; uma GUI do macOS é montada em um pacote `.app`.

Inicie o modo de desenvolvimento em seu próprio computador:

```sh
wails3 dev
```

Você deverá ver a janela do aplicativo inicial. Digite seu nome e teste a
saudação. Altere o placeholder do campo de nome em `frontend/index.html` e salve
o arquivo; o frontend deverá ser atualizado. Edite a saudação em `greetservice.go`
para testar uma recompilação do Go. Ao terminar, pressione **Ctrl+C** no terminal.

O desenvolvimento é um fluxo de trabalho local no sistema host. Um perfil de lançamento pode conter vários
destinos de compilação cruzada sem alterar qual máquina pode executar a janela
de desenvolvimento. Para compilar e iniciar localmente um aplicativo de produção, use
`wails3 run`; consulte a [referência do comando run](/reference/wails-yaml-run/).

Agora você tem um projeto com código-fonte, um perfil de compilação revisado e um ciclo local
de desenvolvimento funcional. Adicione o código-fonte e `wails.yaml` ao controle de versão.
Os arquivos de trabalho `.wails/` gerados não são sua fonte de configuração.

## O que você pode fazer a seguir

| Objetivo | Compatibilidade do Wake | O que verificar primeiro |
| --- | --- | --- |
| Compilar para outro sistema desktop | Destinos Windows, macOS e Linux, incluindo ambas as arquiteturas do macOS e saída universal. | Go puro e CGo têm requisitos de compilador diferentes. Teste no sistema operacional e na arquitetura de destino. |
| Criar instaladores ou pacotes | MSIX, NSIS, aplicativo macOS/DMG, DEB, RPM, Arch, Void e AppImage. | O NSIS requer `makensis`. O AppImage requer um runtime de destino; o empacotamento cruzado de GUI também requer uma árvore de runtime do Linux fornecida. |
| Assinar uma versão | Assinatura portátil com chave exportada para Windows, macOS e DEB/RPM/Arch; os repositórios nativos de identidades continuam disponíveis. | Cada identidade, formato e sistema host tem limitações. AppImage e Void não têm um fluxo de assinatura integrado. |
| Notarizar um aplicativo macOS | Envio com chave de API da equipe e anexação do tíquete, ou um perfil do chaveiro do macOS. | Uma assinatura de Developer ID adequada e um carimbo de data e hora ainda são obrigatórios. O fato de assinaturas de teste geradas pelo Go passarem nas verificações nativas não comprova que a Apple aceitará sua versão. |
| Compilar vários programas | Um programa principal de GUI, CLI ou servidor, além de programas complementares nomeados. | Declare os pacotes e tipos dos programas complementares em YAML. O assistente não gera o código-fonte deles. |
| Empacotar arquivos compilados em outro lugar | `wails3 build setup --skip-build`. | Forneça nomes de executáveis e arquiteturas correspondentes em `build.output`. Essa opção é uma escolha feita uma única vez no comando, não uma configuração permanente do perfil. |
| Adicionar automação de lançamento | Perfis nomeados, hooks de ciclo de vida limitados, cache e trabalho de empacotamento em paralelo. | Use YAML literal e scripts declarados que pertençam ao projeto. Comportamentos arbitrários do Taskfile não são um mecanismo de extensão do Wake. |

Edite `profiles.setup`, outros perfis nomeados e configurações avançadas em
`wails.yaml`. Use `wails3 setup` para alterar preferências e credenciais compartilhadas.
Use o
[guia de compilação com YAML](/experimental/yaml-builds/) para ver exemplos completos e os requisitos
dos pacotes. Aplicativos de GUI ainda precisam das bibliotecas de sistema do destino;
o Go puro não os transforma em aplicativos completamente estáticos.

iOS e Android exigem seus respectivos SDKs de plataforma e CGo e estão fora do escopo desta primeira
lição sobre desktop. O assistente não torna as compilações para dispositivos móveis
portáteis entre sistemas host arbitrários.

## Migrar um projeto existente

Trabalhe em uma branch separada ou em uma cópia de uma árvore de trabalho de um projeto **Wails v3**. Esta é uma
migração da configuração de compilação, não uma atualização a partir do Wails v2. Preserve o resultado
da compilação e os testes existentes para poder comparar o comportamento após a ativação.

@note{type="note" title="Comece com uma migração revisada"}
Projetos novos gerados com os modelos legados integrados atuais podem ser migrados antes que o frontend seja compilado. O Wake reconhece os seletores de tarefas padrão e o ciclo de vida de desenvolvimento desses projetos sem executar Taskfiles nem avaliar expressões personalizadas.

Tarefas personalizadas, substituições de variáveis e políticas de desenvolvimento ainda precisam ser revisadas. Se a análise não conseguir representar seu projeto, mantenha-o no sistema de build legado e informe os diagnósticos. Não remova comportamentos necessários apenas para conseguir concluir a ativação. O tutorial de criação de projetos acima não exige migração.
@end

### 1. Analise sem alterar o sistema de build ativo

Ative o Wake e use a CLI de prévia indicada no início desta página. Na raiz do projeto existente, execute:

```sh
wails3 migrate --dry-run
```

Leia as configurações compatíveis e os bloqueios informados. O analisador lê as declarações legadas, mas não executa seus comandos. A simulação não cria um manifesto ativo. Para obter diagnósticos legíveis por máquina, use `wails3 migrate --json`; use `--dry-run --json` se também quiser evitar a gravação de um rascunho.

### 2. Crie e revise a proposta inativa

```sh
wails3 migrate
```

Isso cria **`wails.migrated.yaml`**, e não `wails.yaml`. Inspecione esse arquivo junto com seus Taskfiles existentes e `build/config.yml`. Verifique os metadados do projeto, os comandos do frontend, as arquiteturas de destino, o conteúdo dos pacotes, os ativos e as configurações de assinatura. Mantenha os segredos em variáveis de ambiente ou no seu repositório de credenciais.

Tarefas integradas conhecidas podem ser mapeadas para configurações nativas. Tarefas conservadoras de ciclo de vida, sem argumentos, que chamam um script pertencente ao projeto podem se tornar ganchos. Outros comportamentos de tarefas personalizadas alcançáveis são bloqueios; o Wake não os descarta silenciosamente nem os executa por meio do Task como alternativa.

Se já houver um rascunho, a migração não substituirá as edições revisadas. Guarde uma cópia antes de substituí-lo ou gerá-lo novamente de forma deliberada. Não renomeie um rascunho bloqueado como `wails.yaml` para contornar as verificações de ativação. Reduza ou substitua o comportamento legado incompatível e execute novamente a análise antes da ativação. Se ainda não for possível representar o projeto, mantenha o sistema de build legado e informe essa lacuna.

### 3. Ative explicitamente

Depois de revisar o rascunho e resolver os bloqueios, execute:

```sh
wails3 migrate --activate --dry-run
wails3 migrate --activate
```

O primeiro comando verifica a ativação sem publicá-la. O segundo verifica novamente as declarações legadas e valida o rascunho antes de criar `wails.yaml` de forma atômica; uma ativação bem-sucedida remove o `wails.migrated.yaml` inativo. Ele não altera Taskfiles, `build/config.yml`, scripts nem ativos. A partir desse ponto, o manifesto ativo controla os builds do Wake. Os arquivos antigos não são uma segunda fonte de configuração.

Alguns projetos mais antigos já têm um `wails.yaml` contendo apenas metadados, com uma seção `info:` no nível superior. Embora não seja um manifesto nativo do Wake, esse arquivo ainda ocupa o destino da ativação. Preserve e mova deliberadamente esse arquivo legado antes da ativação; o migrador não o substituirá nem o renomeará para você.

### 4. Verifique a aplicação migrada

```sh
wails3 config check
wails3 build
wails3 dev
```

Compare o conteúdo da aplicação e dos pacotes com o build anterior, incluindo seu comportamento personalizado de lançamento. Execute os testes do projeto. Verifique explicitamente cada perfil migrado, por exemplo, `wails3 config check release` e `wails3 build release` quando o rascunho contiver um perfil `release`.

Edite os perfis migrados diretamente em `wails.yaml`. `wails3 init -ui` cria projetos; `wails3 setup` gerencia preferências globais. Nenhum deles é um editor do perfil de lançamento de um projeto existente.

### Se precisar interromper o experimento

Remover a definição de `WAILS_EXP_USE_WAKE` desativa a adesão, mas um `wails.yaml` ativo ainda impede o roteamento automático para Taskfiles. Um YAML inválido também interrompe o processo com um erro. Não há comando para reverter a migração.

Para retornar ao fluxo de trabalho antigo, restaure no controle de versão a revisão completa do projeto anterior à migração, incluindo a ausência do manifesto ativo, e use a CLI e as dependências compatíveis com ela. Antes disso, preserve todas as novas alterações no código-fonte de que precisar. Manter um branch separado para o teste facilita muito essa recuperação deliberada.

## Diagnostique um problema e envie feedback

| Sintoma | Primeira verificação |
| --- | --- |
| A criação do projeto ignora Aplicação, Destinos, Pacotes e Ferramentas | Defina `WAILS_EXP_USE_WAKE` no terminal que inicia o processo e verifique qual executável `wails3` está no `PATH`. O `wails3 setup` global sempre mantém seu fluxo de preferências. |
| Um modelo da comunidade precisa de migração | Revise a configuração legada com os comandos de migração antes da ativação. |
| Um build salvo informa que faltam ferramentas | A criação de um projeto registra a intenção. Instale os requisitos do host informados antes de compilar; a criação não instala todas as ferramentas selecionadas. |
| Um executável compilado para outra plataforma não inicia neste ambiente | Execute-o no sistema operacional e na arquitetura selecionados; use o destino do host para o desenvolvimento local. |
| O modo pré-compilado não encontra um binário | Verifique os [nomes de arquivo e caminhos dos binários pré-compilados](/experimental/yaml-builds/#use-prebuilt-desktop-executables), incluindo os subdiretórios para vários destinos. |
| Uma alteração no manifesto falha | Execute `wails3 config check` para o perfil correspondente e siga o diagnóstico do campo. O Wake não usa Taskfiles como alternativa. |

Inspecione um build antes de executá-lo com `wails3 build setup --plan --json`. `wails3 config check` valida a configuração, e `wails3 eject` grava um snapshot `wails.ejected.yaml` inativo sem alterar o manifesto ativo. Revise a saída do comando antes de compartilhá-la: caminhos do projeto e locais de credenciais podem identificar seu ambiente local.

Compartilhe seu feedback em [Discussões sobre experimentos](https://github.com/wailsapp/wails/discussions/categories/experiments) ou [registre um bug reproduzível](https://github.com/wailsapp/wails/issues). Inclua as revisões da CLI e do framework, o sistema operacional e a arquitetura do host, o destino selecionado, o comando exato, se você selecionou Pure Go e o diagnóstico relevante. Informe se a falha ocorreu durante a compilação, o empacotamento, a assinatura ou a execução da aplicação. Quando for útil, inclua um manifesto mínimo sem segredos e a saída de `wails3 doctor`.
