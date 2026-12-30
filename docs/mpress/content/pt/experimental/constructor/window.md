---
title: "A janela do Constructor"
description: "Um mapa da janela do Constructor: a barra superior, os quatro estágios e seus painéis, como os painéis são encaixados e ocultados e todos os atalhos de teclado."
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

Esta página é um mapa da janela do Constructor, ao qual você pode voltar quando quiser saber onde algo fica. [Como usar o editor](/experimental/constructor/visual-editor/) apresenta essa janela com um projeto aberto.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: a Biblioteca de componentes à esquerda, a tela ao centro com a visualização e aquilo a que ela está conectada, e o Inspetor à direita" expand}

## A barra superior

A barra superior é a barra de título da janela; portanto, arraste qualquer parte vazia dela para mover a janela.

- **O menu.** No Windows e no Linux, o botão na extremidade esquerda abre o menu do aplicativo: Arquivo, Editar, Exibir e Ajuda. No macOS, essas opções ficam na barra de menus do sistema.
- **Os estágios**, no centro: Design, Código, Teste e Implantação. Um ponto colorido em um deles indica algo sobre esse estágio:
  - Design: alterações não salvas.
  - Código: vermelho quando o projeto não compila; âmbar quando há código não salvo.
  - Teste: verde enquanto o aplicativo está em execução.
  - Implantação: âmbar enquanto uma compilação ou um empacotamento está em execução.

  Um quinto estágio, **Componente**, aparece enquanto um componente está aberto. Um projeto que consiste apenas em um `constructor.json`, sem Go, tem somente o estágio Design.
- **O seletor de janelas**, ao lado da marca, quando o projeto tem mais de uma janela.
- **À direita**, da esquerda para a direita:
  - **Executar**, que se transforma em **Parar** enquanto o aplicativo está em execução.
  - **Depurar**, quando nada estiver em execução, exceto em Implantar.
  - **Reiniciar do zero**, enquanto o aplicativo estiver em execução, exceto em Implantar, que o interrompe e o inicia novamente com o estado limpo.
  - Em Teste, **Mostrar aplicativo**, que traz para a frente a janela do aplicativo em execução.
  - **Salvar tudo**, que fica esmaecido quando não há nada para salvar.
  - **Aparência**: Sistema, Claro ou Escuro.
  - **Mais** (**⋯**): Projeto…, Configurações…, Tela inicial…, Redefinir layout, os tutoriais e Novidades.

Cada estágio mostra uma dica quando você chega a ele, como "Arraste componentes para a janela · Clique duas vezes no texto para alterá-lo · Clique com o botão direito para ver mais" no estágio Design.

## Os estágios e seus painéis

| Estágio | Painéis | Finalidade |
| --- | --- | --- |
| **Design** | Biblioteca, Tela, Inspetor | Organizar visualizações. Arraste itens da Biblioteca, selecione-os na tela e altere-os no Inspetor |
| **Código** | Arquivos, Editor, Problemas | Go. Durante a depuração, os painéis do depurador e o Console se juntam a Problemas |
| **Teste** | Console, Linha do tempo, Estado | O aplicativo em execução: sua saída, o que ele fez e suas propriedades atuais |
| **Implantação** | Implantação, Pipeline, Console; Alvos substitui os dois últimos enquanto está aberto | Nomear, compilar, empacotar e assinar o aplicativo |
| **Componente** | Biblioteca, Tela, Componente, Inspetor | Um componente isolado |

### O conteúdo de cada painel

O conteúdo de cada painel:

