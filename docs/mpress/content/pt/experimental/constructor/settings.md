---
title: "Configurações, tutoriais e a tela inicial"
description: "As configurações do Constructor, seus seis tutoriais e o que a tela inicial oferece: seus projetos recentes, os modelos e a correção de um projeto que foi movido."
slug: "experimental/constructor/settings"
sourcePath: "experimental/constructor/settings.md"
---

## Configurações

Abra **Configurações…** no menu Mais (**⋯**) ou pressione Ctrl+, (⌘, no macOS). As alterações são aplicadas imediatamente e mantidas para a próxima vez. **Restaurar padrões** restaura tudo.

| Configuração | Opções |
| --- | --- |
| **Visual** | Digital Wales, com as cores da marca Wails, ou Clássico |
| **Claro ou escuro** | Igual ao sistema, Claro ou Escuro. O botão Aparência na barra superior também define esta opção |
| **Gradientes da marca nos destaques** | Ativados ou desativados, com Digital Wales |
| **Luzes** | Até quatro luzes nos próprios controles do Constructor, começando com uma luz branca vinda de cima. Clique em uma delas para posicioná-la em uma base redonda e definir sua intensidade e cor, ou use **+** para adicionar uma luz |
| **Tamanho do texto** | Menor, Padrão, Maior ou Máximo, para todo o texto do Constructor |
| **Fonte da interface** | Inter ou outra fonte encontrada no seu computador, a partir da próxima inicialização |
| **Reduzir movimento** | Interrompe a animação dos painéis, do seletor de estágios e do progresso |
| **Tutoriais na tela inicial** | Ativados ou desativados para omiti-los |
| **Fonte** e **Tamanho da fonte** | A fonte do Editor, aplicada a partir da próxima inicialização |
| **Valores ao lado do código durante a pausa** | Ativados ou desativados |
| **Valores sob o ponteiro durante a pausa** | Ativados ou desativados |
| **Pausar em panics** | Desativado ou ativado para parar em um panic durante a depuração |
| **Mostrar as goroutines do runtime** | Desativado ou ativado para listar as goroutines do próprio Go em Goroutines |

O visual do Constructor não é o visual do seu aplicativo. O visual do aplicativo, Borealis ou Australis, é escolhido durante a criação e alterado na guia **Projeto** do Inspetor.

## Tutoriais

Seis tutoriais ensinam a usar o Constructor por meio da prática, cada um em um projeto próprio para exercícios, sem alterar nada que seja seu. Juntos, eles levam cerca de 18 minutos.

| Tutorial | O que você faz | Tempo |
| --- | --- | --- |
| **Sua primeira tela** | Adicione um botão, defina o que ele faz, deixe-o mais largo e execute seu aplicativo | 3 minutos |
| **Conectar ao Go** | Conecte um botão ao Go, escreva uma linha de código e teste-a no aplicativo | 4 minutos |
| **Veja o que seu aplicativo fez** | Execute seu aplicativo, pressione um botão nele e localize esse acionamento na Linha do tempo | 3 minutos |
| **Dê vida a ele** | Atribua uma animação de entrada a um botão e reproduza-a na tela de desenho. Não é necessário compilar | 2 minutos |
| **Crie um componente** | Crie seu próprio controle, mantenha-o na Biblioteca e use-o na página | 3 minutos |
| **Distribua o aplicativo** | Dê um nome ao aplicativo e empacote-o para outra pessoa | 3 minutos |

Inicie um tutorial pela tela inicial ou por **Ajuda** › **Tutorial: <name>** no menu. Um cartão no canto informa o que fazer em seguida e avança automaticamente quando você conclui a tarefa, independentemente de onde a tenha realizado. No cartão:

- **Voltar** retorna à etapa anterior.
- **Pular etapa** avança sem concluí-la. Em uma etapa da qual as posteriores dependem, a opção aparece como **Fazer por mim** e executa a tarefa.
- **Sair do tutorial** oculta o cartão e mantém seu progresso. Retome-o em **Continuar** na tela inicial ou em **Continuar o tutorial** no menu.

Ao terminar um tutorial, o próximo é oferecido. Você pode manter o projeto de exercícios, que fica em uma pasta chamada `Constructor tutorials` na sua pasta pessoal.

## A tela inicial

A tela inicial é aberta quando não há nenhum projeto para abrir e também pela opção **Tela inicial…** no menu Mais.

Na primeira vez, ela recebe você com **Iniciar o primeiro tutorial**, **Novo projeto…** e **Abrir pasta…**, seguidos pelos tutoriais e modelos. Depois que você tiver projetos, **Projetos recentes** aparece primeiro, com os modelos e tutoriais ao lado. Um projeto recente cuja pasta não existe mais exibe "Não encontrado", com a opção **Remover**.

Os modelos ficam em três guias: **Iniciais**, para usar como ponto de partida; **Layouts**; e **Exemplos** de aplicativos concluídos. Cada modelo mostra uma imagem de sua janela. Escolha um para abrir **Novo projeto** com esse modelo, conforme mostrado em [Abrir o Constructor](/experimental/constructor/#open-constructor).

### Ocultar os tutoriais

Se você não quiser os tutoriais, pressione **Ocultar** ao lado do título da seção. Eles serão removidos permanentemente da tela inicial, e **Desfazer** os restaura enquanto a página estiver aberta. Para vê-los novamente mais tarde, ative **Tutoriais na tela inicial** nas Configurações ou escolha **Tutoriais…** no menu. Eles continuam disponíveis no menu enquanto estão ocultos.

### Um projeto que foi movido

Um projeto criado com uma versão lançada do `wails3` requer o módulo do FluidUI como qualquer outra dependência Go, portanto pode ser movido para qualquer lugar. Já um projeto criado por um `wails3` compilado a partir de uma cópia de trabalho do Wails é compilado usando essa cópia, por meio de uma linha `replace` em seu `go.mod`. Se você mover o projeto ou a cópia de trabalho, a linha deixará de apontar para um local válido, e a abertura do projeto exibirá a tela inicial com um aviso sobre isso. **Apontar para este kit de ferramentas** reescreve a linha para a cópia de trabalho da qual o Constructor foi originado e abre o projeto. `wails3 edit
toolkit`, na pasta do projeto, faz o mesmo.

## Novidades

Na primeira inicialização após uma atualização, o Constructor mostra as novidades do FluidUI. Para vê-las novamente, escolha **Novidades** no menu Mais.
