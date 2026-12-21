---
title: "Como usar o editor"
description: "Design, Code, Test e Deploy: as etapas do Constructor e a Timeline que mostra o que um aplicativo em execução fez."
slug: "experimental/constructor/visual-editor"
sourcePath: "experimental/constructor/visual-editor.md"
---

O Constructor tem quatro etapas na parte superior da janela. Cada uma mostra os painéis referentes a uma parte do trabalho. **Run** está disponível em todas elas, e **Debug**, em todas, exceto Deploy.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: a Library de componentes à esquerda, a tela ao centro com a visualização e os elementos aos quais ela está conectada, e o Inspector à direita" expand}

**Design** é a tela de design. Arraste componentes da Library à esquerda para a janela, selecione um deles para alterá-lo no Inspector à direita e ative **Connections** para ver a que cada controle está conectado no seu código Go.

@image{light="/assets/constructor/code-light.webp" dark="/assets/constructor/code-dark.webp" alt="Code: os arquivos do projeto à esquerda e um arquivo Go aberto no editor" expand}

**Code** é o espaço de trabalho para Go: os arquivos do projeto, um editor com abas e o painel Problems, uma tabela com o que não compila; ao pressionar uma linha, o editor abre a linha correspondente no arquivo.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: a Timeline de um aplicativo em execução, com um clique em Save selecionado e a ação, a alteração de propriedade e o controle resultantes" expand}