- **Biblioteca**: os componentes que podem ser arrastados para a tela, com uma caixa de pesquisa e **Novo componente…**. O menu suspenso alterna para **Camadas**, a árvore da página.
- **Tela**: a visualização, com as opções de desfazer, refazer, zoom e **Pré-visualização**, que permite experimentar a interface como ela funcionará. **Conexões** mostra a que cada controle está conectado em Go. Clique com o botão direito em um controle para acessar Recortar, Copiar, Colar, Duplicar, Mover para antes, Mover para depois, Excluir e **Criar componente…**.
- **Inspetor**: **Propriedades**, **Estilo** e **Movimento** do controle selecionado, a guia **Projeto** para a aparência e o tema, e **Histórico**.
- **Arquivos**: os arquivos do projeto. Clique duas vezes em um deles para abri-lo no Editor. O menu suspenso alterna para **Projeto**.
- **Editor**: arquivos Go em guias, com preenchimento automático e pesquisa.
- **Problemas**: uma tabela do que não compila, com o arquivo e a linha de cada problema; pressionar uma linha abre o item correspondente.
- **Console**: a saída de Executar, Compilar e Empacotar, com **Limpar** e **Copiar**. Avisos inofensivos do GTK e do GLib ficam recolhidos atrás de um botão.
- **Linha do tempo** e **Estado**: consulte [Testar e depurar](/experimental/constructor/test/).
- **Threads e variáveis**, **Goroutines** e **Pontos de interrupção**: painéis do depurador, também descritos em [Testar e depurar](/experimental/constructor/test/).
- **Implantação**, **Pipeline** e **Alvos**: consulte [Compilar, empacotar e assinar](/experimental/constructor/deploy/).

## Organizar os painéis

Cada estágio mantém sua própria disposição, e um projeto é aberto no estágio em que você o deixou.

- Arraste uma guia para movê-la para outro grupo ou para a borda de um grupo a fim de dividi-lo.
- O botão **×** de uma guia a fecha. O botão da lista de guias do grupo, **Reabrir uma guia…**, lista as guias abertas e restaura as que foram fechadas.
- O menu de um grupo permite torná-lo flutuante, maximizá-lo (Ctrl+Shift+Enter; ⌘⇧Enter no macOS) ou defini-lo como **Ocultar automaticamente**, para que ele se recolha em uma faixa até ser necessário. A tecla Escape oculta uma faixa expandida e sai de um grupo maximizado.
- **Redefinir layout**, no menu Mais, restaura a disposição original do estágio atual.

## Onde o Constructor armazena os itens

O Constructor armazena o que pertence a você, e não a um projeto, em uma pasta própria. Nela:

- `settings.json` contém suas configurações.
- `panels.json` contém o layout de cada estágio.
- `recent-projects.json` contém a lista da tela inicial.
- `tour.json` armazena seu progresso nos tutoriais.
- `agent-token` armazena a chave que um agente de programação usa para acessar o Constructor e que somente você pode ler.

