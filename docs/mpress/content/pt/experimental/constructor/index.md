---
title: "Constructor"
description: "Organize visualmente as views com o Constructor, conecte-as ao Go e compile e empacote o aplicativo com o toolkit FluidUI."
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="Experimental"}
O Constructor é um recurso experimental que precisa ser habilitado. Primeiro, [ative-o](/experimental/fluidui/#turn-it-on) e esteja preparado para mudanças nos formatos de arquivo entre versões.

@end

O Constructor é o editor visual de views: telas descritas em arquivos JSON simples, compostas pelos mesmos widgets usados em aplicativos [FluidUI](/experimental/fluidui/) escritos em Go.
Ele é executado no macOS, Windows e Linux, pois usa o Go, o gopls e um depurador instalados no seu computador. Os aplicativos que ele cria também podem ser executados em [celulares e tablets](/experimental/fluidui/mobile/).

Antes de começar, siga as instruções em [Ative-o](/experimental/fluidui/#turn-it-on) na página do FluidUI. Esta página pressupõe que você tenha ao lado o projeto `hello` de [Criar um aplicativo](/experimental/fluidui/#create-an-application); os [comandos](/experimental/constructor/commands/) e [o que esperar](/experimental/fluidui/what-to-expect/) descritos lá também se aplicam aqui.

## Abrir o Constructor

O Constructor é um editor visual de views, os arquivos JSON descritos em [Arquivos de view](/experimental/constructor/views/). Ele permite organizar rapidamente uma tela usando o mesmo toolkit e os mesmos widgets do seu código Go. Ele não edita interfaces criadas em Go, portanto não há nada para abrir em `hello`, e ele informa isso.

### O que é necessário para compilar

O Constructor é um aplicativo Wails, compilado na sua máquina na primeira execução. Se faltar algo necessário, ele informará.

@tabs{sync-key="platform"}
[macOS]
Ele requer as Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Ele não requer mais nada, nem mesmo um compilador.

[Linux]
Ele não requer compilador e precisa somente do GTK 4, não do WebKitGTK.

@end

### Iniciar o Constructor

Saia de `hello` e inicie o Constructor:

```sh
cd ..
wails3 constructor
```

Se `wails3` exibir a lista de comandos, uma versão mais antiga de `wails3` aparece primeiro no seu `PATH`. `wails3 version` indica qual versão é executada, e `which -a wails3` (`where.exe wails3` no PowerShell) lista todas as cópias.

### A tela inicial

Na primeira vez, o Constructor é compilado, o que leva um minuto. Em seguida, a tela inicial é aberta. Na primeira vez, ela mostra os tutoriais e, abaixo deles, os modelos, cada um com uma imagem de sua janela. Quando você já tiver projetos, eles aparecerão primeiro, com os modelos ao lado.

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="A tela inicial na primeira vez: uma mensagem de boas-vindas, os seis tutoriais e os modelos exibidos como imagens de suas janelas" expand}

Os modelos são organizados em três abas: **Iniciais**, usados como ponto de partida, **Layouts** e **Exemplos**.

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="A tela inicial com a aba Exemplos aberta e uma imagem da janela de cada exemplo" expand}

### Criar um projeto

Escolha **Configurações**, dê ao projeto o nome `prefs` e pressione **Criar projeto**. Antes de confirmar, você pode ver o caminho que será usado e escolher uma aparência: a caixa de diálogo mostra o modelo com a aparência escolhida. O projeto é criado com um repositório Git e um primeiro commit e é aberto imediatamente no Constructor.

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="A caixa de diálogo Novo projeto: uma imagem do modelo com a aparência escolhida, ao lado de um nome, da pasta de destino, do modelo, da aparência e de um repositório Git" expand}

### Executar o aplicativo

Você não precisa de um terminal para executá-lo. Pressione **Executar** na barra de ferramentas do Constructor.

Uma janela chamada Preferências é aberta atrás do Constructor, para que você continue onde está trabalhando.
Alterne para **Teste** e pressione **Mostrar aplicativo** para trazê-la para a frente. A primeira compilação demora um pouco mais. Deixe-a
em execução durante o restante do tutorial. Se o código não for compilado, o erro aparecerá
no Console com um botão que abre o arquivo nessa linha no espaço de trabalho Código do Constructor;
o aplicativo permanecerá aberto e será recompilado quando você corrigir o erro. Fechar a janela encerra a execução.

### Posição e tamanho da janela

