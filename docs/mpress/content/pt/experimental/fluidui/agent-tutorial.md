---
title: "Tutorial: crie com um agente de IA"
description: "Conecte um agente de programação ao Wails, peça que ele crie um aplicativo, adicione componentes e interaja com o que criou."
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

Neste tutorial, um agente de programação faz o trabalho enquanto você observa. Ele cria um aplicativo, examina o que desenhou, adiciona um componente e o utiliza três vezes. Depois, pressiona os botões no aplicativo em execução. Na segunda metade, ele adiciona um componente a um projeto composto por views, primeiro como arquivo e depois no Constructor, enquanto você observa.

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="O aplicativo criado pelo agente neste tutorial: um formulário de saudação sobre três blocos, criados a partir de um único componente" expand}

Leva cerca de 20 minutos. Você precisa de:

- `wails3` instalado com o FluidUI ativado, conforme descrito em [Ative-o](/experimental/fluidui/#turn-it-on). `wails3 doctor` deve ser concluído com sucesso.
- Um agente compatível com [MCP](https://modelcontextprotocol.io). Os comandos apresentados aqui são para o [Claude Code](https://claude.com/claude-code), com os equivalentes para o Codex e para qualquer agente que leia a configuração JSON usual.

## Três servidores

Um agente acessa o Wails por meio de três servidores MCP. Você conhecerá todos eles:

| Servidor | Como iniciá-lo | O que o agente faz com ele |
| --- | --- | --- |
| `wails3 mcp` | O agente o inicia | Cria projetos, desenha suas interfaces, edita views, componentes e arquivos de dados e executa builds |
| O aplicativo em execução | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | Vê os widgets, clica e digita, captura telas e lê o que aconteceu |
| Constructor | **Novo componente** e depois **Peça a um agente para criá-lo** | Cria um componente no Editor de Componentes enquanto você observa, uma etapa de Desfazer por vez |

O agente também lê `AGENTS.md`, presente em todos os projetos novos. Esse é o guia para esse tipo de projeto: como executá-lo, como funcionam widgets, estado e componentes e para que serve cada ferramenta. Um `CLAUDE.md` ao lado direciona o Claude Code para esse guia.

Esses não são o servidor [LLM Control (MCP)](/guides/mcp-service/), destinado a aplicativos web criados com a tag `mcp`.

## 1. Conecte o `wails3 mcp`

### Adicione o servidor

Crie uma pasta para o agente trabalhar e adicione o servidor nela:

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### Outros agentes

Para o Codex, `codex mcp add wails -- wails3 mcp`. Qualquer outro agente usa esta configuração:

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### Verifique a conexão

Verifique se ele consegue se conectar:

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### Onde funciona e o token

O agente inicia o servidor na pasta em que está trabalhando, e o servidor funciona apenas dentro dessa pasta. As instruções do servidor, lidas pelo agente quando ele se conecta, contêm um token. O agente o envia como `token` com cada ferramenta que altera algo ou inicia um processo; ferramentas que apenas leem ou desenham não precisam dele. Você não precisa copiá-lo.

`claude mcp add` mantém o servidor somente para essa pasta. Com `--scope project`, ele grava `.mcp.json`, disponibilizando-o para todos que abrirem a pasta. O Claude Code então o lista como "Aguardando aprovação" até que você inicie `claude` nela e o aprove.

## 2. Peça que ele crie um aplicativo

### Peça o aplicativo

Inicie o agente em `agent-apps` e peça:

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### O que o agente chama

Observe o que ele chama:

1. `wails_project_templates` lista os modelos. Os marcados como `native` são desenhados na GPU, sem frontend web. `fluid-starter` é um modelo vazio, enquanto os seis layouts, como `fluid-sidebar` e `fluid-tray`, começam com a estrutura de um aplicativo já organizada.
2. `wails_project_init` com `name: pulse` e `template: fluid-starter` cria `agent-apps/pulse` e retorna seu conteúdo.
3. Ele lê `pulse/AGENTS.md` e `main.go` e altera `main.go` com suas próprias ferramentas de arquivo. Toda a interface fica nesse único arquivo.
4. `wails_project_shot` compila o aplicativo e desenha sua primeira janela, sem exibi-la na tela, e retorna a imagem. Se o build falhar, as mensagens do compilador serão retornadas, cada uma com arquivo e linha; o agente então corrige o código e tenta novamente.

### Tamanho da janela e imagens

A janela do projeto inicial mede 420 por 220, e uma captura mostra apenas o que cabe nela. É esperado que, na primeira imagem, o agente veja os blocos cortados ou comprimidos e aumente `Width` e `Height` em `FluidUIWindowOptions`, conforme indicado por `AGENTS.md`. 560 por 300 comporta o formulário e uma linha de blocos. A imagem é desenhada na escala da tela: 1120 por 600 em um Mac com tela Retina e 560 por 300 em uma tela com escala de 100%.

Se ele criar um aplicativo web, significa que escolheu o modelo padrão. Peça explicitamente por `fluid-starter`.

## 3. Adicione um componente

### Peça a alteração

Peça uma alteração que exija a mesma parte da interface mais de uma vez:

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### O componente em Go

Em Go, um componente é uma função que retorna um `Element`. O agente escreve um como este porque `AGENTS.md` mostra como fazer:

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).ID(id+"-caption").FontSize(12).Muted(),
		fluidui.Text("").ID(id+"-value").BindText(value).FontSize(28).Weight(700),
	).ID(id).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).ID("tiles").Gap(12)
