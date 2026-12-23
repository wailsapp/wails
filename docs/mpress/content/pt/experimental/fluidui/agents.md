---
title: "Capturas de tela e agentes de IA"
description: "Um agente de IA pode inspecionar, capturar a tela e controlar um aplicativo em execução, além de desenhar uma janela sem uma tela."
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

Até aqui, tudo está em um único arquivo Go; portanto, um agente também pode fazer isso, e cada projeto inclui um
`AGENTS.md` que explica como: como executá-lo, como encontrar um widget e como funcionam os elementos e
os vínculos. Experimente pedir uma alteração, como "adicione uma contagem de palavras abaixo da anotação".
[Tutorial: crie com um agente de IA](/experimental/fluidui/agent-tutorial/) orienta você durante
a conexão de um agente, desde a criação de um aplicativo até a adição de componentes e a interação com o que
ele criou.

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="Um agente trabalhando, com show_input ativado: o ponteiro dele no campo de nome e as letras digitadas por ele exibidas abaixo da janela" expand}

## Faça uma captura de tela

O agente examina o próprio trabalho da mesma forma que você:

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="O que wails3 shot desenha do aplicativo inicial, sem nenhuma janela na tela" expand}

`wails3 shot` compila e executa o projeto sem uma janela visível, desenha a primeira janela
e encerra; portanto, funciona em um terminal e em uma máquina virtual. Uma janela real fora da tela
captura a imagem na escala da tela, usando qualquer dispositivo gráfico disponível, inclusive um dispositivo de software. Um erro de compilação é retornado como texto. A imagem mostra o primeiro quadro: as propriedades
contêm o que `main` atribuiu a elas, e nenhum botão foi pressionado. Defina uma propriedade antes de
`app.Run` para visualizar um estado.

## Conecte um agente

`wails3 mcp` é um servidor MCP que o próprio agente inicia para trabalhar em projetos. Ele cria
projetos a partir de um modelo, desenha-os e edita visualizações e arquivos de dados. Adicione-o à pasta em que
o agente trabalhará, pois ele funciona somente dentro dessa pasta:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Outro agente usa `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
O próprio servidor fornece o token ao agente. As ferramentas dele para um projeto em Go são
`wails_project_templates`, que lista os modelos; `wails_project_init`, que cria um
projeto a partir de um deles; e `wails_project_shot`, que é `wails3 shot` com a imagem retornada.
As demais estão em [Trabalhe com um agente de IA](/experimental/constructor/agents/).

## Use o aplicativo em execução

Para usar também o aplicativo em execução, um agente precisa de um endereço de loopback para acessá-lo.
Isso se aplica ao desktop: um aplicativo para iOS não disponibiliza esse endereço.

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
No PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### Adicione o servidor do aplicativo

Isso disponibiliza o [MCP](https://modelcontextprotocol.io) em `http://127.0.0.1:8765/mcp` assim que
a janela é aberta, e o log informa quando isso acontece. Adicione-o ao agente:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### Ferramentas para o aplicativo em execução

O servidor fornece estas ferramentas ao agente:

| Ferramenta | O que faz |
| --- | --- |
| `inspect` | Todos os widgets: o ID atribuído, o tipo, o texto, a posição na tela e se estão com foco, ocultos ou desabilitados. Uma área de rolagem também fornece `scroll_x`, `scroll_y` e `scrolling`, e `settled` indica se alguma rolagem suave ainda está em movimento |
| `input` | Cliques, rolagens, teclas e texto, na ordem em que uma pessoa os executa. A resposta é pequena; veja abaixo |
| `screenshot` | O que a janela está exibindo, desenhado pela GPU |
| `view_trace` | O que aconteceu como resultado: o evento, a ação e cada propriedade alterada |
| `show_input` | Desenha o ponteiro do agente, os cliques e as teclas que ele digitou na janela, para que apareçam em capturas de tela e gravações, como na imagem acima |
| `logs` | O que o aplicativo registrou, como seria exibido no console de um navegador. Veja abaixo |
| `frame_timing` | A fluidez com que a janela foi desenhada. Veja abaixo |
| `start_video`, `stop_video` | Uma gravação da janela |
| `list_properties`, `get_property`, `set_property` | As propriedades nomeadas, lidas e alteradas. Veja abaixo |
| `windows`, `select_window`, `raise_window` | As janelas abertas, aquela sobre a qual as outras ferramentas atuam e uma solicitação para trazê-la para a frente. Veja abaixo |
| `close_window` | Solicita que a janela seja fechada, como faz o botão de fechar |
| `add_components`, `replace_components` | Altera os widgets somente na memória para realizar um experimento; portanto, eles são perdidos ao reiniciar |

### Respostas de entrada

`input` responde com `ok`, `focused` (o ID do widget com foco), `viewport` e `settled`,
e não com a árvore inteira, que tinha cerca de 58 KB por clique. Defina `"inspect": "changed"` para também
obter os widgets cujo estado ou limites sejam diferentes da última resposta de `inspect` ou `changed`/`full`,
com os IDs que desapareceram em `removed`, ou use `"inspect": "full"` para obter todos os widgets.
`add_components` e `replace_components` aceitam a mesma opção, cujo valor padrão é `changed`.
A rolagem suave é animada ao longo de vários quadros. Um lote `input` que executa uma rolagem aguarda,
por até 3 segundos, que ela pare antes de responder; assim, `bounds` indicam onde os widgets
estão, e `settled` informa se ela parou.