A cada execução após a primeira, inclusive com `wails3 dev` em um terminal, a janela volta à posição e ao tamanho em que você a deixou. Uma recompilação faz o mesmo, e a janela só recebe o foco se já o tinha. Na primeira execução de `wails3 dev` em um terminal, a janela é aberta à frente, como ocorre com qualquer aplicativo. Altere a **Largura** ou a **Altura** de uma janela na aba Projeto; assim que o aplicativo tiver esse tamanho, ele terá precedência: o estado salvo mantém somente o tamanho definido ao arrastar.

### O que o Constructor pode fazer

Veja o que o Constructor pode fazer por você:

| No Constructor | O que faz |
| --- | --- |
| **Executar** e **Parar** | Salva tudo e inicia o aplicativo com recarregamento automático, ou o interrompe. Equivale a `wails3 dev`. Uma recompilação preserva o que o aplicativo mantinha. Consulte [Preservar o estado após uma recompilação](/experimental/fluidui/rebuild-state/) |
| **Reiniciar sem preservar o estado** | Enquanto o aplicativo está em execução, interrompe-o e o inicia novamente sem preservar nada |
| **Compilar** | Cria o aplicativo em `bin/`. Equivale a `wails3 build` |
| **Empacotar** | Cria o que você entrega a alguém e lista cada item com **Abrir** e **Mostrar**. Equivale a `wails3 package` |
| **Mostrar aplicativo** | Enquanto o aplicativo está em execução, traz a janela dele para a frente. Se o Windows recusar, o status informará isso e o botão na barra de tarefas piscará |
| **Código** | O espaço de trabalho para Go: um editor e uma lista que dá acesso a todos os arquivos Go do projeto, incluindo `main.go` |
| **Console** | A saída do aplicativo em execução, seus logs e os erros de compilação. **Abrir aplicativo compilado** executa o que Compilar ou Empacotar criou, e **Mostrar** seleciona o item em um gerenciador de arquivos |
| **Linha do tempo** | O que o aplicativo em execução fez e por quê: eventos, ações e alterações de propriedades em um eixo de tempo. Consulte [Depurar com a Linha do tempo](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **Estado** | As propriedades nomeadas do aplicativo em execução e seus valores. Digite um novo valor e pressione Enter para alterar uma delas durante a execução. Consulte [O painel Estado](/experimental/constructor/visual-editor/#the-state-panel) |
| **Visualização** | Experimente a interface na tela de desenho em vez de editá-la. Seu código Go só é executado depois que você pressiona **Executar** |
| **Implantar** | O nome, a versão, o identificador e o ícone do aplicativo, o que Empacotar cria e um **Pipeline** que acompanha Compilar e Empacotar passo a passo. Clique em uma etapa concluída para mostrar o que ela criou ou em uma etapa com falha para ver o Console. Faça o gesto de pinça ou use Ctrl e a rolagem para aplicar zoom |
| A aba **Projeto** no Inspetor | A aparência, o título e o tamanho da janela e novas views, componentes e temas. Quando um tema do projeto é escolhido como aparência, sua cor primária, seu plano de fundo e o raio dos cantos são editados aqui, gravados no arquivo de tema e exibidos na tela de desenho à medida que você os altera |
| Clique com o botão direito em um componente do projeto na Biblioteca | **Edite**, **Clone…** ou **Exclua…** o componente. Antes de excluir, a opção Excluir informa o que fará, e Desfazer, em Design, restaura o componente. O botão de informações em uma linha mostra a prévia do componente, também com as opções Editar e Excluir |
| Clique com o botão direito em um controle, na tela ou em Camadas | Conecte-o sem mexer no JSON: **Ao clicar…** seleciona ou cria uma ação, e **Vincular texto…** seleciona ou cria uma propriedade. O mesmo menu contém **Editar código**, **Ir para a definição** e **Criar componente…**. Essa última opção coloca um novo componente no lugar do controle, usando o texto dele como propriedades e mantendo seus eventos e vínculos conectados. Desfazer restaura o controle, e o componente permanece na Biblioteca |
| **Editar código** | Abra o código Go de uma ação no espaço de trabalho **Código**. Ele é salvo em `views/`, e o Constructor informa se a compilação foi bem-sucedida |

Use Executar ou `wails3 dev`, mas não ambos, pois um projeto só pode ser executado uma vez. Se `wails3 dev` já estiver executando o projeto, Executar informará isso e oferecerá a opção de interrompê-lo; uma segunda execução de `wails3 dev` se recusará a iniciar. Ao fechar o Constructor, ele interrompe o que iniciou, após pedir confirmação.

### Faça o mesmo pelo terminal

Tudo o que o Constructor faz também pode ser feito pela linha de comando. Nos bastidores, a tela inicial executou:

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

Use esse comando diretamente, se preferir, ou em um script. `wails3 init -l` lista os modelos: `fluid-views` corresponde a Configurações, `views-blank` é uma página com uma propriedade Go e uma ação, e `fluid-starter` corresponde a Go em branco. Em uma pasta que contém um projeto, `wails3 constructor` o abre, assim como `wails3 edit`. Para abrir a tela inicial, adicione `--start` e forneça um caminho para começar um Novo projeto nela.

### Projetos de exemplo

A guia **Exemplos** da tela inicial contém seis pequenos aplicativos concluídos, cada um com dados de exemplo e um README que indica o que observar. No terminal, eles são modelos como quaisquer outros:

| Modelo | O que é | O que demonstra |
| --- | --- | --- |
| `demo-notes` | Aplicativo de notas com pesquisa, editor e opção Salvar | Listas, texto, um componente personalizado e gravação em disco |
| `demo-tasks` | Um quadro de tarefas com três colunas | Arrastar e soltar, reordenação, uma caixa de diálogo com formulário e Go dentro de uma visualização |
| `demo-dashboard` | Um painel de vendas com números atualizados em tempo real | Gráficos vinculados ao Go, uma goroutine que alimenta propriedades e um elemento personalizado |
| `demo-chat` | Um chat que responde com base em um guia de aves incluído no aplicativo | Uma conversa que acompanha o próprio crescimento, transmissão de texto e movimento |
| `demo-gallery` | Uma galeria de imagens com favoritos | Imagens, uma grade virtual, um painel de detalhes e uma caixa de diálogo em tamanho completo |
| `demo-settings` | Configurações com aparências atualizadas em tempo real, modos claro e escuro e cores de destaque | Formulários validados, arquivos de tema e gravação em disco |

### Go em branco e layouts

**Go em branco**, em **Projetos iniciais**, é o projeto de [Criar um aplicativo](/experimental/fluidui/#create-an-application). O Constructor cria o projeto, permanece na tela inicial e indica o próximo passo, pois não há visualizações para desenhar.

A guia **Layouts** contém mais seis projetos escritos em Go, cada um com a estrutura de um tipo comum de aplicativo já organizada: uma barra lateral translúcida, um aplicativo da bandeja, uma barra de navegação sobre uma barra lateral, uma lista ao lado dos respectivos detalhes, uma configuração passo a passo e um inicializador de comandos. Escolha um deles, e o Constructor o criará da mesma forma que cria o Go em branco. [Começar com um layout](/experimental/fluidui/#start-from-a-layout) explica o que é cada um.

## Novidades

Na primeira vez que você iniciar o Constructor após uma atualização, a janela **Novidades do FluidUI** listará o que mudou. Ela é exibida uma vez para cada conjunto de notas. Para consultá-la novamente, selecione **Ajuda**, **Novidades do FluidUI**.

## Próximos passos

1. [Usar o editor](/experimental/constructor/visual-editor/): as quatro etapas, como alterar uma visualização enquanto o aplicativo está em execução e a Linha do tempo.
2. [A janela do Constructor](/experimental/constructor/window/): todos os painéis, onde os elementos são armazenados e os atalhos de teclado.
3. [Arquivos de visualização](/experimental/constructor/views/): o que é uma visualização e como editá-la manualmente.
4. [Conectar visualizações ao Go](/experimental/constructor/go/): propriedades, ações, formulários, listas e dados, além da combinação de Go com visualizações.
5. [Um aplicativo de notas criado a partir de um arquivo de dados](/experimental/constructor/notes-app/).
6. Seus próprios [componentes e temas](/experimental/constructor/components-themes/).
7. [Trabalhar com um agente de IA](/experimental/constructor/agents/).
8. [Testar e depurar](/experimental/constructor/test/): Executar, o Console, pontos de interrupção e execução passo a passo.
9. [Compilar, empacotar e assinar](/experimental/constructor/deploy/): a identidade do aplicativo, pacotes para cada sistema, assinatura e o Pipeline.
10. [Planos de fundo, importação do shadcn, movimento, janelas e builds](/experimental/constructor/more/): planos de fundo, shadcn/ui, movimento, mais janelas e compilação.
11. [Configurações, tutoriais e a tela inicial](/experimental/constructor/settings/).

## Conte-nos o que você descobrir

O Constructor é um experimento, por isso queremos saber como foi sua experiência. Publique na [categoria Experiments do GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Informe o que você tentou fazer, o que aconteceu e qual é a sua plataforma. Capturas de tela ajudam. Queremos saber especialmente em que ponto este guia deixou de funcionar e o que você tentou criar, mas não conseguiu.