### Locais das pastas

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor` ou, caso você a tenha definido, em `$XDG_CONFIG_HOME`.

@end

### Usar outra pasta

Defina `WAILS_CONSTRUCTOR_STATE` como uma pasta de sua escolha para usá-la no lugar da padrão, por exemplo, para fazer um teste sem alterar a tela inicial.

## Atalhos de teclado

@tabs{sync-key="platform"}
[macOS]
| Teclas | O que fazem |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | Design, Código, Teste, Implantação. ⌘5 abre Componente enquanto houver um aberto |
| ⌘S | Salvar tudo |
| ⌘O | Projeto… |
| ⌘, | Configurações… |
| ⌘Z, ⌘⇧Z | Desfazer, refazer. Em um campo de texto, os comandos do próprio campo |
| ⌘C, ⌘X, ⌘V | Copiar, recortar e colar componentes na tela de desenho ou em Camadas |
| ⌘D | Duplicar o componente selecionado |
| Delete | Excluir o componente selecionado |
| ⌥↑, ⌥↓ | Mover o componente selecionado para antes ou depois |
| Setas | Movê-lo na direção do elemento pai: para a esquerda e a direita em uma linha; para cima e para baixo em uma coluna |
| Manter Espaço pressionada | Deslocar a tela de desenho |
| ⌘0, ⌘⇧0 | Ajustar o zoom ao conteúdo, tamanho real |
| ⌘=, ⌘- | Aumentar o zoom, diminuir o zoom |
| ⌘F | Localizar no arquivo aberto. ⌘G e ⌘⇧G vão para a próxima correspondência e para a anterior |
| Control-Space | Solicitar sugestões de preenchimento no Editor |
| F5 | Depurar ou continuar quando estiver pausado |
| ⇧F5 | Interromper a depuração |
| F6 | Pausar |
| F9 | Adicionar um ponto de interrupção à linha do cursor em Código |
| F10, F11, ⇧F11 | Avançar sobre, entrar, sair |
| ⌘⌃F | Tela inteira |
| Escape | Cancelar uma operação de arrastar, redimensionar ou editar, ou uma lista de sugestões de preenchimento |

[Windows]
| Teclas | O que fazem |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Design, Código, Teste, Implantação. Ctrl+5 abre Componente enquanto houver um aberto |
| Ctrl+S | Salvar tudo |
| Ctrl+O | Projeto… |
| Ctrl+, | Configurações… |
| Ctrl+Z, Ctrl+Shift+Z ou Ctrl+Y | Desfazer, refazer. Em um campo de texto, os comandos do próprio campo |
| Ctrl+C, Ctrl+X, Ctrl+V | Copiar, recortar e colar componentes na tela de desenho ou em Camadas |
| Ctrl+D | Duplicar o componente selecionado |
| Delete ou Backspace | Excluir o componente selecionado |
| Alt+Up, Alt+Down | Mover o componente selecionado para antes ou depois |
| Setas | Movê-lo na direção do elemento pai: para a esquerda e a direita em uma linha; para cima e para baixo em uma coluna |
| Manter Espaço pressionada | Deslocar a tela de desenho |
| Ctrl+0, Ctrl+Shift+0 | Ajustar o zoom ao conteúdo, tamanho real |
| Ctrl+=, Ctrl+- | Aumentar o zoom, diminuir o zoom |
| Ctrl+F | Localizar no arquivo aberto. Ctrl+G e Ctrl+Shift+G vão para a próxima correspondência e para a anterior |
| Ctrl+Space | Solicitar sugestões de preenchimento no Editor |
| F5 | Depurar ou continuar quando estiver pausado |
| Shift+F5 | Interromper a depuração |
| F6 | Pausar |
| F9 | Adicionar um ponto de interrupção à linha do cursor em Código |
| F10, F11, Shift+F11 | Avançar sobre, entrar, sair. Quando não estiver pausado, F11 ativa a tela inteira |
| Ctrl+Q | Sair |
| Escape | Cancelar uma operação de arrastar, redimensionar ou editar, ou uma lista de sugestões de preenchimento |

[Linux]
| Teclas | O que fazem |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Design, Código, Teste, Implantação. Ctrl+5 abre Componente enquanto houver um aberto |
| Ctrl+S | Salvar tudo |
| Ctrl+O | Projeto… |
| Ctrl+, | Configurações… |
| Ctrl+Z, Ctrl+Shift+Z ou Ctrl+Y | Desfazer, refazer. Em um campo de texto, os comandos do próprio campo |
| Ctrl+C, Ctrl+X, Ctrl+V | Copiar, recortar e colar componentes na tela ou em Camadas |
| Ctrl+D | Duplicar o componente selecionado |
| Delete ou Backspace | Excluir o componente selecionado |
| Alt+Up, Alt+Down | Mover o componente selecionado para uma posição anterior ou posterior |
| Teclas de seta | Movê-lo na direção do componente pai: para a esquerda e a direita em uma linha; para cima e para baixo em uma coluna |
| Manter Space pressionada | Deslocar a tela |
| Ctrl+0, Ctrl+Shift+0 | Ajustar o zoom ao conteúdo, usar o tamanho real |
| Ctrl+=, Ctrl+- | Aumentar ou diminuir o zoom |
| Ctrl+F | Localizar no arquivo aberto. Ctrl+G e Ctrl+Shift+G vão para a próxima correspondência e para a anterior, respectivamente |
| Ctrl+Space | Solicitar sugestões de preenchimento no Editor |
| F5 | Iniciar a depuração ou continuar quando estiver pausada |
| Shift+F5 | Interromper a depuração |
| F6 | Pausar |
| F9 | Adicionar um ponto de interrupção na linha do cursor, em Código |
| F10, F11, Shift+F11 | Avançar sobre, entrar ou sair. Quando não está pausado, F11 ativa a tela inteira |
| Ctrl+Q | Sair |
| Escape | Cancelar uma ação de arrastar, um redimensionamento, uma edição ou uma lista de sugestões |

@end

A seguir: [Testar e depurar](/experimental/constructor/test/).