**Test** contém o Console e a Timeline do aplicativo em execução: cada clique, ação e alteração de propriedade em um eixo de tempo e, para o item selecionado, o que ele era, onde está seu código e o que levou a quê. [Depurar com a Timeline](#depurar-com-a-timeline) explica como isso funciona.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: a identidade do aplicativo e o que Package gera à esquerda, com Build e Package na parte inferior; à direita, o Pipeline, desde as visualizações, passando pela compilação, até cada pacote Linux" expand}

**Deploy** contém o nome, o identificador, a versão e o ícone do aplicativo, o que Package gera e, na parte inferior desse painel, **Build** e **Package**. O Pipeline acompanha cada etapa durante sua execução.

## Alterar a visualização

O Constructor ainda está aberto na sua visualização. Se você o fechou, execute o seguinte na pasta do projeto:

```sh
wails3 constructor
```

Arraste um Divider da Library para a janela, altere algo no Inspector e pressione **Save all**. O aplicativo em execução acompanha a alteração. O Constructor grava o arquivo em sua própria ordem organizada, portanto ele terá uma aparência diferente do que você digitou, e incorpora as alterações feitas por outras ferramentas enquanto está aberto. Ao fechá-lo com trabalho não salvo, ele pede confirmação primeiro; se o arquivo tiver sido alterado externamente, Save all permitirá escolher qual versão manter.

@image{light="/assets/constructor/inspector-style-light.webp" dark="/assets/constructor/inspector-style-dark.webp" alt="O botão Save selecionado na tela e sua aba Style no Inspector: preenchimento, tamanho, espaçamento interno, espaçamento e borda" expand}

### Quando as alterações são salvas

O que você altera na tela permanece nela até usar Save all: uma alteração em uma vinculação ou na aparência modifica o design; o arquivo e o aplicativo em execução acompanham a alteração quando você pressiona esse botão. Run e Build salvam primeiro. A exceção é adicionar uma nova propriedade ou ação pelo menu de um controle, pois isso grava código Go e, portanto, também salva imediatamente a visualização.

### Editar o código Go por trás de um controle

Para trabalhar no próprio código Go, clique com o botão direito em um controle ou na página e escolha **Edit code** para uma ação ou **Edit file** para o arquivo inteiro; ele será aberto no espaço de trabalho **Code**. Save all recompila um aplicativo em execução e compila o projeto inteiro, incluindo `main.go`, portanto informa se uma alteração causar uma falha em outro lugar. Mesmo um arquivo que não possa ser analisado sintaticamente é salvo, para que você possa terminar a correção depois. O texto não salvo gera um único aviso: use Save all ou pressione novamente o que você havia pressionado para descartá-lo. Ao salvar, o bloco de importações é mantido como você o digitou, a menos que seja necessário adicionar ou remover uma importação.

### Conectar um controle sem JSON

Selecione o botão Save e abra Properties no Inspector. **Events** mostra que `click` executa `preferences.save`, e **Bindings** conecta propriedades ao estado em Go, permitindo conectar uma interface sem mexer no JSON.

## Depurar com a Timeline

Run registra o que o aplicativo faz, e o Console informa isso. Abra a aba **Timeline** ao lado dele e use o aplicativo; cada clique, ação e alteração de propriedade aparecerá em um eixo de tempo, nas linhas Events, Actions e Properties. A linha Run marca onde o aplicativo foi iniciado, e uma recompilação adiciona uma segunda execução depois da primeira. As duas abas ficam no espaço de trabalho **Test**.

### Ler a Timeline

Use a rolagem para aplicar zoom, arraste para percorrer e pressione **Fit** para ver tudo. Uma ação é representada por uma barra cuja extensão corresponde à sua duração; ela fica vermelha em caso de falha, e uma ação ainda em execução aparece apenas como contorno. Clique em um registro, arraste pela régua para percorrer a gravação ou use as teclas de seta, Home e End. **Pause** retém novos registros até que você retome. Filtre por tipo ou pelo nome de um controle, uma ação ou uma propriedade.

### Inspecionar um registro

O registro selecionado mostra o que foi enviado, o que foi retornado, quanto tempo levou, o erro, se houve algum, e o arquivo e a linha de uma ação. **Show on canvas** seleciona o controle, e **Open code** abre o método da ação. Ao lado, há um grafo que mostra o que levou ao registro e o que resultou dele. Clique em um nó para selecionar esse registro. Uma linha contínua representa uma causa conhecida pelo toolkit, e **certain** indica que um controle gravou uma propriedade por meio de uma vinculação bidirecional. Uma linha tracejada marcada como **during** significa apenas que uma propriedade mudou enquanto essa ação estava em execução. Go não consegue informar qual goroutine a alterou, portanto pode ser uma coincidência; as linhas pontilhadas marcadas como **also** representam tudo mais que estava em execução. Uma alteração **background** não tem linha, pois nada estava em execução.

### Valores em um registro

**State** lista os valores das propriedades no registro selecionado, portanto percorrer a gravação mostra como eles mudaram. Esses valores vêm da gravação. Uma propriedade passa a ser listada depois de mudar, e o valor que tinha anteriormente vem de sua primeira alteração. Valores maiores que 1 KiB são truncados, e somente os 10,000 registros mais recentes são mantidos.

### Salvar e abrir rastreamentos

**Save trace…** grava em um arquivo o que o painel contém, e **Open trace…** exibe esse tipo de arquivo sem que nada esteja em execução, permitindo que alguém que esteja testando seu aplicativo envie um arquivo a você. Um rastreamento salvo contém dados reais do aplicativo. Os campos de senha e tudo que estiver vinculado a eles nunca são registrados e aparecem como ocultados. Uma compilação de produção não pode gravar, e a Timeline acompanha apenas o que foi iniciado por Run.

### O que a Timeline não faz

A Timeline não executa nada novamente. Para realmente voltar no tempo, seria necessário que cada ação fosse uma função pura das entradas registradas ou que o mundo externo com o qual ela interage também fosse registrado; atualmente, somente os argumentos `fluidui.With` e os erros retornados são capturados, com truncamento em 1 KiB. Também seria necessário restaurar a árvore de widgets em um registro e ter uma gravação completa, em vez de apenas os 10,000 registros mais recentes.

Um agente obtém os mesmos registros pela ferramenta `view_trace`. Consulte `AGENTS.md` do projeto.

## Recompilações na Timeline

Salvar o código Go recompila e reinicia o aplicativo, e a compilação que estava em execução transfere seu estado para a que a substitui.
[Manter o estado entre recompilações](/experimental/fluidui/rebuild-state/) explica o que é restaurado.
Cada recompilação adiciona um registro **rebuild** à linha Run; cada valor que não pôde ser restaurado também recebe um registro, com o motivo. **Restart fresh**, ao lado de Stop, inicia o aplicativo novamente sem manter nada.

## O painel State

O painel **State**, ao lado do Console e da Timeline, lista as propriedades nomeadas do aplicativo em execução, com o tipo Go e o valor de cada uma. Para alterar uma delas enquanto o aplicativo estiver em execução, digite um novo valor e pressione Enter ou **Set**. O valor é escrito como JSON: `"Ada"` com as aspas para uma string, `5` para um número e `true` para um bool. O aplicativo o recebe como se um controle o tivesse alterado, portanto tudo que estiver vinculado a ele acompanha a alteração. Na Timeline, a causa da alteração é um registro **set from outside** na linha Events.

### Valores recusados e segredos

Um valor do tipo incorreto é recusado, e o motivo aparece abaixo da respectiva linha. Um segredo é exibido como
secreto e não pode ser alterado.

### Valores em um ponto de interrupção

Em um ponto de interrupção, a aplicação não pode responder; por isso, o painel mostra os valores anteriores
à interrupção, e uma edição aguarda, marcada como pendente, até você continuar ou avançar uma etapa. Ao salvar o código Go enquanto
a aplicação está parada, primeiro ela pode ser executada, com os pontos de interrupção desativados, para que possa transferir
seu estado. Os pontos de interrupção são restaurados na aplicação recompilada.

Próximo: [Ver arquivos](/experimental/constructor/views/).