```

### O que o torna reutilizável

Duas coisas o tornam reutilizável. Todos os IDs internos começam com o ID fornecido ao componente, pois os IDs são únicos em uma janela; portanto, o número do segundo bloco é `signups-value`. Além disso, ele recebe seu valor como um `fluidui.Ref`, permitindo que uma propriedade o controle. Defina `revenue` por meio de uma ação, e o bloco acompanhará a alteração. `Grow(1).Basis(fluidui.Px(0))` atribui aos três blocos partes iguais da linha.

`wails_project_shot` mostra o resultado — a imagem no topo desta página — em uma janela com 560 de largura. Em uma janela mais estreita, "£3,420" quebra de linha, e o agente aumenta novamente a largura da janela.

## 4. Deixe-o usar o aplicativo em execução

Uma captura mostra o primeiro quadro. Para pressionar botões, o agente precisa que o aplicativo esteja em execução e tenha um endereço de loopback pelo qual possa acessá-lo. Em um terminal separado, em `agent-apps/pulse`:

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

### Conecte-se ao aplicativo em execução

Quando a janela estiver aberta, o log exibirá `View automation: http://127.0.0.1:8765/mcp`. Adicione esse servidor ao agente a partir de `agent-apps`:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

Para o Codex, `codex mcp add app --url http://127.0.0.1:8765/mcp`. Reinicie o agente para que ele reconheça o novo servidor e peça:

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### O que o agente faz

Ele chama `inspect` para obter o ID e a posição de cada widget. Depois, chama `input` para clicar no campo, digitar e clicar em **Saudar**, como faria uma pessoa. `view_trace` mostra o que essas ações causaram: a alteração do campo, a ação do botão e a saudação mudando de "Quem é você?" para "Olá, Ada". `screenshot` retorna a janela como ela aparece na tela.

### Recompila ao salvar

Sempre que `main.go` é salvo, o aplicativo é recompilado e reiniciado no mesmo endereço, restaurando o que foi digitado. Se uma ferramenta falhar durante a reinicialização, o agente tentará novamente. Para ver o que o agente faz, peça que ele chame `show_input` primeiro; assim, as capturas de tela mostrarão o ponteiro, os cliques e o que ele digitou.

Nada fica escutando, a menos que você defina `WAILS_FLUIDUI_MCP`, e uma aplicação compilada não pode disponibilizá-lo.

## 5. Componentes em um projeto de views

Um projeto composto por views descreve sua interface em arquivos JSON, que o Constructor edita e uma aplicação em execução redesenha à medida que eles mudam. Nesse caso, um componente é um arquivo em `views/components/` e aparece na Biblioteca do Constructor. Peça:

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### Escreva o arquivo do componente

O agente chama `wails_project_init` com `template: views-blank`, lê o novo `AGENTS.md`, que descreve os arquivos de componentes, e grava `views/components/stat-tile.component.json` com `wails_view_write`:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### Use-o em uma view

O nome do arquivo é o novo tipo, portanto a view o usa como `"type": "stat-tile"`. O agente adiciona uma linha com dois elementos ao `children` da página em `views/home.view.json`, localizados em `windows[0].root.children`, e `flex-grow` com `flex-basis` igual a zero divide a linha igualmente:

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### Verifique o resultado

`wails_view_catalog` lista todos os tipos que uma view pode usar, incluindo o novo. Cada gravação retorna `ok` e quaisquer `problems`, indicando o arquivo, o nó e a propriedade com problema; o agente corrige o que eles apontam. `wails_view_shot` renderiza uma view, mostrando o nome de uma propriedade vinculada. `wails_project_shot` renderiza toda a aplicação com seus valores reais. Não é necessário recompilar. Uma aplicação em execução recebe o componente assim que o arquivo é gravado.