### Janelas ocultas

Uma janela encoberta ou minimizada pode parar de ser desenhada porque alguns compositores Wayland, inclusive o do GNOME,
não enviam quadros a uma janela oculta, e uma janela só é atualizada quando é desenhada.
Após cerca de 2 segundos sem um quadro, `inspect`, `list_properties`, `get_property` e
`frame_timing` respondem com base no último quadro desenhado, com `"stale": true` e
`last_frame_age_ms`. As ferramentas que precisam de um quadro, como `input` e `screenshot`, falham
imediatamente com "a janela não está sendo desenhada", em vez de aguardar 30 segundos. Desencubra a janela para
que voltem a funcionar. `raise_window` apenas solicita ao sistema de janelas que eleve a janela e lhe dê foco,
e um compositor pode recusar. No Wayland, o GNOME ignora a solicitação de foco feita por um programa, embora
a ferramenta responda que fez a solicitação. Se a janela não vier para a frente, traga-a você mesmo.

No Linux, uma janela criada como oculta, por exemplo, uma janela exibida por um ícone na bandeja, não tem conteúdo até ser mostrada pela primeira vez. Por isso, `windows` não a lista antes disso.

### Endereço em uso

Se outra execução ainda estiver usando o endereço, o log informará isso imediatamente, e a janela aguardará até
30 segundos para que ela seja encerrada, como `wails3 dev` precisa fazer quando inicia a nova compilação antes que a
anterior pare.

### Área de transferência

Com `WAILS_FLUIDUI_MCP`, a área de transferência de cada janela é privada para a sessão do agente, de modo
que um teste não afeta nada que pertença a você. Copiar e colar dentro do aplicativo funciona, mas
colar um texto copiado em outro programa não faz nada. Defina
`WAILS_FLUIDUI_MCP_CLIPBOARD=system` para usar a área de transferência do sistema.

### Recompilações

Cada salvamento com `wails3 dev` reinicia o aplicativo no mesmo endereço e restaura
suas propriedades e o que foi digitado.

### Propriedades

`list_properties` lista as propriedades nomeadas do aplicativo, cada uma com seu tipo Go e
valor, e `get_property` lê uma delas. Esses são os nomes preservados por uma recompilação, como
`name.value` para uma propriedade vinculada ao campo `name`. Consulte
[Preserve o estado entre recompilações](/experimental/fluidui/rebuild-state/). `set_property` altera
uma propriedade enquanto o aplicativo está em execução, como faria um controle, de modo que tudo o que estiver vinculado a ela acompanhe a alteração. O
valor é um JSON do tipo da propriedade, como `"Ada"` ou `5`, e um valor do tipo incorreto
é recusado. Um `fluidui.Nav` aceita uma posição, como `"settings"`, ou um histórico completo,
`{"entries": ["home", "settings"], "at": 1}`. Uma propriedade secreta é listada sem valor e não pode
ser lida nem alterada. `view_trace` mostra cada alteração como `set from outside`.

### Logs

`logs` retorna o que o aplicativo gravou com o pacote `log` do Go desde que sua primeira janela
foi aberta, incluindo o logger padrão do slog e as mensagens do próprio toolkit, como seriam
exibidos no console de um navegador. Passe o `next` da última resposta como `since` para ler somente o que for
novo. Ele não vê o que é gravado diretamente em stderr nem um logger com um handler próprio,
como o logger do aplicativo Wails. Para que esses registros também sejam lidos, registre-os por meio de
`slog.Default()`. As últimas 2000 linhas são mantidas.

### Temporização de quadros

`frame_timing` mede a fluidez com que a janela é renderizada. Chame-o com `"reset": true`, execute a ação que deseja medir (rolar uma lista longa, abrir uma página) e chame-o novamente. Para cada quadro que alterou a imagem, ele informa o tempo desde o quadro anterior e o tempo de CPU consumido, como p50, p95, p99 e o mais lento, em milissegundos, além da proporção desses quadros que demoraram mais do que um ciclo de atualização a 60, 120 e 144 Hz. Enquanto um agente está conectado, a janela também renderiza, em uma frequência constante que não excede a da tela, quadros que não alteram nada. Eles são contabilizados nos quadros por segundo, mas não nos tempos. A entrada do próprio agente é processada no próximo desses quadros, portanto a primeira alteração após um clique precisa aguardar um deles: meça a rolagem e as animações, que renderizam quadros em sequência, e não cliques isolados. O tempo da própria GPU não é medido.

### Acesso

Um simples `wails3 dev` mantém esse recurso desativado, pois qualquer coisa no seu computador poderia acessar o endereço, e uma aplicação compilada não pode disponibilizá-lo de forma alguma.

Próximo: [Tutorial: compile com um agente de IA](/experimental/fluidui/agent-tutorial/).
