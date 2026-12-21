---
title: "Testar e depurar"
description: "Execute seu aplicativo pelo Constructor, consulte o Console, acompanhe o estado e depure o código Go com pontos de interrupção, execução passo a passo e valores exibidos no código."
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

A etapa **Teste** é onde seu aplicativo é executado. Pressione **Executar** em qualquer etapa, e o Constructor salva o que ainda não foi salvo, compila o aplicativo e o abre em uma janela própria. Enquanto ele está em execução, cada salvamento o recompila.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Teste: a Linha do tempo de um aplicativo em execução, com um clique em Salvar selecionado e a ação, a alteração de propriedade e o controle decorrentes dele" expand}

## Executar

Executar corresponde a `wails3 dev` na pasta do projeto. O **Console** mostra o que o aplicativo imprime, e seu cabeçalho informa o estado atual: "Iniciando…", "Em execução" ou o motivo da interrupção.

- **Parar** substitui Executar enquanto o aplicativo está em execução.
- **Reiniciar do zero** interrompe o aplicativo e o inicia novamente com o estado limpo.
- **Mostrar aplicativo**, em Teste, traz a janela dele para a frente. No Windows, o sistema pode mantê-la atrás das outras janelas e, em vez disso, piscar o botão dela na barra de tarefas.
- Um comando é executado por vez. Executar fica esmaecido durante a execução de Compilar ou Empacotar. Se você pressionar Compilar ou Empacotar enquanto o aplicativo estiver em execução, será oferecida a opção de interrompê-lo primeiro.
- Se `wails3 dev` já estiver executando o projeto em um terminal, o Console informará isso e exibirá **Parar e executar**.

Se suas alterações não forem compiladas, o aplicativo continuará executando a última compilação válida. O Console exibirá "Executando a última compilação bem-sucedida", com **Abrir arquivo** para acessar o problema; em Código, **Problemas** listará todas as linhas afetadas.

Se o aplicativo não encontrar uma GPU, como pode ocorrer em uma máquina virtual, ele será interrompido, e o Console oferecerá a opção **Usar renderização por software**.

## Ver o que aconteceu

Executar também registra o que o aplicativo faz. Ao lado do Console, a **Linha do tempo** mostra cada clique, ação e alteração de propriedade em um eixo temporal e, para o item selecionado, o que levou a ele e onde está seu código. O painel **Estado** lista as propriedades nomeadas do aplicativo e permite alterar uma delas durante a execução. Ambos são explicados em [Depurar com a Linha do tempo](/experimental/constructor/visual-editor/#debug-with-the-timeline) e [O painel Estado](/experimental/constructor/visual-editor/#the-state-panel).

O registro permanece no seu computador, e uma compilação de produção não pode registrar.

## Depurar o código Go

**Depurar** executa o aplicativo sob o [Delve](https://github.com/go-delve/delve), o depurador de Go, com uma compilação sem otimizações para que todas as variáveis possam ser lidas. Na primeira vez, se o Delve não estiver disponível, o Console oferecerá **Instalar o Delve**, que executa `go install github.com/go-delve/delve/cmd/dlv@latest`.

Para interromper a execução em determinado ponto, abra o arquivo em **Código** e clique em um número de linha, ou posicione o cursor na linha e pressione F9. Em seguida, pressione **Depurar** ou F5 e use o aplicativo até que a execução chegue a esse ponto. O Constructor muda para Código, marca a linha e abre três painéis abaixo do editor:

- **Threads e variáveis**: a goroutine interrompida, sua pilha de chamadas e suas variáveis locais e argumentos. Digite uma expressão na caixa para avaliá-la ou pressione Enter para monitorá-la.
- **Goroutines**: todas as goroutines, agrupadas por onde estão. **Mostrar as goroutines do runtime** adiciona as goroutines do próprio Go.
- **Pontos de interrupção**: cada ponto de interrupção, com uma caixa para desativá-lo e **×** para removê-lo. Selecione um para torná-lo condicional ("Interromper somente quando esta condição for verdadeira, como count > 3"), para interromper somente após determinado número de passagens ou para registrar uma mensagem e continuar.

Durante a pausa, os valores aparecem ao lado do código, e manter o ponteiro sobre um nome mostra o valor correspondente. **Configurações** permite desativar cada um desses recursos.

| Tecla | O que faz |
| --- | --- |
| F5 | Depurar ou continuar quando estiver em pausa |
| Shift+F5 | Parar |
| F6 | Pausar |
| F9 | Adicionar um ponto de interrupção à linha do cursor |
| F10 | Avançar sem entrar |
| F11 | Entrar |
| Shift+F11 | Sair |

**Pausar em panics**, na barra de ferramentas do depurador e em Configurações, interrompe a execução em um panic antes que o aplicativo seja encerrado, para que você possa ver o motivo.

Se você salvar durante uma pausa, o aplicativo precisará continuar a execução para que seu estado seja preservado; por isso, os pontos de interrupção ficarão desativados até que o aplicativo recompilado seja iniciado.

## Testar um tamanho

O tamanho da janela do aplicativo é definido em Design. Selecione a janela e, no Inspetor, escolha uma **Predefinição de viewport**, desde "Desktop compacto · 800 × 600" até "Telefone · 390 × 844" e "Tablet · 820 × 1180", ou digite uma largura e uma altura. **Girar orientação** troca esses valores. Os tamanhos das janelas são expressos em pixels lógicos.

A seguir: [Compilar, empacotar e assinar](/experimental/constructor/deploy/).