## 6. Crie um componente no Constructor enquanto acompanha o processo

Quando quiser ver cada alteração à medida que acontece e desfazer aquelas de que não gostar, faça o agente trabalhar no Constructor:

1. Abra o projeto: `wails3 constructor stats`.
2. Na Biblioteca, escolha **Novo componente…**, depois **Pedir a um agente para criá-lo** e **Avançar**.
3. Dê um nome a ele, como `trend-badge`, e diga para que serve: “Uma alteração em um número, para cima ou para baixo, exibida como um pequeno selo”. Escolha **Avançar**.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Última etapa de um novo componente quando um agente o cria: o comando que adiciona o Constructor ao Claude Code, o servidor MCP para outro agente e o que pedir" expand}

### Conecte seu agente

A última etapa contém três itens para copiar:

- **O comando** que adiciona o Constructor ao Claude Code, no shell aberto pelo sistema. Ele tem este formato:

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  O token é armazenado neste computador, portanto você adiciona o servidor apenas uma vez.
- **O servidor MCP** em JSON, para qualquer outro agente.
- **O que pedir**: o nome do componente, o projeto e sua finalidade, em uma descrição que menciona as ferramentas.

Execute o comando, inicie o agente no projeto e cole o que deve ser pedido. Quando o agente se conecta, o ponto abaixo fica verde e mostra **Conectado**. Agora você pode escolher **Abrir editor** ou deixar que a primeira alteração do agente o abra.

### Ferramentas usadas pelo agente

O agente cria o componente com estas ferramentas. Para você, cada alteração corresponde a uma etapa de Desfazer, e nada chega ao projeto até `component_save`:

| Ferramenta | O que faz |
| --- | --- |
| `component_get` | O componente aberto: suas propriedades, eventos, árvore e quaisquer problemas |
| `component_create`, `component_open` | Inicia um novo componente ou abre um que o projeto já tenha |
| `component_catalog` | Os elementos com os quais um componente pode ser criado e, com `type`, as propriedades desse elemento |
| `component_set_tree`, `component_set_node` | Substitui toda a árvore ou altera um nó |
| `component_set_props` | Seu rótulo, sua descrição, sua seção na Biblioteca, suas propriedades e seus eventos |
| `component_expose` | Permite que cada uso defina uma propriedade de um nó interno ou dispare um evento próprio |
| `component_preview` | Uma imagem da tela de edição e de cada estado, nos temas claro e escuro |
| `component_save`, `component_delete` | Grava `views/components/<name>.component.json` ou exclui um |

Para o selo, ele coloca um `badge` e um `text` com estilo discreto em uma linha e expõe o texto do selo como `change`, sua variante como `tone` e o texto como `period`. Assim, cada uso pode especificar `{ "change": "-3%", "tone": "danger" }`.

### Limites de acesso

O Constructor escuta apenas neste computador e somente enquanto o assistente ou o componente está aberto. Ele oferece as ferramentas do componente e nada mais. O agente não obtém acesso ao mouse, ao teclado nem ao botão de fechar.

## Se algo der errado

- **O servidor informa “Aguardando aprovação”.** Ele foi adicionado com `--scope project`. Inicie `claude` nessa pasta e aprove-o, ou adicione-o novamente sem `--scope`.
- **“está fora da raiz MCP permitida”.** `wails3 mcp` funciona apenas dentro da pasta em que o agente foi iniciado. Inicie o agente na pasta que contém os projetos.
- **As ferramentas da aplicação param de responder.** Cada salvamento reinicia a aplicação. Aguarde `View automation` no log e tente novamente.
- **Nenhuma imagem em uma máquina virtual.** `wails3 shot` não precisa de GPU. Para `wails3 dev` no Windows
  ou Linux, defina `WAILS_FLUIDUI_SOFTWARE=1`.
- **O comando do Constructor usa uma porta diferente de 8766.** Algo já estava usando 8766, então o Constructor escolheu uma porta livre. Execute o comando exibido, que contém a porta correta.

Todas as ferramentas dos dois primeiros servidores estão listadas em [Capturas de tela e agentes de IA](/experimental/fluidui/agents/), e as ferramentas de views estão em [Trabalhar com um agente de IA](/experimental/constructor/agents/).

Próximo: [Compilar e empacotar](/experimental/fluidui/build/).
